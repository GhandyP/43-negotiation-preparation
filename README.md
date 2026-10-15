# 43 — Negotiation preparation

## Goal

Prepare an evidence-separated negotiation brief with scenarios, questions, and concession limits from supplied facts and constraints.

## Run the current prototype

From this case directory:

```bash
export GOOGLE_API_KEY="your-key"
go run .
```

`internal/adkhelper.Run` uses ADK Go v2.2.0, Gemini, and `gemini-flash-latest`; set `ADK_MODEL` to override the model.

Sample prompt:

```text
Prepare a negotiation brief from these facts and constraints.
```

## What exists now

- `main.go (exists)` sends facts and constraints to one focused Gemini ADK agent.
- The output is narrative text; fact sources, priorities, reservation points, concessions, scenarios, and unknowns are not typed.
- This is intentionally text-only: it does not retrieve records, calculate authorized limits, or communicate with the other party.

## Missing elements

- **Contract:** Define `NegotiationInput{objective, facts[], constraints[], authority}` -> `Brief{positions[], priorities[], scenarios[], questions[], concessionMatrix[], evidence[]}`.
- **ADK workflow:** Add fact-extraction and scenario-planning sub-agents with schemas and a negotiation session; prohibit autonomous offer tools.
- **Domain boundary:** Add CRM/contract/fact retrieval, approval-limit, currency, and audit adapters.
- **Fixtures and validation:** Cover conflicting facts, missing authority, currency/term differences, impossible concessions, and sensitive information.
- **Safety:** Separate facts from suggestions, hide confidential strategy from external parties, and require an authorized human before any offer or concession.

## Target structure

```text
43-negotiation-preparation/
├── main.go (exists)
├── README.md (exists)
├── workflow.go (next)
├── schema.go (next)
├── adapters/facts.go (next)
├── testdata/negotiation.json (next)
└── main_test.go (next)
```

## Implementation order

1. Define evidence, priority, scenario, authority, and concession schemas.
2. Add read-only fact retrieval and a negotiation session.
3. Implement deterministic limit/currency checks and conflict reporting.
4. Test missing authority, conflicting facts, and impossible concessions.
5. Add a human-approved offer draft; never expose or send it automatically.

## Done when

- [ ] Every material fact has a source and every concession has an authority limit.
- [ ] Conflicts and unknowns are visible in the brief.
- [ ] Fixtures cover currencies, terms, and sensitive-strategy boundaries.
- [ ] Offers and concessions remain drafts until an authorized human approves them.

## Next improvement

Define the evidence and authority model before adding any concession or offer action.
