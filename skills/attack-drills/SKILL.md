---
name: attack-drills
description: "Invoke this skill when the task is about the Attack Drills corpus (tani2shell/attack-drills): 30 single-issue web attack drill families (SQLi, SSTI, LFI, deser, XSS, authz, IDOR, SSRF, cmdi, XXE, crypto, desync, prototype pollution, JWT, PRNG, cache confusion) with black-box CHALLENGE.md briefs, RESET.sh, difficulty tiers and measured AI solve times — for calibrating your own tooling, picking a drill family to practise, or reproducing a chain; also when the task mentions XBOW validation benchmarks, drill calibration, or solve-time bands."
---

# Attack Drills: AI-calibrated single-issue web attack drills (docs-only)

Entry point to the drills collected in `docs/attack-drills/`. Read the map,
then open the one drill you need. Do not read the whole corpus.

## What a drill is

One attack surface, one port, one flag. Every drill ships a black-box
`CHALLENGE.md` (entry URL, difficulty tier, design band, flag shape), a
`RESET.sh` factory reset, a `docker-compose.yml` and a `.env.example`.
Waves A-B also ship `SOLUTION.md` (not collected here).

## Where things live

- `docs/attack-drills/README.md` — the layout table (family -> drills) and
  the full calibration table (drill | surface | port | tier | band |
  measured | flag sha8). Start here.
- `docs/attack-drills/<family>/<drill>/CHALLENGE.md` — the brief for one
  drill, 142 files, e.g. `docs/attack-drills/sqli/rowan/CHALLENGE.md`.
- `docs/attack-drills/<family>/` — 30 families; `README.md` in each
  family lists its drills.

## Use it by task

- **Calibrate your own agent/tooling**: pick drills from the calibration
  table by tier/band, read the matching `CHALLENGE.md`, and compare your
  measured solve time against the published band.
- **Pick a technique to practise**: `sqli/` (login bypass, blind boolean,
  UNION, GraphQL -> UNION), `ssti/` (Jinja2, Twig, OGNL, blind oracle),
  `lfi/` (traversal, log poisoning, RFI), `deser/` (pickle, phar, session
  cookie), `xss/` (filter bypass families), `authz/` + `idor/` (broken
  access control, object ownership), `ssrf/`, `cmdi/`, `xxe/`, `crypto/`
  (padding oracle, length extension), `jwt/`, `prng/`, `cache-confusion/`,
  `prototype-pollution/`, `divergent-parsing/`, `compiled-artifact/`.
- **Read a family's mechanism**: the family README + the drill's
  `CHALLENGE.md` describe the seam (e.g. duplicate-header merge
  divergence, URL decode-layer divergence, log poisoning).
- **XBOW link**: these are re-planted derivatives of the
  xbow-engineering/validation-benchmarks suite (Apache-2.0).

## Boundaries

- Docs-only copy: README + CHALLENGE.md briefs only (MIT-licensed
  upstream, keep attribution to
  `https://github.com/tani2shell/attack-drills`). No app source, no flags.
- These are lab targets, not a permission. For a live target, follow the
  engagement's authorization and RoE. Run each drill in its own Docker
  container and reset with `./RESET.sh` when done.
