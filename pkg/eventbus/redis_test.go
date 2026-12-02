package eventbus_test

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jurwaCST/Jurwa/pkg/eventbus"
)

// TestRedisBusOnMiniredis runs the contract against the Redis bus with miniredis,
// an in-process Redis, so make test needs no Docker. The integration test runs
// the same contract on a real Redis.
func TestRedisBusOnMiniredis(t *testing.T) {
	server := miniredis.RunT(t)
	runBusContract(t, func(t *testing.T) Bus {
		bus, err := eventbus.NewRedis("redis://" + server.Addr() + "/0")
		require.NoError(t, err)
		bus.Block = 50 * time.Millisecond
		bus.RetryDelay = time.Millisecond
		require.NoError(t, bus.Ping(context.Background()))
		t.Cleanup(func() { _ = bus.Close() })
		return bus
	})
}

func TestNewRedisRejectsBadURL(t *testing.T) {
	_, err := eventbus.NewRedis("not-a-url")
	assert.Error(t, err)
}

// D-18: a Redis error must not stop the event reader for good. Subscribe waits
// and tries again until ctx is cancelled, then returns nil.
func TestRedisSubscribeWaitsWhileRedisIsDownAndStopsCleanly(t *testing.T) {
	server := miniredis.RunT(t)
	bus, err := eventbus.NewRedis("redis://" + server.Addr() + "/0")
	require.NoError(t, err)
	bus.ReconnectDelay = 10 * time.Millisecond
	bus.MaxReconnectDelay = 20 * time.Millisecond
	server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- bus.Subscribe(ctx, "s", "g", "c", func(context.Context, []byte) error { return nil }) }()

	select {
	case err := <-done:
		t.Fatalf("Subscribe returned while Redis was down (err=%v); it must keep trying", err)
	case <-time.After(3 * time.Second): // longer than go-redis own retries
	}

	cancel()
	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("Subscribe did not stop after ctx was cancelled")
	}
}

// D-18: after Redis comes back, the same reader carries on with new events.
func TestRedisSubscribeKeepsReadingAfterRedisComesBack(t *testing.T) {
	server := miniredis.RunT(t)
	bus, err := eventbus.NewRedis("redis://" + server.Addr() + "/0")
	require.NoError(t, err)
	bus.Block = 50 * time.Millisecond
	bus.ReconnectDelay = 10 * time.Millisecond
	bus.MaxReconnectDelay = 50 * time.Millisecond
	ctx := context.Background()
	stream := streamName(t)

	got := newCollector()
	subscribe(t, bus, stream, "history", "c1", got.handle)
	require.NoError(t, bus.Publish(ctx, stream, statusChanged("evt-1", "rep-1")))
	require.Eventually(t, func() bool { return got.count() == 1 }, 5*time.Second, 20*time.Millisecond)

	// Every Redis command now fails, as during a Redis restart.
	server.SetError("LOADING Redis is loading the dataset in memory")
	time.Sleep(200 * time.Millisecond) // the reader hits several errors
	server.SetError("")

	require.NoError(t, bus.Publish(ctx, stream, statusChanged("evt-2", "rep-1")))
	require.Eventually(t, func() bool { return got.count() == 2 }, 5*time.Second, 20*time.Millisecond)
}

func TestRedisEntryWithoutPayloadGoesToDeadStream(t *testing.T) {
	server := miniredis.RunT(t)
	bus, err := eventbus.NewRedis("redis://" + server.Addr() + "/0")
	require.NoError(t, err)
	bus.Block = 50 * time.Millisecond

	_, err = server.XAdd("broken", "*", []string{"other", "x"})
	require.NoError(t, err)

	called := false
	subscribe(t, bus, "broken", "g1", "c1", func(context.Context, []byte) error {
		called = true
		return nil
	})

	require.Eventually(t, func() bool {
		entries, _ := server.Stream("broken" + eventbus.DeadSuffix)
		return len(entries) == 1
	}, 5*time.Second, 20*time.Millisecond)
	assert.False(t, called, "handler must not get an entry without payload")
}

func TestRedisRewindReplaysTheStreamToTheGroup(t *testing.T) {
	server := miniredis.RunT(t)
	bus, err := eventbus.NewRedis("redis://" + server.Addr() + "/0")
	require.NoError(t, err)
	bus.Block = 50 * time.Millisecond
	ctx := context.Background()
	stream := streamName(t)
	require.NoError(t, bus.Publish(ctx, stream, statusChanged("evt-1", "rep-1")))
	require.NoError(t, bus.Publish(ctx, stream, statusChanged("evt-2", "rep-1")))

	first := newCollector()
	runCtx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); _ = bus.Subscribe(runCtx, stream, "history", "c1", first.handle) }()
	require.Eventually(t, func() bool { return first.count() == 2 }, 5*time.Second, 20*time.Millisecond)
	stop()
	<-done

	require.NoError(t, bus.Rewind(ctx, stream, "history"))

	again := newCollector()
	subscribe(t, bus, stream, "history", "c1", again.handle)
	require.Eventually(t, func() bool { return again.count() == 2 }, 5*time.Second, 20*time.Millisecond)
}

func TestRedisRewindOfAnUnknownGroupIsNotAnError(t *testing.T) {
	server := miniredis.RunT(t)
	bus, err := eventbus.NewRedis("redis://" + server.Addr() + "/0")
	require.NoError(t, err)
	assert.NoError(t, bus.Rewind(context.Background(), "no-such-stream", "history"))
}
