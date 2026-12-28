import { BookOpenCheckIcon, CircleAlertIcon, ShieldCheckIcon } from "lucide-react";

import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";

type Playbook = {
  id: string;
  title: string;
  when: string;
  prerequisites: string[];
  steps: string[];
  evidence: string[];
  stop: string[];
};

const workflow = [
  "Confirm the exact asset and operation are in scope. Discovery never expands authorization.",
  "Read existing assets, facts, findings, traffic, and completed work before planning another check.",
  "Choose one relevant playbook and confirm its prerequisites from recorded evidence.",
  "Run the smallest safe check that answers the current question; keep dependent steps sequential.",
  "Record the observation, evidence source, confidence, and any limitation immediately.",
  "Review the result independently, then choose one materially new next step or stop.",
];

const specialistSwarm = [
  "Coordinator reads supplied source/configuration and existing evidence, then selects only catalog roles that fit distinct review questions.",
  "It creates one independent intent per selected role and component. Each worker claims one intent; dependent questions stay serial.",
  "Review-only specialists can read/search local files and record evidence. Network, code execution, edits, skills/MCP, and finding reports are disabled for those intents.",
  "Planner reviews every result, checks file/line evidence, merges duplicate concerns, and queues a narrow follow-up only when needed.",
];

const awsCloudReviewSteps = [
  "Set the boundary from written authorization and supplied account/config exports; an account ID or public AWS endpoint does not grant scope.",
  "Inventory only supplied organization, resource, IaC, and findings files. Record missing evidence instead of fetching it.",
  "Review IAM trust and permissions, federation, session settings, and supplied Access Analyzer results.",
  "Read VPC routes, security groups, ACLs, load balancers, API policies, and public-resource declarations from config only; do not scan ports.",
  "Review storage, databases, KMS, secret references, backups, and encryption declarations. Redact secret values.",
  "Trace compute/container/serverless execution roles and event-source permissions through supplied definitions.",
  "Review supplied CloudTrail, Config, CloudWatch, GuardDuty, Security Hub, and patch/CVE evidence.",
  "Record exact file/resource references, assumptions, confidence, remediation, and missing runtime proof. Separate declared config from deployed state.",
];

const specialistCatalog: { id: string; name: string; focus: string }[] = [
  {
    id: "agent_a",
    name: "Agent A · Repository mapper",
    focus: "Map modules, entry points, trust boundaries, and relevant tests.",
  },
  {
    id: "agent_b",
    name: "Agent B · Entry-point tracer",
    focus: "Trace supplied values from handlers and jobs into internal calls.",
  },
  {
    id: "agent_c",
    name: "Agent C · Input-flow reviewer",
    focus: "Follow input normalization and type conversion through source paths.",
  },
  {
    id: "agent_d",
    name: "Agent D · Validation-guard reviewer",
    focus: "Check validation coverage across alternate handlers and error paths.",
  },
  {
    id: "agent_e",
    name: "Agent E · SQL construction reviewer",
    focus: "Inspect query construction and separation of values from instructions.",
  },
  {
    id: "agent_f",
    name: "Agent F · ORM/query reviewer",
    focus: "Review ORM filters, raw-query use, and parameter binding.",
  },
  {
    id: "agent_g",
    name: "Agent G · Template-output reviewer",
    focus: "Trace values into templates and review contextual escaping.",
  },
  {
    id: "agent_h",
    name: "Agent H · Process/expression reviewer",
    focus: "Review user-derived values reaching process or interpreter APIs.",
  },
  {
    id: "agent_i",
    name: "Agent I · Serialization-boundary reviewer",
    focus: "Review parsers, deserializers, schemas, and object assumptions.",
  },
  {
    id: "agent_j",
    name: "Agent J · Browser-rendering reviewer",
    focus: "Trace data into DOM APIs and check text/markup separation.",
  },
  {
    id: "agent_k",
    name: "Agent K · URL parser reviewer",
    focus: "Trace URL parsing, scheme checks, and destination validation.",
  },
  {
    id: "agent_l",
    name: "Agent L · Host/DNS policy reviewer",
    focus: "Inspect destination allowlists and source-level DNS handling.",
  },
  {
    id: "agent_m",
    name: "Agent M · Redirect-policy reviewer",
    focus: "Check redirect constraints and revalidation across paths.",
  },
  {
    id: "agent_n",
    name: "Agent N · HTTP credential-flow reviewer",
    focus: "Trace credential, cookie, and authorization-header forwarding.",
  },
  {
    id: "agent_o",
    name: "Agent O · HTTP resource-limit reviewer",
    focus: "Review timeouts, response-size bounds, and cancellation.",
  },
  {
    id: "agent_p",
    name: "Agent P · CORS-origin reviewer",
    focus: "Compare configured origins with exact-match policy and clients.",
  },
  {
    id: "agent_q",
    name: "Agent Q · CORS-credentials reviewer",
    focus: "Inspect credentialed cross-origin settings and authorization.",
  },
  {
    id: "agent_r",
    name: "Agent R · Preflight-path reviewer",
    focus: "Review preflight, error, and route behavior for consistent policy.",
  },
  {
    id: "agent_s",
    name: "Agent S · Session-cookie reviewer",
    focus: "Inspect cookie creation, attributes, scope, and invalidation.",
  },
  {
    id: "agent_t",
    name: "Agent T · Authentication-lifecycle reviewer",
    focus: "Trace login, logout, renewal, and expiry state transitions.",
  },
  {
    id: "agent_u",
    name: "Agent U · Route-authorization reviewer",
    focus: "Check authorization guard placement around sensitive operations.",
  },
  {
    id: "agent_v",
    name: "Agent V · Tenant-isolation reviewer",
    focus: "Trace tenant/owner IDs through reads, writes, and isolation guards.",
  },
  {
    id: "agent_w",
    name: "Agent W · Role-policy reviewer",
    focus: "Compare role permissions with route and operation checks.",
  },
  {
    id: "agent_x",
    name: "Agent X · CSRF-control reviewer",
    focus: "Inspect state-changing browser routes and anti-CSRF controls.",
  },
  {
    id: "agent_y",
    name: "Agent Y · Recovery-token reviewer",
    focus: "Trace recovery token creation, storage, expiry, and use.",
  },
  {
    id: "agent_z",
    name: "Agent Z · Secret-storage reviewer",
    focus: "Map secret entry, storage, reads, and sends; never expose values.",
  },
  {
    id: "agent_aa",
    name: "Agent AA · Secret-redaction reviewer",
    focus: "Inspect log, error, and response paths for secret redaction.",
  },
  {
    id: "agent_ab",
    name: "Agent AB · Rotation/expiry reviewer",
    focus: "Review key/token expiry and rotation behavior plus tests.",
  },
  {
    id: "agent_ac",
    name: "Agent AC · Cryptography-config reviewer",
    focus: "Review crypto library use and configured parameters.",
  },
  {
    id: "agent_ad",
    name: "Agent AD · Dependency-inventory reviewer",
    focus: "Read manifests and lockfiles; flag support-status follow-up.",
  },
  {
    id: "agent_ae",
    name: "Agent AE · Dependency-reachability reviewer",
    focus: "Trace whether affected dependency features are used in source.",
  },
  {
    id: "agent_af",
    name: "Agent AF · Transitive-dependency reviewer",
    focus: "Trace package relationships from supplied lockfiles.",
  },
  {
    id: "agent_ag",
    name: "Agent AG · Deployment-config reviewer",
    focus: "Compare deployment declarations with app expectations.",
  },
  {
    id: "agent_ah",
    name: "Agent AH · IAM-scope reviewer",
    focus: "Review principal, action, and resource scope in supplied policies.",
  },
  {
    id: "agent_ai",
    name: "Agent AI · Storage-policy reviewer",
    focus: "Inspect storage exposure, access rules, and encryption declarations.",
  },
  {
    id: "agent_aj",
    name: "Agent AJ · Network-config reviewer",
    focus: "Review declared ingress/egress boundaries and service exposure.",
  },
  {
    id: "agent_ak",
    name: "Agent AK · IaC-secret-reference reviewer",
    focus: "Check secret references in infrastructure source; redact values.",
  },
  {
    id: "agent_al",
    name: "Agent AL · Audit-coverage reviewer",
    focus: "Map sensitive actions to event producers, including denials.",
  },
  {
    id: "agent_am",
    name: "Agent AM · Audit-field reviewer",
    focus: "Check actor, action, target, outcome, time, and correlation fields.",
  },
  {
    id: "agent_an",
    name: "Agent AN · Log-redaction reviewer",
    focus: "Inspect credential and personal-data exclusion from logs.",
  },
  {
    id: "agent_ao",
    name: "Agent AO · Log-retention reviewer",
    focus: "Review declared retention, access control, and failure behavior.",
  },
  {
    id: "agent_ap",
    name: "Agent AP · Error-disclosure reviewer",
    focus: "Trace errors for unnecessary internal or sensitive details.",
  },
  {
    id: "agent_aq",
    name: "Agent AQ · Transaction/race reviewer",
    focus: "Inspect transaction boundaries, locking, and concurrency paths.",
  },
  {
    id: "agent_ar",
    name: "Agent AR · Upload-policy reviewer",
    focus: "Review upload validation, storage mapping, and display paths.",
  },
  {
    id: "agent_as",
    name: "Agent AS · API-contract reviewer",
    focus: "Compare API schemas, handler validation, and authorization.",
  },
  {
    id: "agent_at",
    name: "Agent AT · Pagination/bulk-boundary reviewer",
    focus: "Trace pagination, batch limits, and bulk data bounds.",
  },
  {
    id: "agent_au",
    name: "Agent AU · File-path reviewer",
    focus: "Inspect path normalization and storage joins in supplied source.",
  },
  {
    id: "agent_av",
    name: "Agent AV · Webhook-verification reviewer",
    focus: "Trace webhook signature verification and event authorization.",
  },
  {
    id: "agent_aw",
    name: "Agent AW · Background-job reviewer",
    focus: "Review ownership and authorization for sensitive background jobs.",
  },
  {
    id: "agent_ax",
    name: "Agent AX · Regression-coverage reviewer",
    focus: "Map existing tests to source guards and suggest focused synthetic tests.",
  },
];

const microsoftSpecialistCatalog: { id: string; name: string; focus: string }[] = [
  {
    id: "agent_ay",
    name: "Agent AY · Azure tenant inventory reviewer",
    focus: "Map supplied tenant, subscription, and resource exports.",
  },
  {
    id: "agent_az",
    name: "Agent AZ · Entra identity-policy reviewer",
    focus: "Review supplied identity settings and policy documentation.",
  },
  {
    id: "agent_ba",
    name: "Agent BA · Entra app-registration reviewer",
    focus: "Inspect redirect URI, audience, and credential configuration.",
  },
  {
    id: "agent_bb",
    name: "Agent BB · OAuth consent reviewer",
    focus: "Review OAuth scopes, consent grants, and least privilege.",
  },
  {
    id: "agent_bc",
    name: "Agent BC · Conditional Access reviewer",
    focus: "Compare supplied policies with access requirements and exclusions.",
  },
  {
    id: "agent_bd",
    name: "Agent BD · MFA/legacy-auth reviewer",
    focus: "Review MFA and legacy-auth policy coverage and exceptions.",
  },
  {
    id: "agent_be",
    name: "Agent BE · Privileged-role reviewer",
    focus: "Inspect role assignments, eligibility, and just-in-time policy.",
  },
  {
    id: "agent_bf",
    name: "Agent BF · Guest-sharing reviewer",
    focus: "Review guest access and external collaboration settings.",
  },
  {
    id: "agent_bg",
    name: "Agent BG · Service-principal reviewer",
    focus: "Trace service-principal and managed-identity assignments.",
  },
  {
    id: "agent_bh",
    name: "Agent BH · Credential-rotation reviewer",
    focus: "Review credential expiry and certificate rotation, without secret values.",
  },
  {
    id: "agent_bi",
    name: "Agent BI · Key Vault access reviewer",
    focus: "Inspect Key Vault access-control and network-policy declarations.",
  },
  {
    id: "agent_bj",
    name: "Agent BJ · Key Vault secret-reference reviewer",
    focus: "Check secret references and redact secret material.",
  },
  {
    id: "agent_bk",
    name: "Agent BK · Azure RBAC scope reviewer",
    focus: "Compare role assignments with their resource scope requirements.",
  },
  {
    id: "agent_bl",
    name: "Agent BL · Azure Policy reviewer",
    focus: "Review policy definitions, assignments, exemptions, and snapshots.",
  },
  {
    id: "agent_bm",
    name: "Agent BM · Network Security Group reviewer",
    focus: "Inspect supplied NSG rules for broad traffic and port exposure.",
  },
  {
    id: "agent_bn",
    name: "Agent BN · Azure Firewall/routes reviewer",
    focus: "Review firewall and route exports for declared network paths.",
  },
  {
    id: "agent_bo",
    name: "Agent BO · Public-endpoint reviewer",
    focus: "Find public endpoint declarations in config; never probe endpoints.",
  },
  {
    id: "agent_bp",
    name: "Agent BP · Private-link/DNS reviewer",
    focus: "Review private endpoint and DNS declarations from supplied config.",
  },
  {
    id: "agent_bq",
    name: "Agent BQ · App Service reviewer",
    focus: "Inspect App Service auth, TLS, network, and deployment config.",
  },
  {
    id: "agent_br",
    name: "Agent BR · Azure Functions reviewer",
    focus: "Review trigger authorization, identity, network, and secret references.",
  },
  {
    id: "agent_bs",
    name: "Agent BS · AKS cluster-config reviewer",
    focus: "Review AKS identity, API exposure, and security-policy declarations.",
  },
  {
    id: "agent_bt",
    name: "Agent BT · AKS workload-policy reviewer",
    focus: "Inspect Kubernetes RBAC, network policy, and workload manifests.",
  },
  {
    id: "agent_bu",
    name: "Agent BU · Container Registry reviewer",
    focus: "Review registry access, image provenance, retention, and scanning config.",
  },
  {
    id: "agent_bv",
    name: "Agent BV · Azure SQL reviewer",
    focus: "Inspect SQL identity, firewall, audit, and encryption declarations.",
  },
  {
    id: "agent_bw",
    name: "Agent BW · Cosmos DB reviewer",
    focus: "Review Cosmos network, identity, access, and diagnostic settings.",
  },
  {
    id: "agent_bx",
    name: "Agent BX · Storage-account reviewer",
    focus: "Inspect storage public access, network, encryption, and anonymity.",
  },
  {
    id: "agent_by",
    name: "Agent BY · Shared-access policy reviewer",
    focus: "Review SAS scope, lifetime, and rotation expectations.",
  },
  {
    id: "agent_bz",
    name: "Agent BZ · Backup/recovery reviewer",
    focus: "Review backup protection, retention, restore permissions, and recovery.",
  },
  {
    id: "agent_ca",
    name: "Agent CA · Defender for Cloud reviewer",
    focus: "Triage supplied recommendations and map them to supplied resources.",
  },
  {
    id: "agent_cb",
    name: "Agent CB · Sentinel analytics reviewer",
    focus: "Review Sentinel rules and incident workflow coverage and ownership.",
  },
  {
    id: "agent_cc",
    name: "Agent CC · Azure diagnostics reviewer",
    focus: "Map diagnostic settings to destinations using supplied exports.",
  },
  {
    id: "agent_cd",
    name: "Agent CD · Audit-retention reviewer",
    focus: "Review audit retention, access, and tamper-resistance declarations.",
  },
  {
    id: "agent_ce",
    name: "Agent CE · Exchange Online policy reviewer",
    focus: "Inspect mailbox, authentication, and access policy configuration.",
  },
  {
    id: "agent_cf",
    name: "Agent CF · Mail-flow protection reviewer",
    focus: "Review mail-flow, anti-spam, anti-malware, and domain-auth settings.",
  },
  {
    id: "agent_cg",
    name: "Agent CG · SharePoint/OneDrive reviewer",
    focus: "Inspect sharing, link expiry, sync, and external-access policies.",
  },
  {
    id: "agent_ch",
    name: "Agent CH · Teams collaboration reviewer",
    focus: "Review Teams guest, federation, app, and meeting-sharing settings.",
  },
  {
    id: "agent_ci",
    name: "Agent CI · Microsoft Graph permission reviewer",
    focus: "Compare Graph app permissions and consent with documented app needs.",
  },
  {
    id: "agent_cj",
    name: "Agent CJ · Microsoft 365 admin-role reviewer",
    focus: "Review admin role assignments and separation-of-duties evidence.",
  },
  {
    id: "agent_ck",
    name: "Agent CK · Intune policy reviewer",
    focus: "Inspect Intune compliance, configuration, and device-protection policies.",
  },
  {
    id: "agent_cl",
    name: "Agent CL · Windows Server baseline reviewer",
    focus: "Review supplied Windows Server hardening declarations.",
  },
  {
    id: "agent_cm",
    name: "Agent CM · Windows Firewall reviewer",
    focus: "Inspect declared inbound and outbound Windows Firewall policy.",
  },
  {
    id: "agent_cn",
    name: "Agent CN · Remote-management policy reviewer",
    focus: "Review RDP/WinRM policy and firewall config; do not connect to hosts.",
  },
  {
    id: "agent_co",
    name: "Agent CO · Patch/CVE inventory reviewer",
    focus: "Triage supplied patch/CVE inventories and vendor advisories; no service tests.",
  },
  {
    id: "agent_cp",
    name: "Agent CP · TLS/certificate policy reviewer",
    focus: "Review TLS policy, certificate expiry inventories, and renewal config.",
  },
  {
    id: "agent_cq",
    name: "Agent CQ · IIS configuration reviewer",
    focus: "Inspect IIS auth, TLS, request limits, and declared exposure.",
  },
  {
    id: "agent_cr",
    name: "Agent CR · Entra audit-log reviewer",
    focus: "Review sign-in and audit-log schemas, coverage, and redaction.",
  },
  {
    id: "agent_cs",
    name: "Agent CS · Azure DevOps permissions reviewer",
    focus: "Inspect project, pipeline, service-connection, and role permissions.",
  },
  {
    id: "agent_ct",
    name: "Agent CT · CI/CD secret-flow reviewer",
    focus: "Trace pipeline secret references without revealing secret values.",
  },
  {
    id: "agent_cu",
    name: "Agent CU · Bicep/ARM reviewer",
    focus: "Review templates for identity, network, and secure-parameter config.",
  },
  {
    id: "agent_cv",
    name: "Agent CV · Terraform Azure reviewer",
    focus: "Review Terraform for least privilege and declared network exposure.",
  },
];

const awsSpecialistCatalog: { id: string; name: string; focus: string }[] = [
  {
    id: "agent_cw",
    name: "Agent CW · AWS account inventory reviewer",
    focus: "Map supplied AWS account, organization, region, and resource exports.",
  },
  {
    id: "agent_cx",
    name: "Agent CX · AWS Organizations/SCP reviewer",
    focus: "Review organization structure, SCPs, and documented exceptions.",
  },
  {
    id: "agent_cy",
    name: "Agent CY · IAM trust-policy reviewer",
    focus: "Inspect role trust policies for unintended principals and conditions.",
  },
  {
    id: "agent_cz",
    name: "Agent CZ · IAM permission-policy reviewer",
    focus: "Review IAM policies for broad actions, resources, and privilege scope.",
  },
  {
    id: "agent_da",
    name: "Agent DA · Cross-account access reviewer",
    focus: "Trace supplied cross-account role trust and resource policies.",
  },
  {
    id: "agent_db",
    name: "Agent DB · IAM Access Analyzer reviewer",
    focus: "Triage supplied Access Analyzer findings against supplied policies.",
  },
  {
    id: "agent_dc",
    name: "Agent DC · Root/break-glass policy reviewer",
    focus: "Review root, MFA, emergency access, and break-glass safeguards.",
  },
  {
    id: "agent_dd",
    name: "Agent DD · IAM Identity Center reviewer",
    focus: "Inspect permission sets, assignments, and federation config.",
  },
  {
    id: "agent_de",
    name: "Agent DE · STS/session-policy reviewer",
    focus: "Review role-session duration, session policy, and federation settings.",
  },
  {
    id: "agent_df",
    name: "Agent DF · Access-key lifecycle reviewer",
    focus: "Review key inventory, age, rotation, and deactivation without using keys.",
  },
  {
    id: "agent_dg",
    name: "Agent DG · KMS key-policy reviewer",
    focus: "Inspect KMS key policies, grants, rotation, and admin separation.",
  },
  {
    id: "agent_dh",
    name: "Agent DH · Secrets Manager reviewer",
    focus: "Review secret policies, rotation, and references without exposing values.",
  },
  {
    id: "agent_di",
    name: "Agent DI · S3 access-policy reviewer",
    focus: "Inspect bucket policies, public-access blocks, and access points.",
  },
  {
    id: "agent_dj",
    name: "Agent DJ · S3 data-protection reviewer",
    focus: "Review encryption, versioning, lifecycle, and access-log config.",
  },
  {
    id: "agent_dk",
    name: "Agent DK · EBS/snapshot reviewer",
    focus: "Inspect EBS encryption, snapshot sharing, and lifecycle declarations.",
  },
  {
    id: "agent_dl",
    name: "Agent DL · RDS/Aurora reviewer",
    focus: "Review database network, auth, encryption, backup, and audit config.",
  },
  {
    id: "agent_dm",
    name: "Agent DM · DynamoDB reviewer",
    focus: "Inspect table policies, encryption, backups, and stream access.",
  },
  {
    id: "agent_dn",
    name: "Agent DN · VPC route/subnet reviewer",
    focus: "Map supplied VPC, subnet, route-table, and gateway declarations.",
  },
  {
    id: "agent_do",
    name: "Agent DO · Security Group reviewer",
    focus: "Review supplied ingress/egress rules and declared port exposure.",
  },
  {
    id: "agent_dp",
    name: "Agent DP · Network ACL reviewer",
    focus: "Inspect network ACL rules and subnet boundaries in supplied config.",
  },
  {
    id: "agent_dq",
    name: "Agent DQ · Public-resource exposure reviewer",
    focus: "Find public-resource declarations; never probe endpoints.",
  },
  {
    id: "agent_dr",
    name: "Agent DR · PrivateLink/DNS reviewer",
    focus: "Review VPC endpoints, PrivateLink, and private DNS declarations.",
  },
  {
    id: "agent_ds",
    name: "Agent DS · Load-balancer listener reviewer",
    focus: "Inspect ALB/NLB listener, TLS, target, and access-log config.",
  },
  {
    id: "agent_dt",
    name: "Agent DT · CloudFront/WAF reviewer",
    focus: "Review origin access, TLS, WAF association, and logging config.",
  },
  {
    id: "agent_du",
    name: "Agent DU · API Gateway reviewer",
    focus: "Inspect API auth, resource policy, throttling, and access logs.",
  },
  {
    id: "agent_dv",
    name: "Agent DV · Lambda policy reviewer",
    focus: "Review function policies, event permissions, and execution-role scope.",
  },
  {
    id: "agent_dw",
    name: "Agent DW · ECS task-role reviewer",
    focus: "Inspect ECS task roles, secret refs, network mode, and task definitions.",
  },
  {
    id: "agent_dx",
    name: "Agent DX · EKS identity/RBAC reviewer",
    focus: "Review EKS access, IAM mapping, Kubernetes RBAC, and audit config.",
  },
  {
    id: "agent_dy",
    name: "Agent DY · ECR image-policy reviewer",
    focus: "Inspect ECR access, scanning, immutability, and lifecycle policy.",
  },
  {
    id: "agent_dz",
    name: "Agent DZ · EC2 metadata/role reviewer",
    focus: "Review EC2 metadata settings and instance-profile permissions.",
  },
  {
    id: "agent_ea",
    name: "Agent EA · Systems Manager access reviewer",
    focus: "Inspect SSM session, document, and instance access policies.",
  },
  {
    id: "agent_eb",
    name: "Agent EB · CloudTrail coverage reviewer",
    focus: "Review trail coverage, data events, destinations, and integrity settings.",
  },
  {
    id: "agent_ec",
    name: "Agent EC · CloudWatch log-protection reviewer",
    focus: "Inspect log access, retention, encryption, and redaction paths.",
  },
  {
    id: "agent_ed",
    name: "Agent ED · AWS Config/drift reviewer",
    focus: "Review Config rules, recorder coverage, snapshots, and drift evidence.",
  },
  {
    id: "agent_ee",
    name: "Agent EE · GuardDuty/Security Hub reviewer",
    focus: "Triage supplied findings without contacting AWS services.",
  },
  {
    id: "agent_ef",
    name: "Agent EF · Backup/restore reviewer",
    focus: "Review backup plans, vault policies, retention, and restore permissions.",
  },
  {
    id: "agent_eg",
    name: "Agent EG · AWS cryptography-config reviewer",
    focus: "Inspect KMS use, encryption declarations, and crypto references.",
  },
  {
    id: "agent_eh",
    name: "Agent EH · ACM certificate reviewer",
    focus: "Review certificate inventory, renewal config, and listener associations.",
  },
  {
    id: "agent_ei",
    name: "Agent EI · Route 53 DNS-policy reviewer",
    focus: "Inspect hosted-zone, DNSSEC, resolver, and record-policy exports.",
  },
  {
    id: "agent_ej",
    name: "Agent EJ · Cognito user-pool reviewer",
    focus: "Review user-pool auth, MFA, token, client, and federation settings.",
  },
  {
    id: "agent_ek",
    name: "Agent EK · AppSync authorization reviewer",
    focus: "Inspect auth modes, data-source roles, and logging configuration.",
  },
  {
    id: "agent_el",
    name: "Agent EL · SQS/SNS policy reviewer",
    focus: "Review queue/topic policies, encryption, subscriptions, and DLQ config.",
  },
  {
    id: "agent_em",
    name: "Agent EM · EventBridge permission reviewer",
    focus: "Inspect bus policies, rules, target roles, and cross-account config.",
  },
  {
    id: "agent_en",
    name: "Agent EN · Step Functions role/logging reviewer",
    focus: "Review state-machine roles, integrations, and logging settings.",
  },
  {
    id: "agent_eo",
    name: "Agent EO · CodePipeline permission reviewer",
    focus: "Inspect pipeline roles, connections, approvals, and artifact stores.",
  },
  {
    id: "agent_ep",
    name: "Agent EP · CodeBuild/CodeDeploy reviewer",
    focus: "Review build/deploy roles, env secrets, artifacts, and logs.",
  },
  {
    id: "agent_eq",
    name: "Agent EQ · CloudFormation reviewer",
    focus: "Review templates and stack policies for privilege or exposure.",
  },
  {
    id: "agent_er",
    name: "Agent ER · Terraform AWS reviewer",
    focus: "Inspect Terraform resources, IAM scope, and declared network exposure.",
  },
  {
    id: "agent_es",
    name: "Agent ES · AWS patch/CVE inventory reviewer",
    focus: "Triage supplied patch/CVE inventories; do not test services.",
  },
  {
    id: "agent_et",
    name: "Agent ET · AWS resilience/evidence reviewer",
    focus: "Cross-check supplied security evidence and recovery assumptions.",
  },
];

const allSpecialists = [...specialistCatalog, ...microsoftSpecialistCatalog, ...awsSpecialistCatalog];

const toolStages = [
  {
    title: "Plan",
    tools: "graph_overview · list_assets · list_findings · list_facts",
    purpose: "Read scope and existing evidence before choosing a new direction.",
  },
  {
    title: "Choose a guide",
    tools: "get_assessment_playbook",
    purpose: "Load one category, its prerequisites, sequence, evidence, and stop conditions.",
  },
  {
    title: "Assign separate work",
    tools: "add_intent",
    purpose: "Queue one intent per independent review track; keep dependent steps serial until evidence is ready.",
  },
  {
    title: "Check and record",
    tools: "available worker tools · Read · record_fact · report_finding",
    purpose: "Use the approved check or inspect supplied code; report findings only with reproducible proof.",
  },
  {
    title: "Review and continue",
    tools: "node_detail · get_worker_output · review_check",
    purpose: "Review linked evidence independently, then continue safely or prove the goal.",
  },
];

const sourcePath = ["Input", "Parse", "Validate", "Authorize", "Sensitive operation", "Observed result"];
const sourceCalculations = [
  "Which entry points and branches are reachable from the supplied call path?",
  "Do validation and authorization guards cover every relevant route to the operation?",
  "What limits or affected-record bounds are explicit in code or tests?",
  "Which conclusion is static inference, and which is observed in a test?",
];

const playbooks: Playbook[] = [
  {
    id: "specialist-swarm",
    title: "Parallel source and configuration review specialists",
    when: "Broad review of supplied source, tests, manifests, or configuration exports.",
    prerequisites: [
      "Files are operator-supplied or inside the authorized local workspace.",
      "The task is source/configuration review only; no live target interaction is needed.",
      "Worker slots are configured from 1 to 50 and the selected model can support the parallel calls.",
    ],
    steps: specialistSwarm,
    evidence: [
      "Selected tracks and why they apply",
      "Assigned file/component and intent for each worker",
      "Exact file/function/line evidence, assumptions, tests, and static-only status",
      "Coordinator's independent review and duplicate check",
    ],
    stop: [
      "A track requires live probing, exploit execution, credentials, or another person's data",
      "A required file is outside the supplied workspace",
      "No distinct safe review question remains",
    ],
  },
  {
    id: "aws-cloud-review",
    title: "AWS account configuration review",
    when: "Operator-supplied AWS configuration, IaC, findings, or inventory is in scope.",
    prerequisites: [
      "The operator supplied the configuration/export or it is in the authorized local workspace.",
      "Review uses static files and supplied records; no AWS API calls or live endpoint checks are needed.",
    ],
    steps: awsCloudReviewSteps,
    evidence: [
      "Exact source/export and revision or timestamp",
      "Policy statement, resource reference, and principal/action/resource scope",
      "Declared port/public access from config, not remotely observed behavior",
      "Secret values redacted, assumptions, confidence, and missing runtime proof",
      "Least-privilege remediation and safe local validation suggestion",
    ],
    stop: [
      "Live AWS API calls, port scans, endpoint checks, or exploit attempts are needed",
      "Account ownership or authorization is unclear",
      "Credentials, secret values, or another account's private data are required",
      "A production change or service availability risk is involved",
    ],
  },
  {
    id: "scope",
    title: "Scope and rules of engagement",
    when: "Before target interaction, and whenever a new host, port, or service appears.",
    prerequisites: ["Written authorization names the asset and allowed methods/window."],
    steps: [
      "Match the exact hostname, IP, app, and port to task scope.",
      "Read allow/deny constraints and any program rules.",
      "Treat redirects, linked hosts, and discovered assets as out of scope until separately authorized.",
      "If a boundary is unclear, record it and stop for operator guidance.",
    ],
    evidence: ["Scope entry and matching asset", "Applicable constraints", "Ambiguous or excluded destination"],
    stop: [
      "No explicit authorization",
      "Out-of-scope redirect or dependency",
      "Conflicting rules or unclear ownership",
    ],
  },
  {
    id: "surface",
    title: "Surface inventory",
    when: "At task start, or when evidence points to a new in-scope component.",
    prerequisites: ["The specific target is listed in task scope."],
    steps: [
      "Review supplied inventory, docs, and already captured traffic first.",
      "Map only the named app and documented entry points; prefer passive sources.",
      "For an approved live check, use a minimal normal page request and stop at the named host.",
      "Record components as observations, not permission to test them.",
    ],
    evidence: ["Source of each endpoint or component", "Observed route or technology", "Existing data vs live request"],
    stop: [
      "A result points to an unlisted host or service",
      "Broad enumeration would be needed",
      "Sensitive data appears",
    ],
  },
  {
    id: "web-config",
    title: "Web and transport configuration",
    when: "An in-scope web service is part of the goal.",
    prerequisites: ["Exact origin is in scope; ordinary read requests are allowed."],
    steps: [
      "Inspect existing recorded responses before sending a new request.",
      "Review TLS certificate validity, redirects, cookie flags, and security headers from a normal page response.",
      "Compare settings with documented requirements; a missing header alone is not proof of exploitability.",
      "Capture only the relevant response metadata.",
    ],
    evidence: [
      "Origin, time, status, relevant headers",
      "Certificate dates and hostname match",
      "Expected vs observed setting",
    ],
    stop: [
      "Redirect leaves scope",
      "Proxy/TLS issue prevents reliable verification",
      "Secrets or personal data appear",
    ],
  },
  {
    id: "auth-session",
    title: "Authentication and sessions",
    when: "Auth or session controls are named in the goal.",
    prerequisites: ["Operator-owned test account", "Permission for the required login/logout actions"],
    steps: [
      "Use only the supplied test account; never guess, enumerate, or reuse credentials.",
      "Observe normal login, logout, expiry, and renewal behavior.",
      "Check documented cookie/session protections without copying tokens into notes.",
      "Use a second account only when the operator controls it and the comparison is approved.",
    ],
    evidence: [
      "Anonymized test role",
      "Expected and observed session lifecycle",
      "Cookie attributes with values redacted",
    ],
    stop: [
      "No approved test account",
      "A real user's account would be involved",
      "A credential or token would be exposed",
    ],
  },
  {
    id: "access-control",
    title: "Access control",
    when: "Authorization checks on operator-controlled resources are explicitly in scope.",
    prerequisites: ["Two operator-controlled test accounts and resources", "Written permission for comparison"],
    steps: [
      "Select harmless resources owned by the two test accounts.",
      "Verify each account's normal access to its own resource.",
      "Check the documented denial path only with those test resources; do not enumerate identifiers.",
      "Stop after the first unexpected cross-account result and preserve minimal evidence.",
    ],
    evidence: ["Anonymized test roles", "Operator-created resource IDs", "Expected and observed authorization result"],
    stop: [
      "No second operator-controlled account",
      "Real user data could be touched",
      "Unexpected cross-account access appears",
    ],
  },
  {
    id: "input-handling",
    title: "Input validation and errors",
    when: "A named form or parameter is in scope and validation is part of the goal.",
    prerequisites: ["Designated test form/resource", "Permission to submit harmless values"],
    steps: [
      "Read the expected format from product docs or the UI.",
      "Submit ordinary boundary values such as empty, valid, and modestly overlong plain text.",
      "Compare client/server validation and response status.",
      "Do not use executable strings, injection syntax, external URLs, or values intended to trigger code execution.",
    ],
    evidence: ["Field and expected rule", "Harmless value category", "Response status and validation result"],
    stop: [
      "A submission could trigger a real transaction",
      "Unexpected state change or degradation",
      "Safe test value is unclear",
    ],
  },
  {
    id: "file-handling",
    title: "File handling",
    when: "An explicitly in-scope upload/download feature is part of the goal.",
    prerequisites: ["Test account and disposable test record", "Permission for upload and cleanup"],
    steps: [
      "Use a tiny harmless text file with a neutral filename and no active content.",
      "Check documented size/type validation and where the app displays it.",
      "Use only the test account's own record and remove the file if cleanup is supported.",
      "Do not try traversal, parser exploits, active documents, archive bombs, or public callbacks.",
    ],
    evidence: ["File size/type and test record ID", "Validation and display result", "Cleanup result"],
    stop: [
      "The file may be public",
      "Upload could overwrite/delete existing data",
      "Isolation to the test account is unclear",
    ],
  },
  {
    id: "api-data",
    title: "API and data exposure",
    when: "A documented in-scope API or data flow is named in the goal.",
    prerequisites: ["Exact API origin and route are in scope", "Operator-owned test record if auth is needed"],
    steps: [
      "Review schema and existing traffic before sending a request.",
      "Use documented read-only operations against the operator's own test record.",
      "Compare returned fields with the documented role and purpose; redact sensitive values.",
      "Avoid identifier guessing, pagination sweeps, bulk export, and writes.",
    ],
    evidence: [
      "Route and method",
      "Test role and owned record",
      "Field names and authorization result, values redacted",
    ],
    stop: [
      "A request might return another person's record",
      "Route is undocumented or out of scope",
      "Secrets or personal data appear",
    ],
  },
  {
    id: "resilience",
    title: "Rate and resilience safeguards",
    when: "Rate limiting or graceful failure is explicitly in the goal.",
    prerequisites: ["Written approval for a small bounded check", "Known test window"],
    steps: [
      "Prefer source/config review and existing metrics.",
      "If approved, use a tiny request count and ordinary requests; no concurrency or load generation.",
      "Observe latency and errors after each request.",
      "Do not bypass a limit or continue after a throttle response.",
    ],
    evidence: ["Approved bound and window", "Small request count", "Observed throttle, latency, or error response"],
    stop: [
      "No explicit approval",
      "Any throttle response",
      "Latency or errors rise",
      "Shared production lacks monitoring",
    ],
  },
  {
    id: "source-review",
    title: "Source-assisted security review",
    when: "Operator-supplied or explicitly authorized source code is available.",
    prerequisites: [
      "The repository/files are provided by the operator or inside the authorized workspace.",
      "The review goal names the component or security property to examine.",
    ],
    steps: [
      "Read relevant implementation, call sites, tests, and config; trace input through parsing, validation, authorization, and sensitive operations.",
      "Check whether guards cover each reachable path, including alternate handlers and error paths; cite exact file/function/line evidence.",
      "Calculate only what the code makes explicit: bounds, branch conditions, role requirements, and affected operation counts. State assumptions.",
      "Review relevant tests and propose a focused regression test with synthetic, operator-owned data; do not execute target code or create exploit payloads.",
      "Label unexecuted issues as potential/static-only, with safe remediation and missing proof listed.",
    ],
    evidence: [
      "Repository revision and file/function/line",
      "Input-to-operation path and observed guards",
      "Explicit constants/conditions used for calculations",
      "Tests reviewed and what they establish",
      "Assumptions and proof status",
    ],
    stop: [
      "Source is outside the supplied/authorized workspace",
      "Secrets or personal data appear",
      "Verification requires exploit execution, a live target, or real user data",
    ],
  },
  {
    id: "dependency-review",
    title: "Dependency and configuration review",
    when: "Operator-supplied source, manifests, or deployment config are available.",
    prerequisites: ["Files are user-provided or in the authorized local workspace."],
    steps: [
      "Read lockfiles, manifests, and config without fetching or executing untrusted packages.",
      "Identify unsupported components and whether the affected feature is enabled.",
      "Treat version matches as review leads, not confirmed vulnerabilities.",
      "Write a fix-oriented observation; do not install exploit code.",
    ],
    evidence: ["File and line/package entry", "Version and support source", "Whether relevant feature is enabled"],
    stop: [
      "File is outside supplied workspace",
      "Install or arbitrary execution is required",
      "Only a version match supports the claim",
    ],
  },
  {
    id: "injection-review",
    title: "Injection sink source review",
    when: "Supplied source builds database, template, command, or expression inputs from user-controlled values.",
    prerequisites: [
      "Authorized source and a named component are available.",
      "The review can use code and tests without executable input.",
    ],
    steps: [
      "Trace each value from its entry point through normalization and validation to the database, template, process, or expression API.",
      "Check whether the API separates data from instructions, uses parameterized interfaces, and applies a narrow allowlist where identifiers must be selected.",
      "Follow alternate handlers, jobs, and error paths; note conversions or concatenation with exact source locations.",
      "Review existing tests and propose synthetic regression cases; do not run injection strings or payloads.",
    ],
    evidence: [
      "Input-to-sink file/function/line",
      "Parameterization or validation boundary",
      "Tests, assumptions, remediation, and proof status",
    ],
    stop: [
      "Proof requires an executable payload",
      "Review reaches a live database or process",
      "Sensitive input values are present",
    ],
  },
  {
    id: "ssrf-review",
    title: "Server-side request path review",
    when: "Supplied code accepts or fetches URLs on behalf of a user or integration.",
    prerequisites: [
      "Authorized source/configuration is available.",
      "Review is limited to code, docs, and local synthetic tests.",
    ],
    steps: [
      "Trace the URL through parsing, scheme/host checks, DNS handling, redirect policy, and the final HTTP client call.",
      "Check explicit destination allowlists and whether each redirect is revalidated.",
      "Inspect timeouts, response-size limits, and credential forwarding without making network requests.",
      "Use existing tests or recommend a stubbed client test; do not contact external or internal hosts.",
    ],
    evidence: [
      "URL-to-client path",
      "Allowlist and redirect rules",
      "Timeout/response bounds",
      "Stubbed test coverage and static-only gaps",
    ],
    stop: [
      "Verification needs a callback or network request",
      "An internal/third-party host could be contacted",
      "Credentials or private response data could be exposed",
    ],
  },
  {
    id: "secrets-crypto",
    title: "Secrets and cryptography review",
    when: "Supplied source/configuration handles credentials, tokens, keys, or cryptographic settings.",
    prerequisites: [
      "Operator-provided source/configuration is available.",
      "Secret values can be omitted or redacted.",
    ],
    steps: [
      "Map where secrets enter, are stored, read, rotated, logged, and sent; record names and locations, never values.",
      "Check access boundaries, expiry/rotation, config handling, and whether secrets can reach client bundles or logs.",
      "Review library choices and parameters against project requirements; do not attempt cracking or key recovery.",
      "Recommend focused checks using dummy secrets and synthetic data.",
    ],
    evidence: [
      "Secret flow locations and access boundary",
      "Redacted config names and crypto parameters",
      "Rotation/tests, remediation, and limitations",
    ],
    stop: [
      "A real secret appears",
      "Verification would use a credential against a service",
      "Cracking, key recovery, or private data access is requested",
    ],
  },
  {
    id: "cors-review",
    title: "Cross-origin policy review",
    when: "Browser-facing API CORS configuration is part of the supplied code or authorized goal.",
    prerequisites: [
      "Named app origin and expected browser clients are documented.",
      "Review uses code/configuration or synthetic local tests.",
    ],
    steps: [
      "Locate middleware and compare allowed origins, methods, and headers with documented clients.",
      "Check credentialed requests and whether origins use explicit exact-match rules.",
      "Review preflight/error paths; server-side authorization must protect sensitive routes independently of CORS.",
      "Recommend local synthetic-origin tests; do not send requests with real credentials or data.",
    ],
    evidence: [
      "Policy source and route groups",
      "Documented vs configured origins/methods/headers",
      "Credential and authorization boundary",
      "Synthetic test coverage",
    ],
    stop: [
      "A check would use a real session or personal data",
      "Policy owner or intended origins are unclear",
      "A live third-party origin is needed",
    ],
  },
  {
    id: "cloud-config",
    title: "Cloud and deployment configuration review",
    when: "Operator-supplied infrastructure or deployment configuration is in scope.",
    prerequisites: ["Files are supplied or in the authorized workspace.", "No live account action is needed."],
    steps: [
      "Read role/resource policies for broad principals, actions, and resources; trace permissions to their components.",
      "Review storage exposure, encryption, network boundaries, secret references, and log retention against requirements.",
      "Separate declared configuration from deployed state; templates alone do not prove runtime exposure.",
      "Recommend a minimal least-privilege change and local validation; do not use credentials or apply changes.",
    ],
    evidence: [
      "File/resource and policy statement",
      "Principal/action/resource scope",
      "Declared vs runtime distinction",
      "Suggested change and validation",
    ],
    stop: [
      "Live cloud access or credentials are needed",
      "A production change/resource listing is needed",
      "Sensitive identifiers or secrets appear",
    ],
  },
  {
    id: "logging-review",
    title: "Audit and security logging review",
    when: "The goal names auditability, incident review, or security event coverage.",
    prerequisites: [
      "Event expectations or requirements are available.",
      "Review can use source, schemas, and synthetic fixtures.",
    ],
    steps: [
      "Map security-relevant actions to event producers/consumers, including success and denial paths.",
      "Check actor, action, target reference, outcome, timestamp, and correlation fields while excluding credentials and unnecessary personal data.",
      "Inspect redaction, retention, access controls, and failure behavior; separate source gaps from missing deployed telemetry.",
      "Propose synthetic event/redaction tests; do not create noisy production activity.",
    ],
    evidence: [
      "Requirement-to-event map",
      "Fields present/missing with values redacted",
      "Retention/access/redaction config",
      "Test proposal and runtime limitations",
    ],
    stop: [
      "Logs expose credentials or private data",
      "Verification creates production activity",
      "Accessing logs exposes another person's data",
    ],
  },
];

function BulletList({
  title,
  items,
  tone = "default",
}: {
  title: string;
  items: string[];
  tone?: "default" | "warning";
}) {
  return (
    <div>
      <h4 className={`mb-2 text-sm font-semibold ${tone === "warning" ? "text-amber-700 dark:text-amber-400" : ""}`}>
        {title}
      </h4>
      <ul className="list-disc space-y-1 pl-5 text-sm text-muted-foreground">
        {items.map((item) => (
          <li key={item}>{item}</li>
        ))}
      </ul>
    </div>
  );
}

export function PlaybooksTab() {
  return (
    <div className="space-y-5">
      <Card className="border-primary/20 bg-primary/[0.035]">
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-base">
            <BookOpenCheckIcon className="size-4" /> Evidence-led check loop
          </CardTitle>
          <CardDescription>
            The planner and workers can look up these same guides with <code>get_assessment_playbook</code>.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <ol className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
            {workflow.map((step, index) => (
              <li key={step} className="flex gap-3 rounded-xl border bg-background/70 p-3 text-sm">
                <span className="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary/10 text-xs font-semibold text-primary">
                  {index + 1}
                </span>
                <span className="text-muted-foreground">{step}</span>
              </li>
            ))}
          </ol>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">How the agent uses its tools</CardTitle>
          <CardDescription>
            Each stage uses the task graph and evidence already recorded, so the next check follows from the previous
            result.
          </CardDescription>
        </CardHeader>
        <CardContent className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
          {toolStages.map((stage, index) => (
            <div key={stage.title} className="rounded-xl border bg-muted/20 p-3">
              <div className="mb-2 flex items-center gap-2">
                <span className="flex size-6 items-center justify-center rounded-full bg-primary/10 text-xs font-semibold text-primary">
                  {index + 1}
                </span>
                <h3 className="text-sm font-semibold">{stage.title}</h3>
              </div>
              <p className="mb-2 font-mono text-[11px] text-primary">{stage.tools}</p>
              <p className="text-sm text-muted-foreground">{stage.purpose}</p>
            </div>
          ))}
        </CardContent>
      </Card>

      <Card className="border-violet-500/20 bg-violet-500/[0.025]">
        <CardHeader>
          <CardTitle className="text-base">Coordinator + specialist workers</CardTitle>
          <CardDescription>
            These are 150 named role templates, including 50 each for Microsoft and AWS configuration review. The
            planner selects only distinct applicable roles; each becomes its own worker intent. Worker concurrency stays
            capped at 50, and the configured Worker model is shared across roles.
          </CardDescription>
        </CardHeader>
        <CardContent className="grid gap-2 sm:grid-cols-2">
          {specialistSwarm.map((step, index) => (
            <div key={step} className="flex gap-3 rounded-xl border bg-background/70 p-3 text-sm">
              <span className="flex size-6 shrink-0 items-center justify-center rounded-full bg-violet-500/10 text-xs font-semibold text-violet-700 dark:text-violet-300">
                {index + 1}
              </span>
              <span className="text-muted-foreground">{step}</span>
            </div>
          ))}
          <p className="text-xs text-muted-foreground sm:col-span-2">
            To use it, ask the planner to review only the supplied local code/configuration and use the specialist-swarm
            guide. Microsoft roles review supplied configuration and inventory only; they do not scan remote ports or
            services. For smaller open models, configure an Ollama LLM profile and bind it to the Worker agent in Agent
            settings. The app routes to configured profiles; it does not download or train models automatically.
          </p>
          <details className="group rounded-xl border bg-background/70 sm:col-span-2">
            <summary className="cursor-pointer px-4 py-3 text-sm font-medium">
              Show all 150 named specialists
              <span className="ml-2 text-xs font-normal text-muted-foreground">
                (role templates, not 150 always-running models)
              </span>
            </summary>
            <div className="max-h-[32rem] overflow-auto border-t">
              <div className="grid gap-px bg-border md:grid-cols-2">
                {allSpecialists.map((specialist) => (
                  <div key={specialist.id} className="bg-background p-3">
                    <div className="mb-1 flex flex-wrap items-center gap-2">
                      <Badge variant="outline" className="font-mono text-[10px]">
                        {specialist.id}
                      </Badge>
                      <span className="text-xs font-semibold">{specialist.name}</span>
                    </div>
                    <p className="text-xs text-muted-foreground">{specialist.focus}</p>
                  </div>
                ))}
              </div>
            </div>
          </details>
        </CardContent>
      </Card>

      <Card className="border-sky-500/20 bg-sky-500/[0.025]">
        <CardHeader>
          <CardTitle className="text-base">Source review worksheet</CardTitle>
          <CardDescription>
            For supplied code, trace each path and cite the exact source. A version match alone is only a lead.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <ol className="grid gap-2 sm:grid-cols-3 xl:grid-cols-6">
            {sourcePath.map((step, index) => (
              <li key={step} className="rounded-lg border bg-background/70 p-3 text-center text-xs font-medium">
                <span className="mb-2 mx-auto flex size-6 items-center justify-center rounded-full bg-sky-500/10 text-sky-700 dark:text-sky-300">
                  {index + 1}
                </span>
                {step}
              </li>
            ))}
          </ol>
          <ul className="grid gap-2 sm:grid-cols-2">
            {sourceCalculations.map((question) => (
              <li key={question} className="rounded-lg border bg-background/70 px-3 py-2 text-sm text-muted-foreground">
                {question}
              </li>
            ))}
          </ul>
          <p className="text-xs text-muted-foreground">
            Do not execute target code or turn a static hypothesis into a confirmed finding. If runtime proof is needed,
            recommend a focused regression test using synthetic data in an operator-controlled local test setup.
          </p>
        </CardContent>
      </Card>

      <Card className="border-amber-500/25 bg-amber-500/[0.035]">
        <CardContent className="flex gap-3 p-4 text-sm">
          <CircleAlertIcon className="mt-0.5 size-4 shrink-0 text-amber-600" />
          <p className="text-muted-foreground">
            <span className="font-semibold text-foreground">Scope is the boundary.</span> A discovered host, redirect,
            account, or file never adds permission. Stop when a prerequisite is missing, a deny rule applies, or a check
            could affect real users or service availability.
          </p>
        </CardContent>
      </Card>

      <div className="grid gap-4 xl:grid-cols-2">
        {playbooks.map((playbook) => (
          <Card key={playbook.id} className="h-full">
            <CardHeader>
              <CardTitle className="flex items-center gap-2 text-base">
                <ShieldCheckIcon className="size-4 text-emerald-600" /> {playbook.title}
              </CardTitle>
              <CardDescription>{playbook.when}</CardDescription>
              <Badge variant="outline" className="mt-1 w-fit font-mono text-[10px]">
                {playbook.id}
              </Badge>
            </CardHeader>
            <CardContent className="space-y-5">
              <BulletList title="Before starting" items={playbook.prerequisites} />
              <BulletList title="Suggested sequence" items={playbook.steps} />
              <BulletList title="Record" items={playbook.evidence} />
              <BulletList title="Stop when" items={playbook.stop} tone="warning" />
            </CardContent>
          </Card>
        ))}
      </div>

      <p className="px-1 text-xs text-muted-foreground">
        These playbooks guide low-impact, authorized review. They do not execute checks or provide exploit payloads. Use
        the task's existing scope, constraints, evidence, and review workflow.
      </p>
    </div>
  );
}
