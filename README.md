# Negotiation Preparation

A local web application for preparing evidence-separated negotiation briefs. The project is being rebuilt as a standalone Go application with Google ADK.

## Run the local server

Go 1.25 or newer is required.

```sh
go run ./cmd/web
```

The server listens on `127.0.0.1:8080` by default. Set `HTTP_ADDR` to another loopback IP and port to change the local address, for example:

```sh
HTTP_ADDR=127.0.0.1:9090 go run ./cmd/web
```

`GET /healthz` remains available without provider credentials. Enable negotiation generation by setting both `GOOGLE_API_KEY` and `GEMINI_MODEL` in the environment before starting the server:

```sh
export GOOGLE_API_KEY="<your-key>"
export GEMINI_MODEL="<supported-model-id>"
go run ./cmd/web
```

Without both values, the server still starts and keeps `/healthz` available; valid generation requests return a generic `503`. Keep the key out of source control.

## Product scope

The planned MVP is for an individual negotiator and will combine a negotiation form, a structured brief, and contextual chat. It will support Spanish and English. Negotiation content is sensitive: the application defaults to loopback, and this project does not include public deployment, accounts, or durable history.

The form, brief workflow, chat, and Google ADK integration are being implemented on the feature branch. No automated offer approval or external communication is in scope.
