package agent

import (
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
}

var attackClasses = []AttackClass{
	{ID: "sqli", Name: "SQL injection", Surface: "input", Playbook: "web-injection", Hint: "query construction, error/boolean/time oracle, UNION and stacked variants; confirm with a real data-return or an observable time delta."},
	{ID: "nosqli", Name: "NoSQL injection", Surface: "input", Playbook: "web-injection", Hint: "operator injection into JSON filters ($ne/$gt/$where), auth bypass on lookup, blind boolean oracle."},
	{ID: "ssti", Name: "Server-side template injection", Surface: "input", Playbook: "web-injection", Hint: "template expression evaluation per engine (Jinja/Twig/Freemarker/Velocity/OGNL); prove with an evaluated expression, not a reflected echo."},
	{ID: "cmdi", Name: "OS command injection", Surface: "input", Playbook: "web-injection", Hint: "separator and argument-injection paths, blind variants via time or out-of-band callback; prove with executed output."},
	{ID: "xxe", Name: "XML external entity", Surface: "input", Playbook: "web-injection", Hint: "in-band entity expansion, blind OOB, and XInclude/parameter-entity variants; prove with file-read or callback."},
	{ID: "ldapi", Name: "LDAP/XPath injection", Surface: "input", Playbook: "web-injection", Hint: "filter injection in auth and search paths; prove with a filter that returns a different result set."},
	{ID: "xss", Name: "Cross-site scripting", Surface: "output", Playbook: "web-injection", Hint: "reflected, stored, DOM; prove with an executed context (script/handler in a real page load), not a reflected string."},
	{ID: "lfi", Name: "Path traversal / file inclusion", Surface: "file", Playbook: "web-injection", Hint: "traversal encodings, null/suffix tricks, log poisoning to RCE; prove with a read of a file you should not reach."},
	{ID: "upload", Name: "Unrestricted file upload", Surface: "file", Playbook: "web-injection", Hint: "extension/Content-Type bypass, path control, reachable execution; prove the uploaded file is served and executed."},
	{ID: "deser", Name: "Insecure deserialization", Surface: "input", Playbook: "web-injection", Hint: "native/JSON/pickle/phar/session-cookie gadgets; prove with a triggered gadget, not a version match."},
	{ID: "ssrf", Name: "Server-side request forgery", Surface: "input", Playbook: "web-ssrf", Hint: "URL parser, redirect, DNS-rebind and credential-forwarding paths; prove with a response from a host the server should not reach."},
	{ID: "authz", Name: "Broken access control / IDOR", Surface: "auth", Playbook: "web-authz", Hint: "horizontal and vertical object access, missing function-level checks; prove with another context's data or a prevented-in-UI action."},
	{ID: "authbypass", Name: "Authentication bypass", Surface: "auth", Playbook: "web-authz", Hint: "logic, token and flow flaws (reset/OTP/callback/JWT); prove by reaching an authenticated state you should not have."},
	{ID: "jwt", Name: "JWT/session token flaws", Surface: "auth", Playbook: "web-authz", Hint: "alg confusion, key confusion, none, weak secret, claim tampering; prove with a token the server accepts."},
	{ID: "csrf", Name: "CSRF", Surface: "browser", Playbook: "web-authz", Hint: "state-changing request accepted without the expected anti-CSRF control; prove the change occurred from a foreign origin."},
	{ID: "cors", Name: "CORS misconfiguration", Surface: "browser", Playbook: "web-config", Hint: "origin reflection, null-origin and trust of a wildcard suffix; only a finding when chained to credential/data reach."},
	{ID: "headers", Name: "Security header / transport config", Surface: "web-config", Playbook: "web-config", Hint: "TLS, redirects, cookie flags, header gaps; report as hardening unless chained to a real impact."},
	{ID: "cache", Name: "Web cache poisoning / deception", Surface: "web-config", Playbook: "web-config", Hint: "unkeyed inputs (headers, method, cookie), poisoning and replayed responses; prove a poisoned response served to a second request."},
	{ID: "desync", Name: "HTTP request smuggling / desync", Surface: "web-config", Playbook: "web-config", Hint: "CL.TE, TE.CL, TE.TE, H2 downgrade; prove with a smuggled second request effect, not a timing guess."},
	{ID: "race", Name: "Race condition", Surface: "logic", Playbook: "web-logic", Hint: "limits enforced after the check, coupon/balance/quota races; prove a state that should not be reachable, never by load generation."},
	{ID: "logic", Name: "Business logic flaw", Surface: "logic", Playbook: "web-logic", Hint: "step skipping, negative/replayed values, price and quantity tampering; prove a financial/state outcome."},
	{ID: "massassign", Name: "Mass assignment / type confusion", Surface: "logic", Playbook: "web-logic", Hint: "unexpected properties accepted, scalar-vs-array conversion; prove a property or role you should not be able to set."},
	{ID: "graphql", Name: "GraphQL flaws", Surface: "api", Playbook: "web-api", Hint: "introspection, introspection-off bypass, aliasing, batching, authorization per field/mutation."},
	{ID: "api", Name: "API contract / data exposure", Surface: "api", Playbook: "web-api", Hint: "undocumented routes, over-returning fields, verb and parameter smuggling, pagination and bulk bounds."},
	{ID: "openredirect", Name: "Open redirect", Surface: "input", Playbook: "web-authz", Hint: "allowlist gaps, parser confusion; only a finding when it chains into token/credential theft."},
	{ID: "oidc", Name: "OAuth/OIDC flaws", Surface: "auth", Playbook: "web-authz", Hint: "redirect_uri, state, PKCE, audience and token substitution; prove account access through the flawed flow."},
	{ID: "proto", Name: "Prototype pollution", Surface: "input", Playbook: "web-injection", Hint: "merge/assign in query, body and config parsers; prove a polluted property reaches a security decision."},
	{ID: "promptinj", Name: "Prompt injection (AI surface)", Surface: "ai", Playbook: "web-injection", Hint: "target-controlled text steering an agent or LLM feature; prove it changes an action or leaks data, not just a reply."},
	{ID: "crypto", Name: "Crypto / padding oracle / length extension", Surface: "crypto", Playbook: "web-config", Hint: "padding oracle, weak MAC, predictable PRNG, key reuse; prove with a decrypted or forged value."},
	{ID: "requestforgery", Name: "Header/Host trust (host header, IP trust)", Surface: "web-config", Playbook: "web-config", Hint: "Host header poisoning, X-Forwarded-* trust; prove a password-reset or routing effect."},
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

// attackClassSummary renders the catalog for the planner prompt.
func attackClassSummary() string {
	var b strings.Builder
	for _, c := range attackClasses {
		b.WriteString("\n- ")
		b.WriteString(c.ID)
		b.WriteString(" (")
		b.WriteString(c.Name)
		b.WriteString(", surface ")
		b.WriteString(c.Surface)
		b.WriteString("): ")
		b.WriteString(c.Hint)
	}
	return b.String()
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
`
