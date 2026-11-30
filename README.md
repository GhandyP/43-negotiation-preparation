# Negotiation Preparation

A standalone Go web app for one person preparing a negotiation. Enter an objective, sourced facts, and limits; review a structured brief; then refine that same draft with contextual chat. Go serves the interface and uses the official Google Agent Development Kit (ADK) for Go to generate drafts with Gemini.

## Run locally

Requires Go 1.25 or newer. Start without provider credentials to inspect the interface and check that the server is working:

```sh
GOOGLE_API_KEY= GEMINI_MODEL= HTTP_ADDR=127.0.0.1:8080 go run ./cmd/web
```

Open [http://127.0.0.1:8080](http://127.0.0.1:8080). In another terminal, `curl -fsS http://127.0.0.1:8080/healthz` should return `{"status":"ok"}`. In this mode the workspace loads, but submitting a valid draft request returns `503` and the form keeps your input. The health endpoint checks the local server, not Gemini.

| Variable | Purpose |
| --- | --- |
| `HTTP_ADDR` | Defaults to `127.0.0.1:8080`. Only loopback IP addresses and valid TCP ports are accepted. |
| `GOOGLE_API_KEY` | Server-side Gemini API key. Set it in your shell or secret manager, not in source control. |
| `GEMINI_MODEL` | Gemini model ID available to your account. Generation requires both this and `GOOGLE_API_KEY`. |

## Walk through a fictional negotiation

This walkthrough requires a configured Gemini provider and sends the sample to Google. If you do not want to make an external request, use the credential-free check above and the fake-provider tests below instead.

1. Set both provider variables in your environment and run `go run ./cmd/web`. Open the server's loopback URL.
2. Enter **Renew a fictional software license without exceeding the current budget** as the objective. Add **The renewal quote is $10,000** as a fact and **Fictional vendor quote Q-001** as its source. Add **Decide by Friday** as a constraint. Leave concession limits blank to see a draft without suggested concessions.
3. Choose a **Draft language** and submit. Review linked evidence and assumptions separately. Check the draft against your own sources; a linked source is not independently verified.
4. In **Refine this draft**, enter **Add questions about renewal notice and payment terms**. The same brief updates; the server does not return a separate chat reply.
5. Change the interface language. Spanish is the default; English is also available. This changes the interface, not the language of an existing brief or its refinements. Choose a different draft language before creating a new brief to change the response language.
6. Reload while the server is still running and the session cookie is available. The latest brief returns, but the visible chat transcript does not. In a separate private browser session, the workspace starts empty.

## Verify without a provider

```sh
go test ./...
go test -race ./...
go vet ./...
go build -o /tmp/negotiation-preparation ./cmd/web
node --test internal/http/ui/chat_test.cjs
```

The tests use local doubles instead of Gemini credentials. The Node tests run against a simulated DOM and do not replace a browser walkthrough. For an offline run, the Go modules must already be cached; set `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off` to prevent toolchain and module downloads.

## Architecture and limits

`cmd/web` wires the loopback server and provider configuration. `internal/http` serves the embedded HTML, CSS, and JavaScript plus the session-bound JSON API. `internal/domain` defines the brief and validates its evidence links and concession limits. `internal/agent` maintains session context in memory and uses the ADK adapter for generation.

This is a local, single-user app without accounts, durable storage, or a public deployment setup. Restarting the server clears its state. The app does not approve or send offers or contact counterparties. When Gemini is enabled, negotiation input and refinement context are sent to Google: use fictional data for demos and don't submit confidential information without permission.
