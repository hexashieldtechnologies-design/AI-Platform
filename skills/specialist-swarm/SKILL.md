---
name: specialist-swarm
description: "Run the built-in 150-role specialist-swarm review as coordinator: dispatch review_only intents with a catalog id (agent_a through agent_et) for source review, injection, SSRF, secrets/crypto, CORS, cloud config, Microsoft/Entra, and AWS account configuration (Agent CW-ET: account inventory, Organizations/SCP, IAM trust and permission policies, cross-account, Access Analyzer, root/break-glass, Identity Center, STS, access keys, KMS, Secrets Manager, S3, EBS, RDS, DynamoDB, VPC, security groups, NACL, public exposure, PrivateLink, load balancers, CloudFront/WAF, API Gateway, Lambda, ECS, EKS, ECR, EC2, SSM, CloudTrail, CloudWatch, AWS Config, GuardDuty, backup, ACM, Route 53, Cognito, AppSync, SQS/SNS, EventBridge, Step Functions, CodePipeline, CodeBuild/CodeDeploy, CloudFormation, Terraform, patch/CVE, resilience evidence). Use when the user asks for the specialist review, named agent roles, the specialist catalog, or a broad read-only review of supplied source, config exports, or AWS/Azure inventory."
---

# Specialist swarm: 150 named review roles

Code-owned, read-only parallel review. The catalog lives in
`agent/specialists.go` (`reviewSpecialists`, 150 entries, `agent_a` … `agent_et`),
is exposed by the `get_assessment_playbook` tool with `category: "specialist-swarm"`,
and is enforced in `agent/worker.go` (`intentReviewOnlySpecialist`,
`sourceReviewSpecialistSystem`) and `agent/tools.go` (`add_intent` validation).

## How it actually works (verified in code)

- The planner is the coordinator. For broad review of supplied source/config it
  calls `get_assessment_playbook(category: "specialist-swarm")`, reads the catalog,
  and creates one independent intent per selected role with:
  `review_only: true` and `specialist: "<catalog id>"`.
- `add_intent` rejects `review_only` without a valid catalog id
  (`agent/tools.go:1170`) and stores `specialist` in the intent payload.
- A worker that claims such an intent runs in the restricted lane
  (`agent/worker.go:464`): only `Read`, `LS`, `Glob`, `Grep`,
  `get_assessment_playbook`, `list_findings`, `record_fact`. No network, no shell,
  no edits, no skills/MCP, no `report_finding`.
- The system prompt is replaced by `sourceReviewSpecialistSystem(id)`, which
  injects the role Name + Focus and the steps of its bound playbook
  (`agent/worker.go:352`).
- Malformed review-only intents are forced into the `source-review` lane
  (`agent/worker.go:345`) — they can never widen.
- The catalog is a concurrency ceiling, not a job count: Worker count 1–50
  (default 3). Do not clone tracks to fill the pool.

## Playbook binding (Focus → guide)

Each specialist carries one `Playbook` id from `agent/assessment_playbooks.go`:
`source-review` (18), `secrets-crypto` (10), `logging-review` (8),
`injection-review` (7), `ssrf-review` (5), `dependency-review` (4),
`cors-review` (3), `cloud-config` (45), `aws-cloud-review` (50).

## AWS block (Agent CW → ET, `aws-cloud-review`)

| Range | Scope |
|---|---|
| CW–CX | account/region/resource inventory; Organizations + SCPs |
| CY–DA | IAM trust, permission policy, cross-account resource policies |
| DB–DE | Access Analyzer findings, root/break-glass, Identity Center, STS/session |
| DF–DH | access-key lifecycle, KMS key policy, Secrets Manager (values redacted) |
| DI–DM | S3 policy + data protection, EBS/snapshots, RDS/Aurora, DynamoDB |
| DN–DR | VPC routes/subnets, Security Groups, NACL, public exposure, PrivateLink/DNS |
| DS–DW | ALB/NLB listeners, CloudFront/WAF, API Gateway, Lambda |
| DX–EB | EKS identity/RBAC, ECR, EC2 metadata/role, SSM, CloudTrail |
| EC–EG | CloudWatch logs, AWS Config/drift, GuardDuty/Security Hub, backup/restore, crypto |
| EH–EN | ACM, Route 53, Cognito, AppSync, SQS/SNS, EventBridge, Step Functions |
| EO–ET | CodePipeline, CodeBuild/CodeDeploy, CloudFormation, Terraform AWS, patch/CVE, resilience evidence |

AWS roles review **supplied** exports only: no AWS API calls, no probing, no
enumeration. Missing evidence is listed as missing, not fetched.

## Coordinator loop

1. Inventory supplied files/evidence; pick only distinct applicable roles.
2. Create one `review_only` intent per role + named component, one question each.
3. Workers return facts: file/function/line, assumptions, fix direction,
   static-only status. Never "confirmed" from a version match or code pattern.
4. Merge duplicate root causes, independently verify cited paths, compare with
   existing evidence/findings.
5. Follow-up only when read-only, narrow, and resolving a named evidence gap.
   Stop when the track needs live access, credentials, or execution.

## Evidence to record and stop conditions

Record: selected tracks, intent IDs, exact locations, tests reviewed,
assumptions, static-only status, duplicate check, remediation, missing proof.
Stop: track needs live probing; file outside the supplied workspace; secret or
personal data appears (redact and stop); provider service/port scan/exploit
attempt requested; model/provider cannot hold the concurrency.

## Live lane (attack classes) — separate from this review lane

The read-only swarm above is for supplied source/config. For an in-scope live
target, the planner dispatches the same way but sets
`attack_class: "<id>"` (call `get_attack_catalog`) instead of `review_only`.
`agent/attack_catalog.go` holds 30 classes (sqli, nosqli, ssti, cmdi, xxe, ldapi,
xss, lfi, upload, deser, ssrf, authz, authbypass, jwt, csrf, cors, headers, cache,
desync, race, logic, massassign, graphql, api, openredirect, oidc, proto,
promptinj, crypto, requestforgery), each bound to a live playbook in
`agent/attack_playbooks.go` (web-injection, web-ssrf, web-authz, web-api,
web-logic). `attack_class` cannot be combined with `review_only`
(`agent/tools.go`), and the worker gets the class hint + playbook steps in its
system prompt (`agent/worker.go` `intentAttackClass`).

Loop contract: while a goal is unmet and an in-scope surface has an untested
applicable class, dispatch it; re-dispatch only on material new mechanics.

## Files to read when you need detail

- `docs/authorized-assessment-playbooks.md` — playbooks themselves and the
  catalog tables (lines 29–219 for the swarm and AWS/Microsoft blocks).
- `agent/assessment_playbooks.go` — `assessmentPlaybooks`, the
  `specialist-swarm` guide, and the code-owned boundary text.
- `skills/redamon/SKILL.md`, `skills/attack-drills/SKILL.md` — different
  domains; do not use them for this review lane.
