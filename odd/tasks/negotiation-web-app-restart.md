# Negotiation Web App — Restart Plan
Objective: Finish a portfolio-quality, standalone Go web app integrated with the official Google ADK, from the preserved baseline through a reproducible local demo.
Baseline: T1/T2 are committed at `484720d`; T3 is committed at `c3f035b` after focused independent verification.
Branch: `feat/negotiation-web-app`; delivery strategy: `feature-branch-chain`; select a browser runner before T5. The prior plan remains historical.

## Specs

- **S1 — Portfolio-ready end-to-end app.** User request (verbatim):
  > mira existe este odd/tasks/negotiation-web-app.md y quier que el objetivo de este repo en esta carpeta sea una app web en go y google adk para que este en mi portafolio asi que crea un nuevo plan para que volvamos a hacer este proyecto desde el principio aprovechadno todo lo que esta ya listo pero donde sea un procesos de creacion desde el principio a fin para evitar cualquier problema pasado y lograr llegar a la meta y completar en proyecto con todos los elementos y sircuntancia
  Acceptance: a standalone Go server uses the official Google ADK for negotiation preparation and supports the complete browser workflow. “Restart” means restart the execution sequence from a reconciled baseline, not erase or blindly reimplement valid work.
- **S2 — Safe baseline and evidence.** Preserve T1/T2 and the T3 candidate, along with every unrelated/pre-existing worktree change. Reassess existing work against its contract; do not blindly redo, discard, stash, or reset it. Record exact commands, exit codes, stdout/stderr, and distinguish setup failures from checks that actually ran and failed or timed out.
- **S3 — Audience and interaction.** Previously selected, verbatim: “Negociador individual” and “Formulario + chat”. The app supports one individual preparing a negotiation, entering context in a form, reviewing a structured brief, and refining that same negotiation in contextual chat.
- **S4 — Bilingual behavior.** Previously selected, verbatim: “Bilingüe”. The interface supports Spanish and English; agent response language is configurable, retaining the existing Spanish-default assumption unless the user changes it.
- **S5 — Safety and delivery boundary.** Keep API credentials server-side; do not log negotiation contents by default; treat model output as untrusted; protect session isolation and request boundaries; do not send offers or contact counterparties. No public deployment, publishing, push, or release is authorized; obtain separate explicit authorization before any such action.
- **S6 — Portfolio demonstration.** Deliver the responsive form/brief/chat workflow already scoped in the prior plan, clear setup and limitations, and a repeatable localhost demonstration. This does not imply production readiness or public hosting.

## Tasks

| ID | S# / order / dependencies | Route / truthful initial status | Focused checks and completion criteria | Commit / evidence |
|---|---|---|---|---|
| R0 — Reconcile baseline without mutation | S1,S2,S5 / 0 / none | Inline, read-only / done | Confirmed HEAD `484720d`, T1/T2 ancestry, and current T3 paths with read-only Git status/log checks. Preserved `go.mod`, `go.sum`, `internal/agent/**`, the pre-existing change in the old plan, and all other worktree state. No reset, checkout, stash, clean, overwrite, or external scratch access occurred. | No commit; current read-only snapshot is recorded in L2. |
| T1 — Salvage standalone Go server foundation | S1,S2,S5 / 1 / R0 | Preserve committed implementation; no rewrite / done | Retain loopback-only server/configuration and health endpoint. Historical proof includes focused config/HTTP tests, full suite, vet, build and health smoke; do not repeat without a concrete reason. | `50e25f5da62f1ee6b95015b4288aeaf0c8df730c`; historical close L13. |
| T2 — Salvage negotiation domain contracts | S1,S2,S3,S4 / 2 / T1 | Preserve committed implementation; no rewrite / done | Retain validated input, evidence/authority constraints, brief and locale contracts. Historical proof includes domain RED/GREEN, full suite, vet and formatting checks; do not repeat without a concrete reason. | `484720ded95f9acece1d50904e1b2f1e402bc083`; historical close L20. |
| R1 — Remove verifier setup/cache/time-budget blockers | S2 / 3 / R0,T1,T2 | Inline preflight / done | The user authorized one use of `/var/tmp/odd-negotiation-web-app-restart-t3-20261020` (absent at preflight), read-only `/home/ghandy/go/pkg/mod`, and read/write `/home/ghandy/.cache/go-build`. Created only the approved scratch root and its `tmp` directory. With `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`, Go 1.26.4 and `go list -mod=readonly -deps ./internal/agent` succeeded using those caches. No downloads, external alternatives, or cleanup. The exact paths and remaining one-attempt scope are in L5. | No commit; preflight evidence is in L5. |
| T3 — Reassess and close the existing ADK adapter candidate | S1,S2,S3,S4,S5 / 4 / R0,R1,T2 | Inline candidate review, then one independent verifier / done; focused verifier passed and committed-range assessment is medium / under budget | Inspect the current candidate in place against the T3 contract; correct only a concrete defect. Preserve fake-provider coverage for official ADK/Gemini wiring, structured brief validation (including incomplete/unknown/trailing JSON), evidence and authority limits, locale instructions, provider errors/cancellation, credentials, and session context/isolation. Parent checks already recorded as passing in L68; reuse them only if the candidate is unchanged, otherwise run the focused test and applicable full checks once, serially, with a validated budget and record exact command/exit/stdout/stderr. The independent verifier must focus on ADK credential/session/output-validation risks and the specific S2/S3/S4 evidence, not redundantly rerun the full suite. A setup failure before a check starts is not a test failure; a started check exiting 124 is a failed timeout, not a pass or assertion failure. No Gemini call. The user authorized one fresh independent attempt against this candidate and exact paths in L5. Any further attempt or any additional external path requires new exact authorization. Complete only when applicable checks pass, independent review accepts the linked specs, and the candidate has a separately recorded commit. | `c3f035b` (`feat(agent): integrate Google ADK negotiation adapter`); parent, independent, and native assessment evidence in L7–L8. |
| T4 — Implement bounded HTTP workflow and sessions | S1,S3,S4,S5 / 5 / T3 | Inline / done; all four bounded slices implemented, focused-green, and assessed medium/under budget | Create/read/refine API operations, request boundaries, session isolation, no-mutation errors/cancellation, environment gating, and setup instructions are complete. Focused tests passed; full-suite/vet/browser proof remains for T7. | T4a create: `19fe741` (406 lines); T4b read/GetBrief: `a4e26e9` (315 lines); T4c refine: `be3fe6d` (345 changed lines); T4d startup/docs: `d843af8` (65 changed lines). Native assess L25. Tracking plan: `d2f11c5`; evidence in L10–L25. |
| T5 — Build bilingual form and brief workspace | S1,S3,S4,S5,S6 / 6 / T4; design gate G1 before UI edits | Inline / pending; G1 genuinely unresolved | Before UI implementation, obtain human confirmation of the permanent product name/brand and visual direction (the historical plan records no established identity or approved direction); do not reopen the confirmed audience, bilingual, or form-plus-chat scope. Then test template/handler and locale behavior, validation/loading/success/error states, keyboard flow, and desktop/mobile layouts. Complete when Spanish/English form and structured brief are usable with facts, assumptions, questions and draft suggestions clearly distinguished. | No commit; design decision and checks remain pending. |
| T6 — Add contextual chat to the brief | S1,S3,S4,S5,S6 / 7 / T5 | Inline / pending | Focus tests on form-to-chat continuity, sequential messages, locale selection, session isolation, provider/error recovery without losing typed text, and keyboard use; retain ordinary HTTP responses unless a separately justified plan change approves streaming. Complete when chat refines the same brief and context without exposing another session’s data. | No commit; no T6 implementation or checks yet. |
| T7 — Final integration, security and responsive verification | S1–S6 / 8 / T6 | Self-check followed by independent verifier / pending | Run full Go tests, vet, race checks where supported, standalone build, and a fake-provider browser walkthrough from form through brief and chat. Verify escaping of user/model text, server-only keys, no sensitive logging by default, request limits/origin protections, cancellation, session isolation, no counterparty actions, keyboard flow, and desktop/mobile behavior. Record exact outcomes and limitations. This is the later end-to-end gate, not a retry of T3 verification. | No commit; all integrated checks remain pending. |
| T8 — Finish documentation and reproducible local demo | S1–S6 / 9 / T7 | Inline / pending | Update user-facing setup and configuration instructions, bilingual behavior, local demo steps, privacy/safety limits, and unavailable proofs; demonstrate the whole workflow on localhost with no public deployment. Record completion evidence in this restart plan while leaving the old plan unchanged. Complete only when a reader can run and repeat the demo without committed credentials and the report makes no unsupported production/provider claims. | No commit; docs/demo and final evidence remain pending. |

**Recovery rule:** the T3 verifier runs only after R1 preflight, once, with no parallel checks and no hidden cache isolation. Do not retry a failed or timed-out check, clean scratch/cache, or use any external path without new exact authorization. Report setup failures separately from test/build failures and preserve all outputs. Do not proceed to dependent T4 until T3 is verified. Do not make a public deployment or publish as part of any task.

## Log

### L1
> mira existe este odd/tasks/negotiation-web-app.md y quier que el objetivo de este repo en esta carpeta sea una app web en go y google adk para que este en mi portafolio asi que crea un nuevo plan para que volvamos a hacer este proyecto desde el principio aprovechadno todo lo que esta ya listo pero donde sea un procesos de creacion desde el principio a fin para evitar cualquier problema pasado y lograr llegar a la meta y completar en proyecto con todos los elementos y sircuntancia

### L2 — Baseline and latest recorded T3 verification

- Read-only working-tree inspection observed HEAD `484720d` and: `M go.mod`, `M odd/tasks/negotiation-web-app.md`, `?? go.sum`, `?? internal/agent/`. `git log` confirmed T1/T2 ancestry. The old plan already has a pre-existing worktree change; this new plan does not modify it. T3 remains uncommitted. R0 is complete based on these read-only checks.
- Parent checks recorded in the historical plan's L68 passed: full suite, vet, build, gofmt, diff-check, and the agent race test. Latest independent T3 verifier record (historical L71): `go build -o /dev/null ./cmd/web` exited 0 with empty stdout/stderr. `timeout 120s go test ./...`, `timeout 120s go vet ./...`, and `timeout 120s go test -race ./internal/agent -count=1` each exited 124 with empty stdout/stderr. These are timeouts, not passing checks and not observed assertion failures; T3 remains independently unverified.
- Keep setup failures distinct: the earlier verifier setup using unsupported `cp --exclude` stopped before Go checks ran (historical L64); a cache-copy setup timeout likewise is not a test result. The protected external scratch locations and old stash are not inspected, reused, or cleaned by this plan.

### L3 — Parent plan review

- Reviewed the draft against the user's request and current repository status. Marked R0 done because HEAD, T1/T2 ancestry, and T3 paths were confirmed read-only; narrowed final UI checks to the prior plan's responsive and keyboard-flow scope.
- Added a guard against retrying independent verification on the unchanged T3 candidate without explicit user authorization, and made the new preflight avoid redundant full-suite runs in the verifier. No source code, dependencies, old plan, stash, or scratch paths were changed.

### L4 — Implementation authorization

> vamos a implementar el nuevo plan

- The user authorized implementation of this restart plan. Prior verifier evidence indicates the independent review needs an external copy; R1 requested exact authorization for a new scratch path and Go caches. No protected old scratch paths or stash were accessed.

### L5 — T3 verification preflight authorization

- The user authorized one fresh independent T3 verification using only `/var/tmp/odd-negotiation-web-app-restart-t3-20261020` (only if absent), read-only `/home/ghandy/go/pkg/mod`, and read/write `/home/ghandy/.cache/go-build`. The scratch path was absent; created that path and its `tmp` subdirectory only.
- Preflight command used `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`, `GOMODCACHE=/home/ghandy/go/pkg/mod`, `GOCACHE=/home/ghandy/.cache/go-build`, and `TMPDIR=/var/tmp/odd-negotiation-web-app-restart-t3-20261020/tmp`. `go version` reported `go1.26.4 linux/amd64`; `go list -mod=readonly -deps ./internal/agent` exited 0. No network, Gemini call, cleanup, or access to earlier scratch/stash occurred.
- R1 is done. T3 is in progress; use the exact authorization once and stop on any unavailability, timeout, or requirement for another external path.

### L6 — Independent T3 verification started

- Parent reviewed the agent/service implementation, tests, domain contract, and configuration without making code changes. Native assess returned risk `high`, `nativeRisk=unassessable` because candidate files are untracked; item-2 security escalation was applied, requiring independent verification. No native review lineage was started.
- Started verifier task `mvh14k3z-2-9x62` for the authorized one-time T3 check. It may use only `/var/tmp/odd-negotiation-web-app-restart-t3-20261020`, read-only `/home/ghandy/go/pkg/mod`, and read/write `/home/ghandy/.cache/go-build`; it will use a tar copy and run the focused ADK package suite once. No network, Gemini, cleanup, or additional path is allowed.
- T3 remains in progress; no check result or commit exists yet.

### L7 — Independent T3 verification passed

- Verifier task `mvh14k3z-2-9x62` created the candidate copy with the authorized tar pipeline; copy exit code was 0. It ran once in that copy with `GOMODCACHE=/home/ghandy/go/pkg/mod`, `GOCACHE=/home/ghandy/.cache/go-build`, `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`, and `TMPDIR=/var/tmp/odd-negotiation-web-app-restart-t3-20261020/tmp`:

```sh
cd /var/tmp/odd-negotiation-web-app-restart-t3-20261020/candidate
export HOME=/var/tmp/odd-negotiation-web-app-restart-t3-20261020
export TMPDIR=/var/tmp/odd-negotiation-web-app-restart-t3-20261020/tmp
export NODE_COMPILE_CACHE=/var/tmp/odd-negotiation-web-app-restart-t3-20261020/node-compile-cache
export NO_UPDATE_NOTIFIER=1
export GOMODCACHE=/home/ghandy/go/pkg/mod
export GOCACHE=/home/ghandy/.cache/go-build
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
timeout 600s go test ./internal/agent -count=1
```

- Exit code: 0. stdout: `ok github.com/GhandyP/43-negotiation-preparation/internal/agent 0.015s`; stderr: empty. No network, Gemini call, credential access, cleanup, or additional check was run. The verifier reported S1/S2/S3/S4/S5 met for the T3 adapter contribution; browser/UI and HTTP boundaries remain for T4–T7. It suggested two optional supplemental tests (service-level unsupported-locale rejection and direct ADK cancellation); neither exposed a defect, and no code change was made after the one authorized verification.
- The verifier's final repository status was unchanged. It noted `internal/agent/.tmp-t3-red-20260304/` was included in the full-workspace copy but did not inspect it; do not stage that path.

### L8 — T3 completed; T4 opened

- Commit `c3f035b` (`feat(agent): integrate Google ADK negotiation adapter`) contains `go.mod`, `go.sum`, and the four `internal/agent` source/test files; 1,071 lines added. The authorized independent focused test passed once (L7); parent `gofmt` and `git diff --check` passed. No code changed after verification. Risk: item 2 (credentials, untrusted model output, and session isolation).
- Initial committed-range ASSESS in the dirty main worktree was unassessable because untracked files were undeclared; START was safely rejected before mutation due to selection/candidate mismatch. In the clean detached worktree `.worktrees/t3-review-c3f035b`, the committed range from `484720d` assessed as `risk=medium`, `nativeRisk=medium`, `reviewDue=false`, reason `under_budget`. No native review start was due. The detached worktree is registered and remains untouched at `c3f035b`.
- Delivery strategy remains `feature-branch-chain`; T1–T3 total 1,831 authored changed lines across three commits from `main`, with T3 isolated as the risk-2 slice. No push or PR was created. Record and respect the next slice boundary before another commit.
- T3 is complete. T4 is now in progress; G1 remains a gate only before T5 UI edits.

### L9 — T4 HTTP and session contract

- Use `POST /api/negotiations` to create a negotiation from `domain.NegotiationInput` (201 + `domain.Brief`), `GET /api/negotiations` to read the current cookie-bound brief (200; no valid session returns 404), and `POST /api/negotiations/messages` with `{"message":"..."}` to refine it (200 + updated brief). Mutations require an HTTP same-origin `Origin` on a loopback host. The API accepts only `application/json`, strictly one JSON value, capped at 1 MiB. Responses are `Cache-Control: no-store`; provider errors are generic and never expose raw SDK details.
- Create sessions with 32 bytes from `crypto/rand`; store the opaque ID only in a host-only `negotiation_session` cookie with `HttpOnly`, `SameSite=Strict`, and `Path=/`. Keep sessions in memory; no persistence or server-side content logging. Enable Gemini service only when both `GOOGLE_API_KEY` and `GEMINI_MODEL` are set, without hardcoding a model or making real provider calls; `/healthz` continues without credentials.
- `Service.GetBrief` has been added with a lock-protected cloned snapshot; its behavior remains unverified because the pre-implementation test timed out (L11). The HTTP production code currently contains only the injection seam; route behavior remains to implement. The observed route RED and preserved health behavior are recorded in L10 and L12.

### L10 — Same-origin guard RED

- Command: `go test ./internal/http -run TestNegotiationMutationRequiresSameOrigin -count=1`; exit code 1.
- Output returned by the shell tool:

```text
--- FAIL: TestNegotiationMutationRequiresSameOrigin (0.00s)
    --- FAIL: TestNegotiationMutationRequiresSameOrigin/missing_origin (0.00s)
        server_test.go:27: status = 404, want 403; body = "404 page not found\\n"
    --- FAIL: TestNegotiationMutationRequiresSameOrigin/cross-origin (0.00s)
        server_test.go:27: status = 404, want 403; body = "404 page not found\\n"
FAIL
FAIL github.com/GhandyP/43-negotiation-preparation/internal/http 0.005s
FAIL
```

- This is the expected RED: the current health-only handler has no negotiation route. The shell tool did not provide stdout/stderr as separate streams; no implementation change was made.

### L11 — GetBrief test timed out

- Command: `go test ./internal/agent -run TestGetBriefReturnsDefensiveCopy -count=1`; the shell tool timed out after 30 seconds before reporting a test result. It supplied no stdout/stderr or exit code. This is a failed check, not a behavioral RED/GREEN; do not retry unchanged.
- T4 remains in progress. `internal/agent/service_test.go` contains the defensive-copy/read test, and `internal/agent/service.go` now has `GetBrief`; no test result exists after this implementation.

### L12 — Health behavior preserved after HTTP seam

- Command: `go test ./internal/http -run TestHealthEndpoint -count=1`; exit code 0. stdout: `ok github.com/GhandyP/43-negotiation-preparation/internal/http 0.007s`; stderr: empty.
- This confirms both existing health assertions remain green after introducing `NegotiationService` and `NewHandlerWithService`. It did not rerun the timed-out agent test.

### L13 — Agent brief reader implementation

- Added `Service.GetBrief(sessionID)` to return a lock-protected deep clone, reject blank IDs with `ErrInvalidSessionID`, and report missing sessions with `ErrSessionNotFound`. Its test has not run after this source change; the earlier timeout is not a behavioral result. Risk: item 2 (session data isolation).
- At the time of L13, the route implementation and `GetBrief` verification were still pending; later full-candidate results are in L15–L16. The current create-only slice and deferred read/refine work are recorded in L18.

### L14 — HTTP workflow RED batch

- Background command: `mkdir -p .tmp/t4-go && TMPDIR="$PWD/.tmp/t4-go" GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMODCACHE=/home/ghandy/go/pkg/mod GOCACHE=/home/ghandy/.cache/go-build timeout 120s go test ./internal/http -run 'TestNegotiation' -count=1`; job `job-1` exited 1 after 21s (not a timeout).
- The event supplied only this last-output excerpt; no stdout/stderr split was provided. The full log is in the tool-owned `/tmp` location and was not read because no further external path was authorized:

The event's last-output excerpt showed these expected missing-route failures: trailing JSON received 404 instead of 400; invalid input received 404 instead of 422; oversized input received 404 instead of 413; read/refine without a session returned the plain 404 page instead of the JSON session error; the wrong message method received 404 instead of 405; an unconfigured service received 404 instead of 503; and the cancellation case never reached the fake generator.

- The output demonstrates the expected absent-route failures; cancellation did not reach the fake generator. The task remains in progress; no route implementation was present during this run.

### L15 — T4 routes and service reader GREEN

- `TMPDIR="$PWD/.tmp/t4-go" GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMODCACHE=/home/ghandy/go/pkg/mod GOCACHE=/home/ghandy/.cache/go-build go test ./internal/http -count=1`; exit code 0, stdout `ok github.com/GhandyP/43-negotiation-preparation/internal/http 0.022s`, stderr empty.
- Under the same environment, `go test ./internal/agent -count=1`; exit code 0, stdout `ok github.com/GhandyP/43-negotiation-preparation/internal/agent 0.015s`, stderr empty. This includes the `GetBrief` defensive-copy test that timed out before implementation in L11; the post-implementation full package run is new evidence, not a retry of the unchanged timed-out candidate.
- `gofmt -w internal/http/server.go internal/agent/service.go` followed by `gofmt -l` on the four changed Go files and `git diff --check` exited 0 with empty output. No Gemini/API call or network access occurred. Main wiring, README setup, and the no-configuration test followed in L16. Risk: item 2 (session isolation and request-origin protection).

### L16 — T4 startup wiring and expanded HTTP GREEN

- Main now constructs the official ADK-backed service only when both `GOOGLE_API_KEY` and `GEMINI_MODEL` are nonblank; otherwise the server starts without generation service. Initialization errors produce a generic log message without raw provider details. No real key, Gemini call, or network was used. `README.md` now documents both environment variables, key handling, health availability, and the unavailable-generation `503` behavior.
- `cmd/web/main_test.go` checks both missing settings and whitespace-only settings without invoking provider initialization. `TMPDIR="$PWD/.tmp/t4-go" GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMODCACHE=/home/ghandy/go/pkg/mod GOCACHE=/home/ghandy/.cache/go-build go test ./cmd/web -count=1` exited 0; stdout `ok github.com/GhandyP/43-negotiation-preparation/cmd/web 0.006s`, stderr empty.
- After adding read-session-content isolation, blank-message no-mutation, and same-host/different-port origin assertions, the same offline environment ran `go test ./internal/http -count=1`; exit code 0, stdout `ok github.com/GhandyP/43-negotiation-preparation/internal/http 0.020s`, stderr empty. `gofmt -w internal/http/server_test.go` and `git diff --check` also exited 0 with empty output.
- The earlier full `go test ./internal/agent -count=1` remains green in L15; no agent source changed afterward. Main wiring, route behaviors, and no-provider startup are covered without external calls. Full suite/vet/browser proof belongs to T7. T4 is still in progress pending work-unit slicing, final diff review, native risk assessment, and commits. Risk: item 2 (session isolation and request-origin protection).

### L17 — Tracking plan committed; T4 slices bounded

- `d2f11c5` (`docs(odd): add negotiation web app restart plan`) committed only the 153-line restart task document. It does not contain T4 implementation; the original plan change remains untouched.
- After the commit, the branch counter reported 1,984 authored changed lines in four commits from `main` (prior T1–T3 work plus the plan). The established delivery strategy remains `feature-branch-chain`; this is accounting, not permission to publish. No push or PR was created.
- Before the next commit, T4 implementation is sliced by behavior: (1) bounded create/request boundary; (2) session-bound read and `GetBrief`; (3) contextual refinement; (4) startup configuration and README. Keep each slice near 400 authored changed lines, include its tests/docs, and verify staged stats before committing. Split again rather than exceed the review budget. T4 remains in progress.

### L18 — T4a bounded create boundary GREEN

- The current implementation has been reduced to the create/request-boundary slice so later read/refinement behavior can be committed separately. GET/read and POST/refine route code/tests are deferred to subsequent slices; the earlier full-candidate results in L15–L16 are historical and do not verify this reduced candidate.
- Current tests cover create status/body/cookie, same-origin enforcement including a port mismatch, strict JSON/content-type/size and input validation without service calls, plus preserved health behavior. Under the offline environment from L15, `go test ./internal/http -count=1` exited 0; stdout `ok github.com/GhandyP/43-negotiation-preparation/internal/http 0.023s`, stderr empty. `gofmt -l` and tracked/staged `git diff --check` passed with empty output.
- Risk: item 2 (origin and session boundaries). T4 remains in progress.

### L19 — T4a create boundary committed

- `19fe741` (`feat(http): add bounded negotiation creation API`) commits `internal/http/server.go`, `internal/http/service.go`, and `internal/http/server_test.go`: 406 added lines. It provides the bounded, validated, same-origin POST creation boundary, opaque host-only session cookie, generic API errors, and preserves health behavior. The focused test and formatting/whitespace checks passed in L18 before commit; no provider call or network access occurred.
- This was the first T4 behavior slice. GET/read, POST/refine, and startup wiring were planned as separate follow-up slices; the read slice is recorded in L20. T4 remains in progress.

### L20 — T4b session-bound read GREEN

- Added GET `/api/negotiations` bound to the host-only session cookie, with `Service.GetBrief` returning a lock-protected cloned brief. Tests now verify A/B cookie reads return distinct session content, missing/unknown sessions return the exact 404 contract, locale/context stays isolated, and cancellation leaves no committed session.
- Under the offline environment from L15, `go test ./internal/http -count=1` exited 0; stdout `ok github.com/GhandyP/43-negotiation-preparation/internal/http 0.022s`, stderr empty. The full agent package command `go test ./internal/agent -count=1` exited 0; stdout `ok github.com/GhandyP/43-negotiation-preparation/internal/agent 0.017s`, stderr empty. These runs were performed after the read slice was added.
- `gofmt -l` on the changed Go files and `git diff --check` exited 0 with empty output; staged checks passed before commit. The T4b implementation/test diff was 286 authored lines before task-log updates. Startup wiring remains uncommitted and was not retested after the current HTTP refactor; no Gemini call or network access occurred. Risk: item 2 (session isolation). T4 remains in progress.

### L21 — T4b session read committed; next slice bounded

- `a4e26e9` (`feat(http): add session-bound brief reads`) commits the `GetBrief` implementation/test and GET session route/tests, 315 changed lines including the task-log update. Its HTTP and agent package checks, gofmt, and diff-check are recorded in L20; no provider/network call occurred.
- The branch counter reported 2,695 authored changed lines in six commits from `main`. Keep the established `feature-branch-chain` strategy and do not publish. Before the next commit, the bounded T4c slice is only `POST /api/negotiations/messages` refinement, its context/validation/error/no-mutation tests, and the route registration. Startup/configuration and README remain T4d; keep them separate. T4 remains in progress.

### L22 — T4c contextual refinement GREEN

- Added `POST /api/negotiations/messages` with session-bound refinement, same-origin enforcement, strict bounded JSON, blank-message validation, safe provider errors, and cancellation handling. Tests assert A/B session context and locale isolation, unchanged briefs after invalid input/provider failure/cancellation, exact error/method/origin contracts, and no session cookie on refinement.
- Under the offline environment from L15, `go test ./internal/http -count=1` exited 0; stdout `ok github.com/GhandyP/43-negotiation-preparation/internal/http 0.040s`, stderr empty. `gofmt -l` on all changed HTTP Go files and `git diff --check` exited 0 with empty output.
- The T4c code/test slice is 330 diff lines before this task-log update (325 additions, 5 deletions); it remains below the review budget. No Gemini/API call or network access occurred. Startup wiring/docs and final native risk assessment remain; T4 is still in progress. Risk: item 2 (session isolation and request-origin protection).

### L23 — T4c refinement committed; T4d bounded

- `be3fe6d` (`feat(http): add session-bound refinement endpoint`) commits the messages route, session-context/error/cancellation tests, and task-log update: 338 additions and 7 deletions (345 changed lines). The focused HTTP test, formatting, and whitespace results are in L22. No provider/network call occurred.
- The branch counter reported 3,026 authored changed lines in seven commits from `main`; retain the `feature-branch-chain` strategy and do not publish. Before the next commit, T4d is limited to `cmd/web` environment wiring, its no-configuration test, README setup text, and the task-log evidence. Re-run `cmd/web` and applicable HTTP/agent focused checks after that integration. T4 remains in progress.

### L24 — T4d configured startup GREEN

- Main enables the ADK-backed service only when both `GOOGLE_API_KEY` and `GEMINI_MODEL` are nonblank; absent/whitespace-only settings leave the service unavailable while health still starts. Initialization failure logging is generic. README documents both settings and the keyless health path. No real credential, Gemini request, or network call was used.
- `cmd/web/main_test.go` covers both missing/blank settings without calling provider initialization. Under the offline environment from L15, `go test ./cmd/web -count=1` exited 0; stdout `ok github.com/GhandyP/43-negotiation-preparation/cmd/web 0.010s`, stderr empty. `gofmt -l cmd/web/main.go cmd/web/main_test.go` and `git diff --check` passed with empty output.
- T4d has 52 code/doc diff lines before the task-log update (50 additions, 2 deletions). T4 implementation is complete in four behavior slices; the final T4d commit and native risk assessment remain. Risk: item 2 (credential and session boundaries).

### L25 — T4 closed; committed-range native assessment

- `d843af8` (`feat(web): configure ADK service from environment`) commits T4d in 65 changed lines. The focused `cmd/web` test and formatting/whitespace checks are recorded in L24. Branch counter: 3,079 authored changed lines in eight commits from `main`; the selected delivery strategy remains `feature-branch-chain`. No push, PR, or public release occurred.
- Review mode status was `receipt-driven development: on (decided by global)`. `gentle_review` ASSESS used `baseRef=be3fe6d944163852b919a410ba8d2a46b258d202` and `committedOnly=true`, isolating the T4d commit. Result: `risk=medium`, `nativeRisk=medium`, 4 paths/65 lines, `reviewDue=false` (`under_budget`), `rddLine=on`; `candidate.consumed=false`, `nativeReviewOutcome=unknown`, `outcome_source=unknown`. ASSESS plan: `writerSelfVerification=true`, `structuralReadbackOnly=false`, `independentVerifier=false`; no review lineage or independent verifier was started. This assessment is not a native review approval.
- T4 is complete. The next commit is limited to this task-log closeout; T5 UI source remains gated on the human G1 decision for permanent name/brand and visual direction. Full suite/vet/browser proof remains in T7. Risk: item 2 (credential, request-origin, and session boundaries).
