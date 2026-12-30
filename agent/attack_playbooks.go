package agent

// Live-lane playbooks for the attack-class catalog. They are the bounded sequence
// a worker follows once an intent names an attack_class; all of them assume the
// asset is already in the task's authorized scope. They extend (do not replace)
// the assessmentPlaybooks list, which stays the read-only/source-review set.
var attackPlaybooks = []AssessmentPlaybook{
	{
		ID: "web-injection", Title: "Web injection into a live in-scope input", When: "An in-scope request parameter, header, path, or body field is reached by attacker-controlled input.",
		Prerequisites: []string{"The exact origin/route is in the task scope and ordinary requests are allowed.", "A baseline response is captured so a change can be measured."},
		Steps: []string{"Capture a baseline response for the parameter; note status, length, timing, and echoed fields.", "Determine how the value is used (query, template, command, parser, deserializer) and pick the matching class hint.", "Send the smallest payload that distinguishes the class from a benign value; change one variable per request.", "Escalate only along the class mechanism (encoding, syntax, blind channel) while each response is recorded."},
		Evidence: []string{"Request and response pair with the exact value used", "Baseline versus payload difference (status, length, time, body)", "Class confirmed or refuted with the observed mechanism"},
		Stop: []string{"A response suggests the request may alter state outside the payload's own effect", "The target degrades or rate-limits", "The path needs a value outside the authorized scope"},
	},
	{
		ID: "web-ssrf", Title: "Server-side request path on a live target", When: "An in-scope feature fetches or constructs a URL from attacker input.",
		Prerequisites: []string{"The feature and its parameter are in scope; outbound callbacks must be authorized before use."},
		Steps: []string{"Trace which host the server resolves for a benign value and how the URL is built.", "Try a destination that is allowed by the same scheme but not intended (parser, redirect, or host confusion).", "Record whether the server response reflects the fetched body, headers, or timing.", "Do not target a third-party host: keep both ends inside the authorized scope."},
		Evidence: []string{"The URL value and the server's response or timing", "Which hop was reached and why it is out of the intended boundary", "Confirmation basis versus a benign fetch"},
		Stop: []string{"A callback would touch a host outside the authorized scope", "The response exposes credentials or private data", "The server blocks the destination (record and stop)"},
	},
	{
		ID: "web-authz", Title: "Authorization boundary on a live target", When: "The goal tests whether one role or object can reach what another owns.",
		Prerequisites: []string{"Operator-owned test accounts and objects are available.", "Written permission for the cross-context comparison."},
		Steps: []string{"Confirm the owner context can reach its own object through the normal UI/API flow.", "With the second context, repeat the same request and record the outcome.", "For missing function-level checks, repeat a privileged action as the lower role.", "Stop after the first unexpected success and preserve the minimal evidence."},
		Evidence: []string{"Both context labels (no credentials or tokens)", "Object or action identifier", "Expected versus observed outcome with the request that produced it"},
		Stop: []string{"No second operator-controlled context exists", "The check would touch a real user's data", "Unexpected access is confirmed (record and stop)"},
	},
	{
		ID: "web-api", Title: "API contract and data exposure on a live target", When: "A documented in-scope API root, route family, or schema is the goal.",
		Prerequisites: []string{"The API origin is in scope and an operator-owned test record exists if auth is needed."},
		Steps: []string{"Read the schema or existing traffic before sending a request.", "Exercise documented operations with the test record; record which fields the role is meant to see.", "Probe undocumented or verb-variant routes only within the same origin and scope.", "Compare returned fields with the documented role and purpose; redact values."},
		Evidence: []string{"Route, method, and role label", "Fields returned versus fields allowed", "Any undocumented route and its response status"},
		Stop: []string{"A request might return another person's record", "The route is outside the documented scope", "A response contains secrets or personal data"},
	},
	{
		ID: "web-logic", Title: "Business logic and state on a live target", When: "The goal covers an in-scope workflow whose state or value rules may be bypassed.",
		Prerequisites: []string{"The workflow is in scope and a disposable test record exists.", "A baseline run of the normal flow is recorded."},
		Steps: []string{"Run the normal flow and record the state, price, quota, or balance transitions.", "Try one step skip, replay, or out-of-order call and observe the final state.", "Try a value at the boundary (negative, zero, repeated) only where it is reversible.", "Record the resulting state difference; never use load generation to create a race."},
		Evidence: []string{"Baseline state versus altered state", "The exact step, order, or value that produced the difference", "Whether the state was restored"},
		Stop: []string{"The action is irreversible or affects a real account", "The value is not reversible", "A state change is confirmed (record and stop)"},
	},
}

// lookupAttackPlaybook finds a live-lane playbook by id.
func lookupAttackPlaybook(id string) (AssessmentPlaybook, bool) {
	for _, p := range attackPlaybooks {
		if p.ID == id {
			return p, true
		}
	}
	return AssessmentPlaybook{}, false
}

// livePlaybookByID returns a live-lane (attack-class) guide by id.
func livePlaybookByID(id string) (AssessmentPlaybook, bool) {
	return lookupAttackPlaybook(id)
}
