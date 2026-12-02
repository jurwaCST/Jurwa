package eventbus

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"google.golang.org/protobuf/proto"
)

const payloadField = "payload"

// Redis is the event bus on Redis Streams.
type Redis struct {
	client *redis.Client
	// Block is how long one XREADGROUP waits for new messages.
	Block time.Duration
	// RetryDelay is the pause between two attempts of a failing handler.
	RetryDelay time.Duration
	// ReconnectDelay is the first pause after a Redis error before Subscribe
	// tries again; it doubles after each error up to MaxReconnectDelay.
	ReconnectDelay    time.Duration
	MaxReconnectDelay time.Duration
}

// NewRedis connects to Redis, for example "redis://:PASSWORD@localhost:6379/0".
func NewRedis(url string) (*Redis, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("eventbus: bad REDIS_URL: %w", err)
	}
	return &Redis{
		client: redis.NewClient(opts), Block: 2 * time.Second, RetryDelay: 100 * time.Millisecond,
		ReconnectDelay: 200 * time.Millisecond, MaxReconnectDelay: 10 * time.Second,
	}, nil
}

// Ping checks that Redis answers.
func (r *Redis) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// Close closes the connection.
func (r *Redis) Close() error {
	return r.client.Close()
}

// Publish adds msg to the stream with XADD <stream> * payload <bytes>.
func (r *Redis) Publish(ctx context.Context, stream string, msg proto.Message) error {
	if msg == nil {
		return errors.New("eventbus: nil message")
	}
	payload, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	return r.client.XAdd(ctx, &redis.XAddArgs{Stream: stream, Values: map[string]any{payloadField: payload}}).Err()
}

// Subscribe creates the group if needed (starting at the first entry, so events
// published before a service starts are not lost), first finishes this consumer's
// unacknowledged messages, then reads new ones until ctx is cancelled.
//
// A Redis error does not stop it (D-18): it logs the error, waits
// ReconnectDelay (doubling up to MaxReconnectDelay) and starts again, first
// re-reading this consumer's unacknowledged messages. It returns nil when ctx
// is cancelled.
func (r *Redis) Subscribe(ctx context.Context, stream, group, consumer string, h Handler) error {
	wait := r.ReconnectDelay
	for {
		err := r.read(ctx, stream, group, consumer, h, func() { wait = r.ReconnectDelay })
		if ctx.Err() != nil {
			return nil
		}
		if wait <= 0 {
			wait = 100 * time.Millisecond
		}
		slog.Warn("eventbus: redis error, reading again after a pause",
			"stream", stream, "group", group, "error", err, "wait", wait.String())
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(wait):
		}
		if wait *= 2; r.MaxReconnectDelay > 0 && wait > r.MaxReconnectDelay {
			wait = r.MaxReconnectDelay
		}
	}
}

// read runs one connection's worth of Subscribe and returns the first Redis
// error. It calls readOK after every successful read, so the pause after the
// next error starts small again.
func (r *Redis) read(ctx context.Context, stream, group, consumer string, h Handler, readOK func()) error {
	err := r.client.XGroupCreateMkStream(ctx, stream, group, "0").Err()
	if err != nil && !strings.HasPrefix(err.Error(), "BUSYGROUP") {
		return err
	}

	// "0" returns messages delivered to this consumer before but never acked
	// (for example after a crash); ">" returns new messages.
	start := "0"
	for {
		res, err := r.client.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group: group, Consumer: consumer, Streams: []string{stream, start}, Count: 10, Block: r.Block,
		}).Result()
		if errors.Is(err, redis.Nil) {
			readOK()
			continue
		}
		if err != nil {
			return err
		}
		readOK()
		msgs := res[0].Messages
		if start == "0" && len(msgs) == 0 {
			start = ">"
			continue
		}
		for _, m := range msgs {
			if err := r.handle(ctx, stream, group, m, h); err != nil {
				return err
			}
		}
	}
}

func (r *Redis) handle(ctx context.Context, stream, group string, m redis.XMessage, h Handler) error {
	raw, ok := m.Values[payloadField].(string)
	lastErr := errors.New("entry has no payload field")
	if ok {
		for attempt := 1; attempt <= MaxAttempts; attempt++ {
			if lastErr = h(ctx, []byte(raw)); lastErr == nil {
				return r.client.XAck(ctx, stream, group, m.ID).Err()
			}
			if attempt < MaxAttempts {
				select {
				case <-ctx.Done():
					return ctx.Err() // not acked, so it is read again on restart
				case <-time.After(r.RetryDelay):
				}
			}
		}
	}

	err := r.client.XAdd(ctx, &redis.XAddArgs{Stream: stream + DeadSuffix, Values: map[string]any{
		payloadField: raw, "error": lastErr.Error(), "group": group, "source_id": m.ID,
	}}).Err()
	if err != nil {
		return err
	}
	return r.client.XAck(ctx, stream, group, m.ID).Err()
}

// Rewind makes the group read the stream again from its first entry the next
// time Subscribe runs: the group is deleted and Subscribe creates it again at
// the start. A service that keeps its data in memory calls it on start to
// rebuild its data from the events. Only use it when one consumer runs, and
// make sure the handlers ignore repeated event ids.
func (r *Redis) Rewind(ctx context.Context, stream, group string) error {
	n, err := r.client.Exists(ctx, stream).Result()
	if err != nil || n == 0 {
		return err
	}
	return r.client.XGroupDestroy(ctx, stream, group).Err()
}
