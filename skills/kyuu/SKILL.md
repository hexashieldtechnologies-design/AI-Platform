---
name: kyuu
description: "Invoke this skill when the task is about KYUU (Link2theWorld/kyuu), the self-hosted CTEM and blue-team defense binary: defending against ARTEX and agentic offensive frameworks, the six-agent shared-blackboard defense orchestrator, cryptographic DFIR evidence bags (Ed25519 + Merkle + STIX 2.1), policy-gated containment and reversible blocking, canary traps and the AI tarpit, access-log behaviour signals for low-and-slow autonomous agents, or zero-config target resolution (L0/L1/L2)."
---

# KYUU: self-hosted CTEM + active blue-team defense (docs-only)

Entry point to the KYUU docs collected in `docs/kyuu/`. Read the map,
then open the exact page. Do not re-read the whole corpus.

## Where things live

- `docs/kyuu/AGENTIC_DEFENSE.md` — defending against ARTEX / agentic
  offensive frameworks (PentAGI, HexStrike, Cairn); the 5-pillar blueprint;
  behaviour signals and the "told, not blocked" list; how an action begins
  and ends (block first, then ask; decoy site).
- `docs/kyuu/MULTI_AGENT_DFIR.md` — six-agent shared-blackboard orchestrator,
  L0 -> L1 -> L2 zero-config target resolution, deterministic DFIR rules,
  evidence-bag format, containment modes and anti-lockout guards.
- `docs/kyuu/ARCHITECTURE.md` — package layout and design invariants.
- `docs/kyuu/` — 24 collected pages: ARCHITECTURE.md, FAQ.md, PLUGIN_GUIDE.md,
  FIXLAB.md, ABUSE_REPORTS.md, FIXES.md, CODE_CHECKS.md, TROUBLESHOOTING.md,
  UPKEEP.md, README.md, plus `releases/` (12 release notes) and
  `research/` (agentic attack field reports, zh-CN).

## Hard invariants (from the docs)

1. **Strictly blue-team, no hack-back.** Zero counter-scanning, zero
   outbound connections to attacker addresses, zero exploit payloads.
2. **Read-only by default, separate write identity.** Collection over
   `kyuu-ro` read-only SSH/APIs; writes only through `kyuu-enforce`,
   opt-in Cloudflare WAF tokens, explicit admin keys, or `--auto-contain`
   on the host KYUU runs on.
3. **Deterministic-first, optional LLM.** `--no-llm` gives identical
   findings, fingerprints, remediation commands and push order.
4. **Two-layer semantic redaction.** Raw files/logs/IPs/hostnames/paths
   never reach an external LLM; identifiers become stable placeholders
   (`IP_PUB_01`, `HOST_01`, `USER_01`, `PATH_01`) restored from the Vault.
5. **Forensic-Freeze-Before-Contain.** No firewall block, container pause
   or account/key quarantine until volatile telemetry is sealed into an
   Ed25519-signed `.kyuu-evidence.tar.gz` (`.enc`).
6. **Reversible, expiring controls.** Firewall rules default 24h (max
   168h), never close SSH ports or block `allow_cidrs`, written to the
   SHA-256 hash-chain Audit Ledger before they are sent; undo with
   `kyuu enforce rollback` / `kyuu enforce off`.

## Six-agent orchestrator (blackboard model)

`commander` (6 steps) -> Phase 1 parallel: `surface`, `identity`,
`deception`; then Phase 2 re-plan -> `forensics`; final `response`.
Monotonic mode escalation: `posture_defense` -> `intrusion_hunt` ->
`emergency_ir` on a DFIR compromise rule or Tier-1 canary `INTRUSION`.

## Behaviour signals for agentic attacks (access/SSH logs, decoys)

`nonexistent_path_probe`, `forbidden_diff_fuzz`, `auth_path_variant_sweep`,
`account_recovery_abuse`, `forged_oauth_callback`, `path_normalization_probe`,
`client_bundle_recon_chain`, `secret_files_taken`, `gateway_test_burst`,
`oob_callback_in_request`, `offensive_tool_header`, `auth_success_after_failures`,
`ssh_auth_success_after_failures`, `ssh_multi_account_attempt`,
`ssh_login_after_web_probe`, `one_shot_sources`, `blocked_before`,
(weak) `machine_cadence`, `strix_fixed_ua`.

## CLI quick reference

```sh
kyuu intel sync && kyuu audit --config kyuu.yaml --no-llm
kyuu defend https://app.example.com --no-llm
kyuu defend root@203.0.113.10:22 --ssh-key ~/.ssh/id_ed25519 --mode hunt --auto-contain dry-run
kyuu forensics capture root@host:22 --ssh-key ... --encrypt --stix-out incident.stix21.json
kyuu forensics verify ./evidence/<bundle>.kyuu-evidence.tar.gz.enc --check-ledger
kyuu enforce status | list --pending | approve <id> | rollback <id> | off
kyuu trap plan --config kyuu.yaml --callback-mode protocol_listener
kyuu tarpit   # non-root, read-only DMZ container, no egress, 20000 LLM tokens/day cap
kyuu serve --config kyuu.yaml --postgres 0.0.0.0:5432 --smtp 0.0.0.0:2587 --no-llm
```

## Boundaries

- Docs-only copy: only the documentation and the agent/defence design were
  collected (Apache-2.0, keep attribution to
  `https://github.com/Link2theWorld/kyuu`). No service code is duplicated.
- These pages describe a defensive product. For a live target, follow the
  engagement's authorization and RoE; do not run destructive commands the
  docs describe as human-reviewed.
