# Accessibility tests (SCRUM-110)

Owner: Gayley Choden. Requirement NFR-06 (the PWA meets WCAG basics, checked with axe-core and Lighthouse) and quality objective Q5. Code: `web/cypress/e2e/a11y.cy.ts`.

## Tools

| Tool | Version | What it checks |
|---|---|---|
| axe-core, through cypress-axe | axe-core 4.14.0, cypress-axe 1.7.0 | Automated WCAG rules on each page, in a real browser (Edge 157) |
| Lighthouse | 13.5.0, in Chrome 156 | The accessibility score of a page |
| Keyboard | by hand | Every control can be reached and used without a mouse |

The axe checks use the rule sets `wcag2a`, `wcag2aa`, `wcag21a` and `wcag21aa` (WCAG 2.0 and 2.1, levels A and AA). A test fails on any violation and prints the rule, its impact and the exact element, so the page's owner knows what to fix.

## 1. axe-core: every page

First run on 8 November 2026 on the first design. **Re-run on 9 November 2026 on the new campus design** (SCRUM-138, SCRUM-141), against the built app (`npm run build`, then `vite preview`), with the same 12 of 12 result (`docs/evidence/gayley/sprint3/a11y.txt`, video `a11y-run.mp4`):

| Page | Signed in as | Violations |
|---|---|---|
| `/login` | nobody | 0 |
| `/login` showing a wrong password error | nobody | 0 |
| `/` home | nobody | 0 |
| page not found | nobody | 0 |
| `/` home | a student | 0 |
| `/report/new` empty | a student | 0 |
| `/report/new` with a category and building chosen | a student | 0 |
| `/report/new` showing its error messages | a student | 0 |
| 403 (a student opening `/staff`) | a student | 0 |
| `/staff` | Category Head (`dsa.demo`) | 0 |
| `/admin` | System Administrator (`admin.demo`) | 0 |
| `/president` | College President (`president.demo`) | 0 |

**12 of 12 pass, 0 violations.** The pages are signed in through the real login page, so each one is checked as its user sees it.

`/staff`, `/admin` and `/president` were placeholder pages in this run (a heading and one line). Their result only shows the shared layout passes. The real pages were merged later (SCRUM-99 on 9 November, SCRUM-36 and SCRUM-37 on 10 November), so the same tests are run again on them before the demo. The real content checked today is the sign-in page, the home page and the report form. The report form was checked before Nyendrak's styling update (`SCRUM-35-form-polish`, not merged), so it is run again after that merge.

**Found by the re-run and fixed (defect D-16):** on the new design, the student's home tile was a link named "Report an issue" that also showed its hint "Takes about two minutes". axe-core rule `label-content-name-mismatch` (serious): the visible text must be part of the accessible name, so someone using voice control can say what they see. Only the title is the link now, the hint is its description, and the whole tile stays clickable.

On the dev server (`npm run dev`) some runs failed at random with a blank page, because Vite was still loading the page under the load of Cypress, Edge and nine services. The built app has no such delay, so the tests run against `vite preview`.

**Re-run on 18 November 2026 with the Sprint 4 pages** (SCRUM-152, Nyendrak), against the built app, `docs/evidence/nyendrak/sprint4/scrum-152-tests.txt`. The two report form checks were updated for the form as it is since SCRUM-35 (the category is a group of tiles, no longer a select; its errors use `.field-error`), and three pages were added, each signed in as a new student with one Hostel report:

| Page | Signed in as | Violations |
|---|---|---|
| `/reports` My reports (SCRUM-143) | a student | 0 |
| `/reports/{id}` a report with its timeline (SCRUM-143) | a student | 0 |
| `/notifications` (SCRUM-144) | a student | 0 |

**15 of 15 pass, 0 violations.** The real `/staff` (SCRUM-36) and `/admin` (SCRUM-37) pages are merged now, so their rows above check the real pages, not placeholders. The feedback stars (SCRUM-145) show only on a resolved report; they are clicked through in `student-pages.cy.ts` but not yet checked by axe.

## 2. Lighthouse

| Page | Accessibility score | Scored checks | Evidence |
|---|---|---|---|
| `/login` | **100** | 13 of 13 pass | `docs/evidence/gayley/sprint3/lighthouse-login.report.html` and `.json` |
| `/login`, new design (9 Nov 2026, built app) | **100**, Performance **97** | all scored checks pass | `lighthouse-login-new-design.report.html` and `.json` |
| `/` home page, mobile (18 Nov 2026, built app, Nyendrak, SCRUM-98) | **100**; Performance 79, Best Practices 100, SEO 92 | screenshot only, no HTML report | `docs/evidence/nyendrak/sprint4/scrum-98-5-lighthouse-mobile.png` |

Target was 90 or more. Lighthouse also lists 10 checks it cannot do automatically (for example tab order and focus); the keyboard pass below covers them.

Lighthouse checks one page without signing in, so only `/login` and the home page are scored. The signed-in pages are covered by axe-core (section 1). The first `/login` run used the dev server (`npx vite`); the later runs used the built app.

**The PWA check.** Lighthouse 12 and later no longer has a PWA category. After the PWA manifest and service worker were merged (SCRUM-98, PR #135, 18 Nov 2026), Nyendrak checked installability by hand in Chrome DevTools: the manifest, the service worker, the offline banner and the install prompt work (`docs/evidence/nyendrak/sprint4/scrum-98-*`).

## 3. Keyboard pass (report form)

Done by hand on 8 November 2026 in the browser, signed in as a new student, `/report/new`, no mouse:

| # | Check | Result |
|---|---|---|
| K1 | Tab reaches every field in order: Category, Building, Wing, Area, Description, Photo, Send report | Pass |
| K2 | The selected field is always visible | Pass (blue outline) |
| K3 | Arrow keys change the Category and Building choices | Pass |
| K4 | Enter on "Send report" with empty fields shows the error messages | Pass |
| K5 | The whole form can be filled in and sent, and the confirmation appears | Pass |
| K6 | Nothing needed the mouse | Pass |

## 4. Screen reader

**Not done.** No NVDA or phone screen reader pass was run, in Sprint 3 or Sprint 4. It is future work.

### 4.1 Session sheet (VoiceOver on macOS), to fill in

NVDA needs Windows, so the pass uses VoiceOver, the screen reader built into macOS, with Safari. About 30 minutes, on the local stack or the cluster. Write only what happened; leave a row empty if it was not tried.

How: Cmd+F5 turns VoiceOver on and off. VO means Control+Option. VO+Right arrow reads the next item, Tab moves to the next control, VO+U opens the rotor (lists of headings, links and form controls). Close your eyes or look away from the screen for each check.

| Date | Tester | Build (commit or URL) | macOS and Safari versions |
|---|---|---|---|
| | | | |

| # | Page | Check | Result (Pass / Fail + what was heard) |
|---|---|---|---|
| S1 | `/login` | Each field is read with its name ("Email", "Password") | |
| S2 | `/login` | A wrong password: the error is read out without moving to it | |
| S3 | `/` home (student) | The rotor's headings list shows the page structure; each tile link is read by its title | |
| S4 | `/report/new` | Category, Building, Wing, Area, Description, Photo and Send report are each read with a name | |
| S5 | `/report/new` | Send with empty fields: the error messages are read out | |
| S6 | `/report/new` | A photo over 5 MB: "larger than 5 MB" is read out (D-15 fix) | |
| S7 | `/report/new` | A sent report: the confirmation is read out | |
| S8 | `/reports` and `/reports/{id}` | Each report's category and status are read; the timeline is read oldest first | |
| S9 | `/notifications` | Each notification is read, and unread ones can be told apart | |
| S10 | `/staff` (SSO) | The report list is read with its column names; the status control has a name | |

Problems found become defects (`test-plan.md` section 6, next id D-19).

### 4.2 Lighthouse on the signed-in pages, to fill in

Chrome, signed in, DevTools > Lighthouse > Accessibility only > Analyze page load. About 5 minutes. Save each report (the three-dot menu > Save as HTML) to `docs/evidence/<name>/sprint4/`.

| Page | Signed in as | Accessibility score | Evidence |
|---|---|---|---|
| `/report/new` | a student | | |
| `/reports` | a student | | |
| `/staff` | SSO | | |

Found in the code instead: the photo error (for example "larger than 5 MB") is a plain `<p className="error">` in `web/src/pages/ReportForm.tsx`, while the form's other errors have `role="alert"`. A screen reader reads the other errors as they appear, but not the photo error. axe-core does not flag this, because the message is still visible. Sent to the page's owner, Nyendrak (SCRUM-35): add `role="alert"` to that line. **Fixed** in SCRUM-152 (test first `a4f2213`, fix `cc3845b`, 18 Nov 2026); defect D-15 in `test-plan.md`.

## 5. Open

| Item | Status |
|---|---|
| `role="alert"` on the photo error message | Done, SCRUM-152 (D-15) |
| PWA installability check | Done by hand, SCRUM-98 (section 2) |
| Screen reader pass | Not done; VoiceOver session sheet ready (section 4.1) |
| Lighthouse on the signed-in pages | Not done; sheet ready (section 4.2) |

## Run it

With the services and the web app running (`docs/testing/e2e-tests.md`, "Run it"):

```bash
cd web
CYPRESS_baseUrl=http://localhost:5173 CYPRESS_apiUrl=http://localhost:18080 CYPRESS_demoPassword=<SEED_DEMO_PASSWORD> npx cypress run --browser edge --spec cypress/e2e/a11y.cy.ts
npx lighthouse@13.5.0 http://localhost:5173/login --only-categories=accessibility --output=json --output=html --output-path=../docs/evidence/gayley/sprint3/lighthouse-login --chrome-flags="--headless=new"
```

The first run after starting the web app can fail once with a blank page: Vite reloads the browser after preparing a page for the first time. Run it again.
