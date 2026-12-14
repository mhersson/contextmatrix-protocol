package protocol

// SelectionContext carries the model-selection inputs CM resolves at trigger
// time and ships to the agent backend: the rows, the model list and the
// blacklist. Every field is optional: it is absent for any caller that does
// not populate it. The agent does no model-list fetching of its own.
type SelectionContext struct {
	// Rows are the per-role model rows for the run's channel only. Per role CM
	// sends the project's row on that channel when the project has one, else
	// the global row, else omits the role; the agent never sees the scope.
	// Rows are sent as stored, not filtered for blacklisted or no-longer-served
	// entries: the agent skips those at run time, so a saved position in a row
	// keeps indexing the stored row. CM always sends Rows, as {} when no row is
	// set; nil and {} both mean no rows, and a role without a row runs the
	// card's pin for it when one applies, else the channel default (the
	// payload's Model).
	Rows *ModelRows `json:"rows,omitempty"`
	// Models holds the context window and prices of every model the run can
	// pick that the channel serves: the sent rows' entries, the channel default
	// (Model), and on a card trigger the card's model pins. A subset, never the
	// gateway's whole list (the agent carries the selection block in one
	// container environment string), and tool-capable models only: a served
	// model without tool support is left out, the same as one not served.
	// Endpoint channel: from the gateway's list; a row entry or pin absent from
	// a non-empty list is not served, and a served but blacklisted model is
	// listed (the blacklist does the skipping). An empty list means the
	// gateway's list could not be loaded: nothing is skipped as not served.
	// Claude Code channel: each alias or typed model ID in that set, keyed by
	// selection.ClaudeCodeModelID's output, with no prices. Two fields are
	// named models: this one holds objects, a row's holds ordered strings.
	Models []ModelInfo `json:"models,omitempty"`
	// Blacklist is the instance blacklist of model slugs (reported
	// harness-incompatible, or added by hand), sent on the endpoint channel
	// only. The agent skips a blacklisted row entry or default model; a card
	// pin beats it.
	Blacklist []string `json:"blacklist,omitempty"`
}

// ModelRows holds the orchestrator, coder and reviewer rows.
type ModelRows struct {
	Orchestrator ModelRow `json:"orchestrator,omitzero"`
	Coder        ModelRow `json:"coder,omitzero"`
	Reviewer     ModelRow `json:"reviewer,omitzero"`
}

// ModelRow is one role's row on one channel.
type ModelRow struct {
	// Models are the row's entries in the operator's order: gateway slugs on
	// the endpoint channel, Claude Code aliases or model IDs on claude_code.
	// Never empty when CM sends the row; a nil or empty list ("models": null
	// or [] on the wire) means no row for that role.
	Models []string `json:"models"`
	// Effort is the Claude Code channel's `--effort` level for every pick of
	// the role, a card pin for the role included: low, medium, high, xhigh or
	// max; empty means LLMEndpoint.Effort. Never set on the endpoint channel.
	Effort string `json:"effort,omitempty"`
}

// ModelInfo is one model's slug (a gateway slug, or a Claude Code alias or
// model ID), its context window in tokens (0 = unknown, which the agent
// counts as fitting) and its per-token USD prices. An absent price is
// charged as 0: the model is free or publishes no price, and only CM tells
// the two apart. Zero windows and prices are absent from the wire.
type ModelInfo struct {
	Slug                  string  `json:"slug"`
	ContextWindow         int     `json:"context_window,omitempty"`
	PromptPricePerTok     float64 `json:"prompt_price_per_tok,omitempty"`
	CompletionPricePerTok float64 `json:"completion_price_per_tok,omitempty"`
}
