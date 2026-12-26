# How Open-CMMS Is Built & Tested

Open-CMMS is a local-first Go + vanilla JS / SQLite app. The engineering loop mixes local AI for high-volume browser work with cloud AI for multi-file architecture and root-cause fixes — then verifies the result with an adversarial QA harness that coding agents do not own.

## Why local vs. cloud AI

High-volume UI and browser passes are repetitive: open wizards, fill forms, click through assets / PMs / Work Orders, switch languages, re-run after a fix. Those loops run locally on **LM Studio** with **Qwen**, so token cost stays low and iteration stays fast.

**Grok Build** and **Grok Bot** take the harder work: multi-file Go + JS refactors, architecture decisions, root-cause triage across server and client, and structured bug-to-PR fixes. Cloud agents are reserved for work that needs broad repo context and careful change planning — not for grinding the same click path a hundred times.

In short: local AI burns cycles; cloud AI burns judgment.

That split keeps the cloud session short and high-signal. Local models absorb the volume. Cloud agents own the parts where a wrong edit can silently break auth, SQLite constraints, or a multi-language UI string path.

## Adversarial QA: stop letting agents grade their own homework

Coding agents are bad at grading their own work. Fixes that "look right" in unit tests still break real browser flows, RTL layouts, or first-run wizards.

Open-CMMS is exercised by a separate private adversarial Playwright harness called **Persona World**. At a high level:

- **16 distinct AI worker personas** drive real Chromium sessions against the running app.
- Coverage spans **16 languages** (including right-to-left).
- A full pass typically records **1,300+ clicks** and **1,000+ typed fields** across wizards, assets, PMs, Work Orders, campus / floor plans, printing, and imports.
- Failures come back as **structured bug handoffs** for coding agents to fix and re-verify — not as self-scored "all good" summaries from the same agent that wrote the code.
- Step-through debugging on failed paths makes it obvious *where* the UI or API diverged, without the coding agent inventing a green retest.

Persona World's internals (prompts, persona definitions, orchestration, scoring) stay private. What matters publicly is the split: builders build; a separate adversarial harness breaks things.

## What this workflow tests in practice

| Concern | What we learn |
| --- | --- |
| Multi-file refactoring | Whether Go handlers, SQLite schema, and vanilla JS stay consistent after cross-cutting changes |
| Tool-call reliability | Whether agents can drive Go builds/tests and Playwright harnesses without inventing green results |
| Bug-to-PR handoffs | Whether structured reports turn into focused, re-testable pull requests |
| Long-session token efficiency | Whether local loops absorb volume so cloud sessions stay short and high-signal |

Automated checks remain the baseline (`go vet`, `go test`, `go build`). Persona World is the adversarial layer on top — real browsers, real languages, real click paths — so shipping confidence does not rest on the coding agent alone.

## What stays out of this repo

This note describes the **flavor** of the loop, not the recipe. The private harness, its worker prompts, routing, and scoring stay out of Open-CMMS. Public docs here only cover how build and QA are split, and what a full adversarial pass exercises at a product level.
