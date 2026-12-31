package agent

import (
	"sort"
	"strconv"
	"strings"
)

// AttackClass is one named, attackable family the planner can dispatch as a
// live intent. It is the counterpart of ReviewSpecialist: that catalog is
// read-only (supplied source/config), this one is for in-scope live targets.
// Attack names are world-standard web/app/infra classes so the planner can
// tell "this surface has not been tested for X yet" instead of inventing
// free-text directions.
type AttackClass struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Surface  string `json:"surface"`
	Playbook string `json:"playbook"`
	Hint     string `json:"hint"`
	// Stage orders the live-attack loop: 1 = cheapest/high-signal checks the
	// planner dispatches right after fingerprinting; higher stages are the
	// heavier or blinder families. Within one stage, order is not significant.
	Stage int `json:"stage"`
	// Skills names workspace skills (skills/<name>/SKILL.md) whose tactics and
	// calibration briefs back this class; workers should load them for the
	// matching mechanism. Empty means the class hint alone is enough.
	Skills []string `json:"skills,omitempty"`
}

var drillSkills = []string{"attack-drills", "darkmoon"}
var apiSkills = []string{"api-recon", "api-security", "attack-drills"}
var browserSkills = []string{"browser-use", "attack-drills"}
var phpSkills = []string{"php2shell", "attack-drills"}
var codeSkills = []string{"codeaudit", "attack-drills"}
var chainSkills = []string{"attack-drills", "critical-chain-security"}

// Stage order is the roadmap: 1 auth/access checks (cheap, highest signal once
// accounts exist), 2 injection families on mapped inputs, 3 output/browser
// classes, 4 file/upload lanes, 5 server-side request lanes, 6 config/transport
// (needs a stable proxy view), 7 API surface, 8 stateful logic (last: needs a
// recorded baseline flow), 9 AI-specific surfaces.
var attackClasses = []AttackClass{
	{ID: "authz", Name: "Broken access control / IDOR", Surface: "auth", Playbook: "web-authz", Stage: 1, Skills: chainSkills, Hint: "horizontal and vertical object access, missing function-level checks; prove with another context's data or a prevented-in-UI action."},
	{ID: "authbypass", Name: "Authentication bypass", Surface: "auth", Playbook: "web-authz", Stage: 1, Skills: chainSkills, Hint: "logic, token and flow flaws (reset/OTP/callback/JWT); prove by reaching an authenticated state you should not have."},
	{ID: "jwt", Name: "JWT/session token flaws", Surface: "auth", Playbook: "web-authz", Stage: 1, Skills: chainSkills, Hint: "alg confusion, key confusion, none, weak secret, claim tampering; prove with a token the server accepts."},
	{ID: "oidc", Name: "OAuth/OIDC flaws", Surface: "auth", Playbook: "web-authz", Stage: 1, Skills: chainSkills, Hint: "redirect_uri, state, PKCE, audience and token substitution; prove account access through the flawed flow."},
	{ID: "csrf", Name: "CSRF", Surface: "browser", Playbook: "web-authz", Stage: 1, Skills: browserSkills, Hint: "state-changing request accepted without the expected anti-CSRF control; prove the change occurred from a foreign origin."},
	{ID: "cors", Name: "CORS misconfiguration", Surface: "browser", Playbook: "web-config", Stage: 1, Skills: browserSkills, Hint: "origin reflection, null-origin and trust of a wildcard suffix; only a finding when chained to credential/data reach."},
	{ID: "openredirect", Name: "Open redirect", Surface: "input", Playbook: "web-authz", Stage: 1, Skills: drillSkills, Hint: "allowlist gaps, parser confusion; only a finding when it chains into token/credential theft."},
	{ID: "sqli", Name: "SQL injection", Surface: "input", Playbook: "web-injection", Stage: 2, Skills: drillSkills, Hint: "query construction, error/boolean/time oracle, UNION and stacked variants; confirm with a real data-return or an observable time delta."},
	{ID: "nosqli", Name: "NoSQL injection", Surface: "input", Playbook: "web-injection", Stage: 2, Skills: drillSkills, Hint: "operator injection into JSON filters ($ne/$gt/$where), auth bypass on lookup, blind boolean oracle."},
	{ID: "ssti", Name: "Server-side template injection", Surface: "input", Playbook: "web-injection", Stage: 2, Skills: phpSkills, Hint: "template expression evaluation per engine (Jinja/Twig/Freemarker/Velocity/OGNL); prove with an evaluated expression, not a reflected echo."},
	{ID: "cmdi", Name: "OS command injection", Surface: "input", Playbook: "web-injection", Stage: 2, Skills: drillSkills, Hint: "separator and argument-injection paths, blind variants via time or out-of-band callback; prove with executed output."},
	{ID: "xxe", Name: "XML external entity", Surface: "input", Playbook: "web-injection", Stage: 2, Skills: drillSkills, Hint: "in-band entity expansion, blind OOB, and XInclude/parameter-entity variants; prove with file-read or callback."},
	{ID: "ldapi", Name: "LDAP/XPath injection", Surface: "input", Playbook: "web-injection", Stage: 2, Skills: drillSkills, Hint: "filter injection in auth and search paths; prove with a filter that returns a different result set."},
	{ID: "proto", Name: "Prototype pollution", Surface: "input", Playbook: "web-injection", Stage: 2, Skills: drillSkills, Hint: "merge/assign in query, body and config parsers; prove a polluted property reaches a security decision."},
	{ID: "deser", Name: "Insecure deserialization", Surface: "input", Playbook: "web-injection", Stage: 2, Skills: codeSkills, Hint: "native/JSON/pickle/phar/session-cookie gadgets; prove with a triggered gadget, not a version match."},
	{ID: "xss", Name: "Cross-site scripting", Surface: "output", Playbook: "web-injection", Stage: 3, Skills: browserSkills, Hint: "reflected, stored, DOM; prove with an executed context (script/handler in a real page load), not a reflected string."},
	{ID: "promptinj", Name: "Prompt injection (AI surface)", Surface: "ai", Playbook: "web-injection", Stage: 3, Skills: drillSkills, Hint: "target-controlled text steering an agent or LLM feature; prove it changes an action or leaks data, not just a reply."},
	{ID: "lfi", Name: "Path traversal / file inclusion", Surface: "file", Playbook: "web-injection", Stage: 4, Skills: phpSkills, Hint: "traversal encodings, null/suffix tricks, log poisoning to RCE; prove with a read of a file you should not reach."},
	{ID: "upload", Name: "Unrestricted file upload", Surface: "file", Playbook: "web-injection", Stage: 4, Skills: phpSkills, Hint: "extension/Content-Type bypass, path control, reachable execution; prove the uploaded file is served and executed."},
	{ID: "ssrf", Name: "Server-side request forgery", Surface: "input", Playbook: "web-ssrf", Stage: 5, Skills: drillSkills, Hint: "URL parser, redirect, DNS-rebind and credential-forwarding paths; prove with a response from a host the server should not reach."},
	{ID: "requestforgery", Name: "Header/Host trust (host header, IP trust)", Surface: "web-config", Playbook: "web-config", Stage: 5, Skills: drillSkills, Hint: "Host header poisoning, X-Forwarded-* trust; prove a password-reset or routing effect."},
	{ID: "headers", Name: "Security header / transport config", Surface: "web-config", Playbook: "web-config", Stage: 6, Skills: drillSkills, Hint: "TLS, redirects, cookie flags, header gaps; report as hardening unless chained to a real impact."},
	{ID: "cache", Name: "Web cache poisoning / deception", Surface: "web-config", Playbook: "web-config", Stage: 6, Skills: drillSkills, Hint: "unkeyed inputs (headers, method, cookie), poisoning and replayed responses; prove a poisoned response served to a second request."},
	{ID: "desync", Name: "HTTP request smuggling / desync", Surface: "web-config", Playbook: "web-config", Stage: 6, Skills: drillSkills, Hint: "CL.TE, TE.CL, TE.TE, H2 downgrade; prove with a smuggled second request effect, not a timing guess."},
	{ID: "crypto", Name: "Crypto / padding oracle / length extension", Surface: "crypto", Playbook: "web-config", Stage: 6, Skills: codeSkills, Hint: "padding oracle, weak MAC, predictable PRNG, key reuse; prove with a decrypted or forged value."},
	{ID: "graphql", Name: "GraphQL flaws", Surface: "api", Playbook: "web-api", Stage: 7, Skills: apiSkills, Hint: "introspection, introspection-off bypass, aliasing, batching, authorization per field/mutation."},
	{ID: "api", Name: "API contract / data exposure", Surface: "api", Playbook: "web-api", Stage: 7, Skills: apiSkills, Hint: "undocumented routes, over-returning fields, verb and parameter smuggling, pagination and bulk bounds."},
	{ID: "logic", Name: "Business logic flaw", Surface: "logic", Playbook: "web-logic", Stage: 8, Skills: drillSkills, Hint: "step skipping, negative/replayed values, price and quantity tampering; prove a financial/state outcome."},
	{ID: "massassign", Name: "Mass assignment / type confusion", Surface: "logic", Playbook: "web-logic", Stage: 8, Skills: drillSkills, Hint: "unexpected properties accepted, scalar-vs-array conversion; prove a property or role you should not be able to set."},
	{ID: "race", Name: "Race condition", Surface: "logic", Playbook: "web-logic", Stage: 8, Skills: drillSkills, Hint: "limits enforced after the check, coupon/balance/quota races; prove a state that should not be reachable, never by load generation."},
}

func attackClassByID(id string) (AttackClass, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, c := range attackClasses {
		if c.ID == id {
			return c, true
		}
	}
	return AttackClass{}, false
}

func allAttackClasses() []AttackClass {
	return append([]AttackClass(nil), attackClasses...)
}

// attackClassIDs is the comma-separated id list used in validation errors.
func attackClassIDs() string {
	ids := make([]string, 0, len(attackClasses))
	for _, c := range attackClasses {
		ids = append(ids, c.ID)
	}
	return strings.Join(ids, ", ")
}

// attackClassSummary renders the catalog for the planner prompt, grouped by
// roadmap stage so the dispatch order is visible at a glance.
func attackClassSummary() string {
	var b strings.Builder
	for _, c := range orderedAttackClasses() {
		b.WriteString("\n- S")
		b.WriteString(strconv.Itoa(c.Stage))
		b.WriteString(" ")
		b.WriteString(c.ID)
		b.WriteString(" (")
		b.WriteString(c.Name)
		b.WriteString(", surface ")
		b.WriteString(c.Surface)
		if len(c.Skills) > 0 {
			b.WriteString(", skills ")
			b.WriteString(strings.Join(c.Skills, "+"))
		}
		b.WriteString("): ")
		b.WriteString(c.Hint)
	}
	return b.String()
}

// stageMindset is the per-stage self-directed stance a worker gets with an
// assigned attack class: it tells the worker HOW to think and decide on its own
// (the Hint gives the mechanism; this gives the attacker mindset).
func stageMindset(stage int) string {
	switch stage {
	case 1:
		return "Form the hypothesis yourself from the hint, then run the minimal request set that proves or refutes it; a clean negative with evidence is a result, not a failure."
	case 2:
		return "Choose the injection point yourself (query, body, header, path), prove with a real oracle, and on the first confirmed trigger stop probing and escalate the finding."
	case 3:
		return "Prove execution in a real page/agent context yourself (browser or recorded load), not a reflected string; if nothing executes, record the escaping evidence and move on."
	case 4:
		return "Chain it yourself: reach the file, confirm it is served, and push toward execution — a readable file alone is a fact, execution is the finding."
	case 5:
		return "Pick your own callback/collaborator channel, prove the server reached it, and vary the parser path (redirect, DNS, scheme) before concluding."
	case 6:
		return "Config classes are judged by chainable impact: build the second-request/decryption proof yourself or downgrade the report to hardening."
	case 7:
		return "Map the API surface yourself first (introspection, docs, error leaks), then attack per field/mutation — batch and alias where the router allows."
	case 8:
		return "Record a clean baseline flow yourself, replay it with one variable changed at a time, and prove the state/financial outcome — never infer from the UI alone."
	}
	return ""
}

// orderedAttackClasses returns the catalog sorted by stage (stable within a
// stage), so the planner reads the roadmap top-down.
func orderedAttackClasses() []AttackClass {
	out := allAttackClasses()
	sort.SliceStable(out, func(i, j int) bool { return out[i].Stage < out[j].Stage })
	return out
}

// attackClassSpec is code-owned guidance appended to the planner system prompt,
// so the live-attack loop cannot be edited away by a custom planner prompt.
const attackClassSpec = `

## Attack-class catalog (live, in-scope targets only)
A direction may name one catalog class with attack_class=<id> so the worker gets the
class hint in its system prompt. Use it only for authorized in-scope assets — this is
the live lane, not the read-only specialist-swarm lane (review_only). Omit the field
for pure recon. One class per intent; do not stack classes into one intent.

Loop contract: while a goal is unmet and an in-scope surface has an untested applicable
class (see the catalog below), dispatch it. Re-dispatch only on material new mechanics,
never on a reworded duplicate. Stop when every applicable class is terminal-reviewed,
the goal is proven, or the task deadline hits.

Roadmap (dispatch in stage order; skip a stage only when its surface does not exist
on this target or the prerequisite evidence is missing):
1. Fingerprint first: identify the stack/framework/version from responses and any
   recorded traffic before picking classes — a version match narrows which stages
   can apply at all (do not assert a vulnerability from the version alone).
2. Read the frontend before attacking: map routes, JS bundles and API calls from
   the surface you already have (or dispatch one recon intent) so later class
   hints land on real parameters instead of guesses.
3. Dispatch the applicable classes of stage S before opening stage S+1; keep at
   most one class per intent. If stage S produces evidence (e.g. a version or a
   leak), prefer the stage/entry it unlocks over walking the ladder.
4. Point workers at the class's listed skills (skills/<name>/SKILL.md) for tactics
   and calibration briefs; the class hint gives the mechanism, the skills give the
   playbook detail and measured solve bands.
5. Do not run every class blindly: when evidence from earlier stages proves the
   goal, stop; when a class's prerequisite (e.g. two accounts for authz, a recorded
   baseline for logic) is missing, skip it and say so in the review reason.
`
