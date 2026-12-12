package protocol

// SelectionContext carries the model-selection inputs CM resolves at trigger
// time and ships to the agent backend: the rows, the model list and the
// blacklist, plus the selector fields until they retire in v0.50.0. Every
// field is optional: it is absent for any caller that does not populate it.
// The agent does no model-list fetching of its own.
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
	// Candidates is the auto-selectable model set: the trusted-creator,
	// floor-clearing models with live prices, context windows, and per-role
	// quality priors. Retired in v0.50.0; Rows and Models replace it.
	Candidates []CandidateModel `json:"candidates,omitempty"`
	// Favorites are operator preferences considered before cost-optimal
	// auto-selection (still subject to tier bar, blacklist, and window fit).
	// Retired in v0.50.0; Rows and Models replace it.
	Favorites []FavoriteRule `json:"favorites,omitempty"`
	// Blacklist is the instance blacklist of model slugs (reported
	// harness-incompatible, or added by hand), sent on the endpoint channel
	// only. The agent skips a blacklisted row entry or default model; a card
	// pin beats it.
	Blacklist []string `json:"blacklist,omitempty"`
	// TierBars is the operator's quality ladder per role: role name ("coder",
	// "reviewer") to tier name ("simple", "moderate", "complex", "critical")
	// to normalised-prior bar. A missing role or an empty map means the
	// built-in ladder; a partial tier map merges over the built-in bars. The
	// agent validates each role's ladder with selection.TierBarsFromStrings and
	// falls back to the built-in bars for that role, logging on the card,
	// when it does not validate. Absent for CMs older than this field, which
	// is the same as sending nothing. Retired in v0.50.0; Rows and Models
	// replace it.
	TierBars map[string]map[string]float64 `json:"tier_bars,omitempty"`
	// PriceHeadroom is the operator's best-value band multiplier: a
	// candidate is in band when its blended price is at most the cheapest
	// eligible candidate's times this. 0 or absent means the built-in
	// selection.DefaultPriceHeadroom (1.5). The agent applies it through
	// selection.Input.PriceHeadroom, which reads any value below 1 as the
	// built-in one. Absent for CMs older than this field, which is the same
	// as sending nothing. Retired in v0.50.0; Rows and Models replace it.
	PriceHeadroom float64 `json:"price_headroom,omitempty"`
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

// CandidateModel is one auto-selectable model with everything the agent's
// selector needs. Prices are per-token (USD); priors are normalized
// Artificial Analysis indices in [0,1] (coder = coding index / max,
// reviewer = intelligence index / max). Retired in v0.50.0; Rows and Models
// replace it.
type CandidateModel struct {
	// Slug is the model slug, or a Claude Code model ID (claude-opus-5-5, ...)
	// when the trigger's LLMEndpoint.Type is "claude_code".
	Slug                  string  `json:"slug"`
	PromptPricePerTok     float64 `json:"prompt_price_per_tok"`
	CompletionPricePerTok float64 `json:"completion_price_per_tok"`
	ContextWindow         int     `json:"context_window"`
	CoderPrior            float64 `json:"coder_prior"`
	ReviewerPrior         float64 `json:"reviewer_prior"`
	// Creator is the model creator's vendor namespace prefix (openai,
	// anthropic, z-ai, qwen, ...). Empty when unknown (operator prior
	// override, pre-v0.15 CM). CM sends it empty for Claude Code candidates.
	// An empty Creator exempts the model from vendor-diversity treatment in
	// the agent's selector.
	Creator string `json:"creator,omitempty"`
}

// FavoriteRule is an operator-configured preference: for the given complexity
// Tier (and optionally a specific Role), prefer these models in order over
// cost-optimal auto-selection. An empty Role applies the rule to all roles.
// Tier is one of: simple, moderate, complex, critical. Retired in v0.50.0;
// Rows and Models replace it.
type FavoriteRule struct {
	Tier string `json:"tier"`
	Role string `json:"role,omitempty"`
	// Models are model slugs, or Claude Code model IDs when the trigger's
	// LLMEndpoint.Type is "claude_code".
	Models []string `json:"models"`
}
