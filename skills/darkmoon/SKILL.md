---
name: darkmoon
description: "Invoke this skill when the task is about DarkMoon (ASCIT31/Dark-Moon), the open-source autonomous AI penetration testing platform: its 50 specialist sub-agents (web, APIs, Active Directory, Kubernetes, cloud AWS/Azure/GCP, CI/CD, databases, firmware, AI/LLM endpoints), the Privacy Gateway tokenization, MCP-backed controlled execution, evidence-not-scores findings and the STATUS QUALIFICATION rules (EXPLOITED / CONFIRMED / UNCONFIRMED), attack-path exploration, cyber-score methodology, or the platform's deployment, MCP API and security threat model docs."
---

# DarkMoon: autonomous AI pentest platform (docs-only)

Entry point to the DarkMoon docs collected in `docs/darkmoon/`. Read the map,
then open the one page you need. Do not read the whole corpus.

## Where things live

- `docs/darkmoon/README.md` - product overview, feature grid, performance and
  limits, quick start, deployment.
- `docs/darkmoon/docs/full.md` - the full product/deployment manual (3494 lines):
  install, `.opencode.env`, volumes, architecture, terminal explorer.
- `docs/darkmoon/docs/` - 10 pages incl. `mcp.md`, `security-threat-model.md`,
  `cyber-score-methodology.md`, `remediation-agent.md`,
  `logging-findings-guideline.md`, `maintenance-windows.md`,
  `n8n-integration.md`, `rebuild-and-troubleshooting.md`,
  `security-events.md`.
- `docs/darkmoon/agents/<name>.md` - the 51 shipped specialist sub-agent
  prompts (one per surface, e.g. `pentest.md`, `ad.md`, `wordpress.md`,
  `kubernetes.md`, `aws.md`, `graphql.md`, `mobile.md`, `pki-adcs.md`).

## How the platform works (from the docs)

- One orchestrator reasons, plans and dispatches **specialist sub-agents** per
  surface it discovers; 50 agents, chained end to end.
- **Privacy Gateway**: real IPs, hosts, URLs and credentials become reversible
  deterministic placeholders, rehydrated only locally when a tool runs.
- **Controlled execution**: the AI never runs commands itself - every action
  goes through a logged MCP interface.
- **Evidence, not scores**: each finding ships with the exact command and raw
  output; a retest re-runs the exploit to confirm a fix.
- Local model support (Ollama, llama.cpp) keeps infrastructure values on the
  operator's perimeter.

## Finding status (the rule that governs all sub-agents)

- `EXPLOITED` impact executed end-to-end (data extracted / action done / access gained).
- `CONFIRMED` impact demonstrated: exact request/payload + raw response + extracted data or execution trace.
- `UNCONFIRMED` real lead, impact not yet demonstrated - still reported, severity <= low, CVSS <= 3.9.

Before writing CONFIRMED/EXPLOITED, adversarially challenge the claim; keep it
UNCONFIRMED if the evidence is only an observation.

## Use it by task

| Task | Open |
|---|---|
| What DarkMoon does / limits | `docs/darkmoon/README.md` |
| Deploy, env vars, volumes, troubleshooting | `docs/darkmoon/docs/full.md`, `rebuild-and-troubleshooting.md` |
| MCP API and tool contract | `docs/darkmoon/docs/mcp.md` |
| Threat model / security events | `security-threat-model.md`, `security-events.md` |
| Scoring / remediation / finding logging | `cyber-score-methodology.md`, `remediation-agent.md`, `logging-findings-guideline.md` |
| Per-surface methodology (AD, K8s, cloud, WP, GraphQL...) | `docs/darkmoon/agents/<name>.md` |

## Boundaries

- Docs + agent prompt files only (AGPL-3.0/GPL-3.0 upstream, keep attribution
  to `https://github.com/ASCIT31/Dark-Moon`). No service source, no credentials.
- These are lab/self-hosted tool descriptions, not a permission to test. For a
  live target, follow the engagement's authorization and RoE.
