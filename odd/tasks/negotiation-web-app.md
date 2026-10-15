# Negotiation web app — ODD plan
Objective: Build a standalone Go + Google ADK web app with a bilingual form, negotiation brief, and contextual chat. Status: implementation in progress; T1 done, T2 in progress, T3–T8 pending.
Branch: feat/negotiation-web-app. Delivery: ask-on-risk resolved as `feature-branch-chain`; no publishing planned. Checks: Go tests, HTTP integration tests, browser checks; exact runners established in T1.

## Specs

- **S1 — Fresh web application.** User: "vamos a construir desde cero este proyecto para que sea una app web". Acceptance: the proposed implementation runs independently of the original cookbook and provides a browser-based negotiation-preparation workflow. Proof: standalone build and browser walkthrough.
- **S2 — Required technology.** User: "con go y google adk". Acceptance: Go serves the application and integrates directly with the official Google ADK for Go. Proof: dependency/configuration inspection, deterministic adapter tests, and a separately reported real-provider smoke test when credentials are available.
- **S3 — ODD planning checkpoint.** User: "crea el plan con odd y me avisas cuando tengas el plan listo". Acceptance: this plan records scope, sequence, verification, and unresolved assumptions; notify the user when ready and stop before application implementation.
- **S4 — MVP interaction and audience.** User selections: "Formulario + chat" and "Negociador individual". Acceptance: an individual negotiator enters context in a form, obtains a brief, and refines that same negotiation through chat. Proof: browser flow and HTTP/session tests showing that follow-up messages retain the submitted context.
- **S5 — Bilingual experience.** User selection: "Bilingüe" (interface and agent responses in Spanish and English, with response language configurable). Acceptance: core UI copy is available in both languages and the user can configure the language of agent responses. Spanish is the initial default as an explicit assumption based on the requester's language. Proof: UI language-toggle and response-language tests.

## Tasks

The user authorized implementation of these work units. T1 is complete; T2 is in progress and T3–T8 are pending. Each unit includes its behavior, tests, and relevant documentation. Route decisions are re-evaluated before execution; independent high-risk verification supplements the listed route.

- **T1 | S1, S2 | done | inline | commit: 50e25f5da62f1ee6b95015b4288aeaf0c8df730c** Establish a standalone Go module, executable HTTP server, environment configuration, and health endpoint; replace the cookbook-only entry point. Compatibility decision: use official ADK Go v1.8.0 (`google.golang.org/adk`, Go 1.25 minimum); v2.6.0 requires Go 1.26.6 while the installed toolchain is 1.26.4 (evidence L10). Tests: default and explicit loopback config, reject non-loopback and malformed/signed/out-of-range ports, no-key health startup, exact health response and method handling, and standalone build. Dependencies: none.
- **T2 | S1, S4, S5 | in_progress | inline | commit: —** Define negotiation input, evidence, constraints, draft brief, conversation, and language-preference contracts. Propose deterministic checks for missing context and unsupported limits; distinguish supplied facts from generated assumptions. Tests: valid input, invalid input without state mutation, preservation of user constraints, and supported locale values. Dependencies: T1.
- **T3 | S2, S4, S5 | pending | inline | commit: —** Implement a thin direct ADK/Gemini adapter behind an application interface, with session context, configurable response language, and structured draft output. Keep one focused agent initially; do not require speculative multi-agent infrastructure. Tests: fake-provider output, language instruction, invalid model output, provider error, cancellation, and unavailable credentials. Report real Gemini execution separately from deterministic tests. Dependencies: T2.
- **T4 | S1, S4, S5 | pending | inline | commit: —** Implement create-negotiation, read-brief, and send-message HTTP operations with bounded request sizes, input validation, isolated sessions, configurable locale, safe error responses, and cancellation. Add request-origin protections appropriate to the chosen session mechanism. Tests: exact HTTP status/payloads, no cross-session context leakage, rejected requests leaving state unchanged, locale handling, and provider failures. Dependencies: T3.
- **T5 | S1, S4, S5 | pending | inline | commit: —** Build the responsive bilingual form and brief workspace with server-rendered templates, CSS, and minimal browser JavaScript. Define and confirm the visual direction before UI edits. Show empty, validating, loading, success, and error states; distinguish facts, assumptions, questions, and draft suggestions. Checks: Go template/handler tests, locale-toggle tests, keyboard flow, and desktop/mobile browser verification. Dependencies: T4.
- **T6 | S2, S4, S5 | pending | inline | commit: —** Add contextual chat alongside the brief, preserving initial form context and configurable response language, and show failed sends without discarding user text. Start with ordinary HTTP responses; add streaming only if justified and explicitly incorporated into the plan. Tests: form-to-chat continuity, sequential follow-ups, context isolation, response-language selection, error recovery, and keyboard interaction. Dependencies: T5.
- **T7 | S1, S2, S4, S5 | pending | independent verifier after own checks | commit: —** Verify the end-to-end workflow, bilingual behavior, and safety boundaries across server, agent, and browser. Check escaped model/user content, server-only API keys, confidential-context handling, and no external negotiation actions. Run unit/integration tests, race checks where applicable, build, and browser checks; use isolated fake-provider sessions. Real-provider smoke test requires an available key and permission to send the chosen sample to Google. Dependencies: T6.
- **T8 | S1–S5 | pending | inline | commit: —** Finish runnable setup instructions, bilingual configuration reference, limitations, and a reproducible demonstration. Reconcile observed checks and unavailable proof, update this document and its memory mirror, and report the outcome without claiming production readiness. Dependencies: T7.

## Log

### L1 — Original request, verbatim

> ok entonces ahora vamos a construir desde cero este proyecto para que sea una app web con go y google adk y ademas crea el plan con odd y me avisas cuando tengas el plan listo

### L2 — Product choice, verbatim

> Formulario + chat

### L3 — Current evidence

- Tracked application files before planning: `README.md` and `main.go`; `.gitignore` excludes `.atl/`.
- `main.go` imports `github.com/GhandyP/adk-go-enterprise-cookbook/internal/adkhelper`; that is not a reusable standalone dependency for this repository because of Go's internal-package boundary.
- No `go.mod`, web server, browser interface, or tests exist in this repository.
- The README describes negotiation preparation with evidence, scenarios, questions, and concession limits. That informs the proposed domain; it does not authorize every future feature mentioned there.
- No source code or dependency changes were made while preparing this plan.

### L4 — Proposed architecture, not additional approved requirements

```text
Browser: form + draft brief + contextual chat
                  |
          Go HTTP handlers
                  |
       Negotiation application service
             /              \
  Session-store interface    Agent interface
       |                         |
  In-memory MVP store       Google ADK for Go
                                 |
                               Gemini
```

Proposed layout: `cmd/web`, `internal/config`, `internal/domain`, `internal/app`, `internal/agent`, `internal/session`, `internal/http`, `web/templates`, `web/static`, and `testdata`.

- Use Go `net/http`, `html/template`, embedded static assets, and minimal JavaScript to keep one build/deployment unit and avoid an unnecessary frontend toolchain.
- Keep API keys server-side; configure through environment variables with a placeholder-only example file. Do not log negotiation contents or credentials by default.
- Use an in-memory store for an initial local MVP. State is lost on restart; durable history is explicitly not promised. Hide storage behind a narrow interface so persistence can be decided later.
- Target a local single-user MVP first, bound to loopback. A public repository does not imply permission to deploy a public service. Authentication, multi-user ownership, persistent storage, and public hosting require a separate deployment/scope decision.
- Propose an operational workspace: input form first, readable structured brief second, chat for refinement. On narrow screens, stack these in that order. UI and agent responses are bilingual (Spanish and English); Spanish is the initial default as an assumption based on the requester's language. There is no established brand. Final visual direction and permanent product name remain open; no mockups or design system have been created.
- ADK handles model orchestration and conversation context; Go owns validation and deterministic limits. Model text is untrusted display content, not authority to approve or send concessions.
- No autonomous offers, outbound messages to a counterparty, CRM integration, uploads, payments, or production deployment in the proposed MVP. These are scope recommendations, not new user requirements.
- Do not promise a particular ADK release or model alias based solely on the inherited README. T1 verified official module/API and Go compatibility before choosing v1.8.0 for T3.

### L5 — Verification and execution policy

- For deterministic behavior, observe RED before the implementation, then GREEN; keep relevant existing behavior tests. Do not claim test-first evidence for documentation-only planning.
- Use fake agent/session interfaces for routine tests; do not spend provider quota or send real confidential negotiations during automated checks.
- Planned commands after a runnable module exists: `go test ./...`, `go test -race ./...` where supported, `go vet ./...`, and `go build ./cmd/web`. Browser checks exercise the complete form-to-chat path, not only screenshots.
- SDK dependencies, session/security boundaries, concurrency, and external-provider failure paths trigger independent verification. Assess source-mutating candidates under the user-owned RDD switch; never infer native review consent from this plan.
- T7 is the final integration gate, not a reason to postpone per-unit security checks or required independent verification.
- Implementation forecast: approximately 1,500–2,500 authored changed lines excluding generated files; rough planning estimate, not a cap. Keep behavior, tests, and documentation together in reviewable work-unit commits. The selected `feature-branch-chain` strategy shapes future review slices only; no push, PR, or merge is authorized by that choice, and no publishing is planned in T1.
- Planning verification: check document structure, spec/task references, dependency order, exact quoted request and selection, and separation of approved scope from recommendations. Application tests and live ADK calls are not applicable at this checkpoint.

### L6 — Planning checkpoint

The requested deliverable was this plan. Implementation remained unstarted because the user asked: "crea el plan con odd y me avisas cuando tengas el plan listo". This historical checkpoint is superseded by the later implementation authorization.

### L7 — Implementation authorization, verbatim

> vamos a implementar ese plan con todos los elementos y estructuras

### L8 — Product interview answers

- Primary audience: "Negociador individual" — one person prepares and refines their own briefs.
- Language: "Bilingüe" — interface and agent responses in Spanish and English, with response language configurable.
- Brand: "No hay identidad establecida" — create a new visual direction; no existing brand asset or reference was supplied.
- The user selected the plan's proposed local, single-user MVP; persistent history, accounts, and deployment remain outside this implementation scope unless later authorized.

### L9 — Implementation kickoff

Created branch `feat/negotiation-web-app`. The repository's base `main.go` still imports a cookbook-only `internal` package, and the repository has no `go.mod`; T1 replaces that entry point. Product identity and bilingual scope are confirmed. The detailed visual world remains open and must be resolved before T5. No source implementation changes have been made yet.

### L10 — Official ADK compatibility evidence

- Local toolchain: `go version go1.26.4 linux/amd64`.
- Official `google/adk-go` release v1.8.0 (`https://github.com/google/adk-go/releases/tag/v1.8.0`) declares module `google.golang.org/adk` and `go 1.25.0` in `go.mod`; its official quickstart uses `gemini.NewModel` with `google.golang.org/genai` and a server-side `GOOGLE_API_KEY` (`examples/quickstart/main.go`).
- The official v1.8.0 `session/service.go` exposes `session.InMemoryService()`; `examples/web/main.go` wires it as the session service.
- The checked v2.6.0 release declares module `google.golang.org/adk/v2` and `go 1.26.6`, newer than the installed toolchain. Decision: pin v1.8.0 rather than trigger an implicit toolchain download or global upgrade.
- Sources: `https://github.com/google/adk-go/blob/v1.8.0/go.mod`, `https://github.com/google/adk-go/blob/v1.8.0/examples/quickstart/main.go`, `https://github.com/google/adk-go/blob/v1.8.0/session/service.go`, and `https://github.com/google/adk-go/blob/v2.6.0/go.mod`.

### L11 — T1 independent finding and correction

- The first independent verifier found that `HTTP_ADDR=127.0.0.1:+18081` was accepted because `strconv.Atoi` accepts a leading plus sign.
- Reproduced with a regression case in `internal/config/config_test.go`: `go test ./internal/config` failed on `127.0.0.1:+18081` before the fix (RED).
- Added strict ASCII-decimal validation before integer conversion. The focused config test now passes (GREEN); `go test ./...`, `go vet ./...`, standalone build, `git diff --check`, `gofmt -l`, and live `/healthz` smoke without `GOOGLE_API_KEY` passed after the fix.
- Post-fix independent verification passed for the T1 slice: loopback defaults and validation, signed-port rejection, no-key startup, health response/method behavior, and `go test ./...`. It explicitly did not claim the full browser workflow or ADK integration complete; those remain pending in later tasks.
- T1 closed after work-unit commit `50e25f5da62f1ee6b95015b4288aeaf0c8df730c` and native assess; overall S1/S2 remain in progress across later work units.

### L12 — Delivery strategy, verbatim

> Cadena desde rama feature

The estimate exceeds 400 authored lines. The selected `feature-branch-chain` strategy determines future review slices; it does not itself authorize push, PR creation, or merge. No publishing is planned in T1.

### L13 — T1 work-unit close

- Commit: `50e25f5da62f1ee6b95015b4288aeaf0c8df730c` (`feat(web): bootstrap loopback Go server`) on `feat/negotiation-web-app`.
- Verification: `go test ./internal/config ./internal/http` passed; the signed-port regression was observed RED and `go test ./internal/config` passed after the fix; `go test ./...`, `go vet ./...`, `gofmt -l`, and `git diff --check` passed. A repo-local temporary binary built with `go build -o <temp>/server ./cmd/web` served live GET `/healthz` with `GOOGLE_API_KEY=''`, returning HTTP 200 and `{"status":"ok"}`. Independent post-fix verification passed for the T1 slice.
- Native assess of the committed range (`baseRef=main`, `committedOnly=true`) returned risk `medium`, `reviewDue=false`, `reviewDueReason=under_budget`; no native review was due.
- Risk: native medium; the executable server and loopback address guard were independently reviewed. No push, PR, or merge occurred.
- T1 is complete. Full S1/S2 acceptance and all remaining product behavior are pending.

### L14 — T2 test runner timeout

- The single `go test ./internal/domain` attempt timed out at the synchronous 30-second limit before returning test output. No RED result was observed; the command is treated as a failure.
- No retry, restart, or background migration was performed. T2 currently has test cases and a contract skeleton in `internal/domain`; behavioral validation has not started.
- The user authorized exactly one background run bounded by `timeout 120s`; the implementation is waiting for that result before proceeding. No subsequent retry is authorized.

### L15 — T2 retry authorization, verbatim

> Autorizar un intento de 120 s

This authorizes one `timeout 120s go test ./internal/domain` background run only. It does not authorize another retry if the run fails.

### L16 — T2 RED evidence

- Command: `timeout 120s go test ./internal/domain`; exit code 1 after 7 seconds. This was the single user-authorized run. It completed normally with expected assertion failures against the contract stubs; the 120-second timeout did not fire.
- Observed failures:

```text
--- FAIL: TestDefaultLanguagePreferenceUsesSpanish (0.00s)
    domain_test.go:12: DefaultLanguagePreference() = domain.LanguagePreference{Interface:"", Response:""}, want domain.LanguagePreference{Interface:"es", Response:"es"}
--- FAIL: TestNegotiationInputValidationFindsMissingRequiredDataWithoutMutation (0.00s)
    domain_test.go:24: Validate() issues = []domain.ValidationIssue(nil), want required objective error
    domain_test.go:27: Validate() issues = []domain.ValidationIssue(nil), want required fact source error
--- FAIL: TestNegotiationInputWarnsWhenFactsOrAuthorityAreMissing (0.00s)
    domain_test.go:42: Validate() issues = []domain.ValidationIssue(nil), want missing facts warning
    domain_test.go:45: Validate() issues = []domain.ValidationIssue(nil), want missing authority warning
--- FAIL: TestNegotiationInputRejectsUnsupportedLocales (0.00s)
    --- FAIL: TestNegotiationInputRejectsUnsupportedLocales/interface_locale (0.00s)
        domain_test.go:78: Validate() issues = []domain.ValidationIssue(nil), want unsupported locale for language.interface
    --- FAIL: TestNegotiationInputRejectsUnsupportedLocales/response_locale (0.00s)
        domain_test.go:78: Validate() issues = []domain.ValidationIssue(nil), want unsupported locale for language.response
--- FAIL: TestBriefValidationRequiresSourceEvidenceAndAuthorizedConcessions (0.00s)
    domain_test.go:105: ValidateAgainst() issues = []domain.ValidationIssue(nil), want unsupported evidence error
    domain_test.go:112: ValidateAgainst() issues = []domain.ValidationIssue(nil), want unsupported authority limit error
    domain_test.go:118: ValidateAgainst() issues = []domain.ValidationIssue(nil), want authority-required error
FAIL
github.com/GhandyP/43-negotiation-preparation/internal/domain 0.004s
FAIL
```
- GREEN: `gofmt -w internal/domain/domain.go internal/domain/domain_test.go && go test ./internal/domain` exited 0; output was `ok github.com/GhandyP/43-negotiation-preparation/internal/domain 0.003s`.
- `gofmt -l internal/domain` produced no output (formatted). The full-suite and vet attempts are recorded in L17; `git diff --check`, the work-unit commit, and native assess remain pending.

### L17 — T2 full-suite and vet timeout

- `go test ./...` and `go vet ./...` were each run once with a 30-second synchronous limit; both timed out without output or a reported process exit code. They are failures, not passing checks.
- `gofmt -l internal/domain` returned no output. `git diff --check` has not run.
- The user explicitly authorized exactly one bounded background attempt of each command, in separate jobs: `timeout 120s go test ./...` and `timeout 120s go vet ./...`. T2 is resumed for those checks only; if either fails or times out, do not retry it.

### L18 — T2 suite/vet authorization, verbatim

> Autorizar ambos una vez (120 s)

This permits exactly one background attempt of each command above and does not authorize retries.

### L19 — T2 full-suite result

- `timeout 120s go test ./...` (`job-2`) exited 0 after 11 seconds. `cmd/web` has no test files; config, domain, and HTTP packages all passed (cached).
- `timeout 120s go vet ./...` (`job-3`) exited 0 after 12 seconds with no output.
- `gofmt -l internal/domain` returned no output. `git diff --check`, staging review, the work-unit commit, and native assess remain pending.
