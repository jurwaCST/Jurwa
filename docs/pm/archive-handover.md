# Archive handover (SCRUM-85)

Owner: Gayley Choden. For whoever picks up Jurwa after Sprint 4. Updated 26 November 2026.

## Where everything is

| Item | Location |
|---|---|
| Source code | https://github.com/jurwaCST/Jurwa |
| Final version | Git tag `v1.0.0` and the GitHub Release made from it (the source zip is attached automatically). **Waiting for** the tag, made after the last merge |
| Jira project | https://jurwa-cst.atlassian.net, project SCRUM. CSV export of all SCRUM issues, exported on 1 December 2026, in the team Drive folder Final_Project_Group6 (https://drive.google.com/drive/folders/1orsT4XKETlzrTWPo3OBTCUdQNrLUFF3H), not in Git |
| Demo video | Rehearsal of 21 November, screen recording with voice-over (SCRUM-149): Team Drive, Final_Project_Group6 > [Demo rehearsal recording](https://drive.google.com/drive/folders/1Ik78Q2HMvP5tD6eA-YjEFnx4srbCllLm?usp=drive_link). Team folder: https://drive.google.com/drive/folders/1orsT4XKETlzrTWPo3OBTCUdQNrLUFF3H. The rehearsal log is in `docs/pm/demo-script.md` |
| Project documents | `docs/pm/` (charter, requirements, schedule and EVM, risks, issues, quality plan, demo script, this closure), `docs/sprint-reviews/`, `docs/testing/`, `docs/design/`, `docs/ops/` |
| Evidence | `docs/evidence/<member>/` |

## Test accounts

The identity service creates one demo account per role when started with `SEED_DEMO_USERS=true` (SCRUM-126). All share the password given in `SEED_DEMO_PASSWORD`, which is never in Git (it is in `dev/.env` locally and the Secret `jurwa-secrets` in Kubernetes).

Since SCRUM-159 the accounts use the CST email format (the list is `services/identity/application/seed.go`). They are not real people, and Jurwa sends no email, so these addresses never receive mail.

| Email | Role | Receives |
|---|---|---|
| `admin.cst@rub.edu.bt` | System Administrator | |
| `president.cst@rub.edu.bt` | College President | Read-only dashboard |
| `sso.cst@rub.edu.bt` | Category Head | Hostel and Others reports (SCRUM-158) |
| `dsa.cst@rub.edu.bt` | Category Head | Escalated Hostel and Others reports |
| `daa.cst@rub.edu.bt` | Category Head | Escalated Academic Block reports |
| `hod.arch.cst@rub.edu.bt`, `hod.civil.cst@rub.edu.bt`, `hod.ct.cst@rub.edu.bt`, `hod.eee.cst@rub.edu.bt`, `hod.mech.cst@rub.edu.bt`, `hod.sh.cst@rub.edu.bt` | Staff (HoDs) | Academic Block reports of their department |
| `ha.cst@rub.edu.bt` to `rkb.cst@rub.edu.bt` (HA, HB, HC, HD, HE, HF, NK, RKA, RKB) | Staff (Block Councillors) | Reports the SSO reassigns to them |
| `games.cst@rub.edu.bt`, `mess.cst@rub.edu.bt`, `electrical.cst@rub.edu.bt` | Staff (councillors) | Reports the SSO reassigns to them |
| `staff.cst@rub.edu.bt` | Staff | |
| `02240300.cst@rub.edu.bt` | Student (demo, not a real student) | |

Other students sign up on the web app's `/register` page (or `POST /auth/register`) and always get the Student role. With everything in memory (no `DATABASE_URL`), accounts and reports are lost on a restart.

## Start the whole system from scratch

On a 16 GB machine, from the repository root, in Git Bash (details: `deploy/README.md`, `deploy/argocd/README.md`):

```bash
./deploy/k3d/create-cluster.sh                       # the k3d cluster
bash scripts/push-local-registry.sh                  # build the 20 images, push to localhost:5050
bash scripts/create-secrets.sh                       # Secret jurwa-secrets from dev/.env
bash scripts/install-cert-manager.sh                 # HTTPS (docs/ops/tls.md)
kubectl create namespace argocd
kubectl apply -n argocd --server-side -f https://raw.githubusercontent.com/argoproj/argo-cd/v3.5.6/manifests/install.yaml
bash deploy/argocd/add-repo-credentials.sh
kubectl apply -f deploy/argocd/application.yaml      # Argo CD syncs everything from main
kubectl -n argocd get applications                   # Synced, Healthy
kubectl -n jurwa get pods                            # all Running
```

On an 8 GB laptop, use the small demo set instead (`deploy/argocd/README.md`, section 1, and `application-demo.yaml`).

Without Kubernetes, for development and the end-to-end tests: `web/cypress/start-stack.sh` (start Redis first and set `REDIS_URL`, or reports are not routed and no notifications are sent) and `docs/testing/e2e-tests.md`.

## Future work

See `docs/pm/closure-report.md` section 2 (not built) and `docs/testing/test-plan.md` section 7 (known gaps).
