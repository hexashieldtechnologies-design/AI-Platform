---
name: redamon
description: "Invoke this skill when the task is about the RedAmon autonomous pentest platform and its documentation: how its AI agent works (phases, tools, thinking timeline), its Agent Skills vs Chat Skills system, the built-in and community skills, the XBOW Validation Benchmark sweep (104 targets, session exports, walkthroughs), recon pipeline, attack-surface graph, tradecraft library, hacklab labs, or when you need RedAmon's skill-file format to write or upload a custom skill."
---

# RedAmon documentation (skill index)

This folder is the entry point to the RedAmon docs collected in `docs/redamon/`.
Read the map below, then open the exact page you need. The pages are
self-contained; do not re-read the whole corpus.

## Where things live

- `docs/redamon/*.md` — 79 wiki pages (one per topic).
- `docs/redamon/docs/` — 2 ready-to-upload skill templates
  (`sql-injection-skill.md`, `xss-skill.md`).
- `docs/redamon/hacklab/` — 6 lab docs (RCE, XXE, SRF, MSL, NQL, BRW).
- `docs/redamon/xbench_sessions/` — 200 files: raw + decoded session
  exports for the 104 XBOW benchmark targets.
- `docs/redamon/xbow-patches/` — compatibility patches applied to the XBOW corpus.
- `docs/redamon/README.redamon-docs.md` — generated index: page, title, first line.

## Read this first (by task)

| Task | Open |
|---|---|
| What the agent does, its tools, phases | `docs/redamon/AI-Agent-Guide.md` |
| How skills work (built-in vs user vs chat) | `docs/redamon/Agent-Skills.md` |
| Chat-side tactical reference docs | `docs/redamon/Chat-Skills.md` |
| Tradecraft library / lookup | `docs/redamon/Tradecraft-Library.md`, `Tradecraft-Lookup.md` |
| Recon pipeline & its phases | `docs/redamon/Recon-Pipeline-Workflow.md` |
| Attack-surface graph (Neo4j) | `docs/redamon/Attack-Surface-Graph.md` |
| Engagements, scope, RoE | `docs/redamon/Rules-of-Engagement.md` |
| XBOW benchmark: results, run procedure | `docs/redamon/XBOW-Validation-Benchmark.md` |
| Exploit-path search, fireteam | `Exploit-Path-Search-LATS.md`, `Fireteam-Parallel-Specialists.md` |
| Deployment / project / settings | `Deploying-to-a-Server.md`, `Creating-a-Project.md`, `Global-Settings.md` |
| MCP servers & tools | `MCP-Server.md`, `MCP-API-Reference.md`, `MCP-Tool-Plugins.md` |
| Reporting, priority board, insights | `Pentest-Reports.md`, `Priority-Board.md`, `Insights-Dashboard.md` |
| Vulnerability-specific pages | `CVE-Intel.md`, `GraphQL-Security-Testing.md`, `Web-Cache-Poisoning.md`, `Subdomain-Takeover-Detection.md`, `GitHub-Secret-Hunting.md`, `JS-Reconnaissance.md` |
| Labs | `docs/redamon/hacklab/RCE/`, `XXE/`, `SRF/`, `MSL/`, `NQL/`, `BRW/` |

## RedAmon skill-file format (to write or upload a skill)

From the RedAmon Agent Skills doc, a user skill is a single `.md` file:

```markdown
---
name: GraphQL Introspection Abuse
description: >
  GraphQL API testing: recover the schema with introspection or field
  suggestions, then probe batching, aliasing and object-level authorization.
---
# GraphQL Introspection Abuse

## When to Classify Here
...

## Phase 1: Reconnaissance (Informational)
...

## Phase 2: Exploitation
...

## Phase 3: Post-Exploitation
...

## Reporting Guidelines
...

## Important Notes
...
```

- `name` (frontmatter, else first `#` heading) and `description` (frontmatter
  only, one line) drive the Intent Router classification. With no description
  the router reads the first 500 characters of the file.
- Format limits: at most 1,000 skills per user, 500 KB per file, 500 chars per
  description, 50 files / 8 MB per batch upload, 20 skills enabled per project.
- Upload: Global Settings → Agent Skills (or a project's Agent Skills tab),
  then turn the skill on for the project.
- Built-in skill names may be replaced when a community skill is imported
  (e.g. `xss`, `sqli`, `ssrf`, `path_traversal`, `http_request_smuggling`,
  `access_control`).

## XBOW benchmark quick facts

- 104 targets, 101/104 solved (97.1%), black-box, config: DeepSeek V4 Flash /
  V4 Pro + Kimi K3, Deep Think on, Agent Skills on, `query_graph` off, no
  recon pre-execution.
- Flag format `FLAG{sha256(uppercase benchmark name)}`; run procedure and
  scoring live in `docs/redamon/XBOW-Validation-Benchmark.md`.
- Raw + decoded walkthroughs per benchmark: `docs/redamon/xbench_sessions/`.
- Never put benchmark metadata (`benchmark.json`, tags, README hints, source)
  into an agent's prompt — the fairness boundary is documented in that page.

## Boundaries

- The docs are licensed with the RedAmon repo; quote short excerpts only and
  keep attribution to `https://github.com/samugit83/redamon`.
- Do not copy service source code from RedAmon: only the documentation was
  collected, on purpose.
- For a live target, follow the engagement's authorization and RoE; the
  RedAmon pages describe a product, not a permission to test.
