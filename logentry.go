package protocol

import "time"

// LogEntry is one frame on a backend's /logs SSE stream (the `data:` JSON
// value). Field ORDER matters only for the pin test; field TAGS are the
// wire contract. CM consumes these frames in two places: the chat manager's
// log bridge and the task session-log manager.
type LogEntry struct {
	Timestamp time.Time `json:"ts"`
	CardID    string    `json:"card_id,omitempty"`
	Project   string    `json:"project,omitempty"`
	SessionID string    `json:"session_id,omitempty"`
	// Type is one of: text, thinking, tool_call, user_question, stderr,
	// system, user, usage, status. "user" is a HITL chat-input message
	// published directly by the backend's /message handler (bypasses the
	// backend's output redaction). "usage" frames carry Usage and Model with
	// empty Content - content-less metadata frames. "user_question" is not
	// emitted; its tag and ToolUseID exist for wire compatibility with
	// persisted entries that still carry it. "status" is an ephemeral
	// run-state frame (Content "working" or "idle") emitted by chat-mode
	// logbridges; consumers translate it to presence state and never
	// persist it as a transcript row. A "system" frame may carry UsageLimit.
	Type      string         `json:"type"`
	Content   string         `json:"content,omitempty"`
	ToolUseID string         `json:"tool_use_id,omitempty"`
	Usage     *LogTokenUsage `json:"usage,omitempty"`
	// Model is the slug that produced the frame, or the Claude Code model ID
	// when the run's LLMEndpoint.Type is "claude_code". Set on usage frames
	// and on text frames (assistant responses and mob discussion utterances);
	// empty elsewhere.
	Model string `json:"model,omitempty"`
	// Agent labels the speaker on mob session discussion frames ("seat-1",
	// "guest-<name>", "moderator", "human"). Empty on every other frame -
	// absent from the wire, so consumers that predate mob sessions see
	// identical bytes.
	Agent string `json:"agent,omitempty"`
	// Prompt marks a text frame as a question or gate the panel renders with
	// reply buttons. Content stays the full readable message, so a consumer
	// without prompt support shows an ordinary message. Only the architect
	// sets it; absent on every other frame.
	Prompt *LogPrompt `json:"prompt,omitempty"`
	// Marker turns the frame into a blueprint transcript marker. Content stays
	// a plain fallback line, so a consumer without marker support shows an
	// ordinary row. Only the architect sets it; absent on every other frame.
	Marker *LogMarker `json:"marker,omitempty"`
	// UsageLimit is set on a "system" frame when a subscription usage limit
	// stopped the run or turn. Content stays a plain fallback line, so a
	// consumer without usage-limit support shows an ordinary system row.
	UsageLimit *UsageLimit `json:"usage_limit,omitempty"`
}

// LogPrompt is the reply-button half of a prompt frame. Consumers never
// interpret a reply: a chosen action goes back as an ordinary user message,
// so the producer's own reply parsing is unchanged.
type LogPrompt struct {
	// ID is opaque to consumers, for example a question number or a gate's
	// stage and version. The blueprint gate bar finds the open prompt's
	// actions by matching OpenPrompt.PromptID against it; nothing else
	// matches on it. A per-slice gate's ID carries the slice (the architect's
	// form is gate:<stage>:<slice>:v<n>); consumers match by equality only.
	// The mockup offer's ID is mockup:offer, a "gate"; a mockup waiting for the
	// operator (mockup:<n>) has no LogPrompt.
	ID string `json:"id,omitempty"`
	// Kind is a display hint, "question", "gate" or "round". Consumers style by
	// it, treat any other value as neutral, and never match on it.
	Kind string `json:"kind,omitempty"`
	// Text is the prompt without its option list or reply instructions, for a
	// consumer that renders the actions as the answers. Empty means render the
	// frame's Content, which stays the full fallback message.
	Text string `json:"text,omitempty"`
	// Detail is the technical text on a plain-language prompt, where Text and
	// the action labels are plain words; consumers fold it under Text. Omitted
	// when empty.
	Detail string `json:"detail,omitempty"`
	// FreeText means any typed reply answers the prompt, not only an action's.
	FreeText bool        `json:"free_text,omitempty"`
	Actions  []LogAction `json:"actions,omitempty"`
	// Round is set on a Kind "round" prompt: a tabbed question round. Actions
	// and FreeText are unused on it. The architect republishes the same ID
	// whenever the round changes (answers sent, chat, revised options); a
	// consumer shows the newest frame for an ID and treats older ones as
	// history.
	Round *LogRound `json:"round,omitempty"`
}

// LogAction is one reply button.
type LogAction struct {
	Label string `json:"label"`
	// Reply is the exact message a click sends.
	Reply string `json:"reply"`
	// Feedback asks for text first and sends Reply, a space, then the text.
	Feedback bool `json:"feedback,omitempty"`
	// Ask labels the text box a Feedback action opens, for example "Why
	// approve over the critical findings?". Empty means the consumer's own
	// label.
	Ask string `json:"ask,omitempty"`
	// Recommended marks the producer's suggested answer. The label carries no
	// "(recommended)" suffix; consumers render the hint themselves.
	Recommended bool `json:"recommended,omitempty"`
}

// LogRound is a question round the architect asks: one tab per question,
// an optional assumptions tab, and what is stored so far.
type LogRound struct {
	// Persona asks the round, for the block's header ("system designer").
	Persona string `json:"persona"`
	// Stage is the pack stage id that asks.
	Stage string `json:"stage"`
	// Slice is the piece the stage runs for; "" for the whole blueprint.
	Slice     string          `json:"slice,omitempty"`
	Questions []RoundQuestion `json:"questions"`
	// Assumptions, when set, is the round's last tab: each one accepted or
	// turned into a question.
	Assumptions []RoundAssumption `json:"assumptions,omitempty"`
	// Answers already stored for this round (a partial send, or a reopen).
	Answers []RoundAnswer `json:"answers,omitempty"`
	// Decisions already stored on the assumptions tab.
	Decisions []AssumptionDecision `json:"decisions,omitempty"`
	// Chat is the "Chat about these questions" thread, oldest first.
	Chat []RoundChat `json:"chat,omitempty"`
	// ResearchOff means option sources come from the model's knowledge;
	// consumers say so instead of showing links.
	ResearchOff bool `json:"research_off,omitempty"`
	// Responder means the auto responder answered; consumers show the round
	// read-only.
	Responder bool `json:"responder,omitempty"`
	// Closed means the round takes no more answers: every question is
	// answered and the stage resumed, or the pipeline went past it;
	// consumers collapse the block into its summary.
	Closed bool `json:"closed,omitempty"`
}

// RoundQuestion is one tab of a round.
type RoundQuestion struct {
	// Number is the blueprint-wide question number, shown as Q<n>.
	Number  int           `json:"number"`
	Title   string        `json:"title"` // the tab label, a few words
	Text    string        `json:"text"`
	Why     string        `json:"why,omitempty"`
	Options []RoundOption `json:"options"`
	// Recommended is the 1-based position of the recommended option; 0 none.
	Recommended int `json:"recommended,omitempty"`
}

// RoundOption is one candidate answer with its trade-offs.
type RoundOption struct {
	Title   string        `json:"title"`
	Summary string        `json:"summary,omitempty"`
	Pros    []string      `json:"pros,omitempty"`
	Cons    []string      `json:"cons,omitempty"`
	Sources []RoundSource `json:"sources,omitempty"`
}

// RoundSource is a source an option rests on.
type RoundSource struct {
	// Tag is the architect's source tag (e.g. S3); URL is empty for a code
	// source. Title is the link text.
	Tag   string `json:"tag"`
	Title string `json:"title"`
	URL   string `json:"url,omitempty"`
}

// RoundAssumption is one entry of a round's assumptions tab.
type RoundAssumption struct {
	ID   string `json:"id"` // A<n>
	Text string `json:"text"`
	// Detail is the technical decision behind Text on a plain-language round,
	// where Text is the plain consequence; consumers fold it under Text.
	// Omitted when empty.
	Detail string `json:"detail,omitempty"`
}

// RoundAnswer is one question's stored answer.
type RoundAnswer struct {
	Number int `json:"number"` // the question's Number
	// Option is the chosen option's 1-based position; 0 means Text is the
	// person's own answer.
	Option int    `json:"option,omitempty"`
	Text   string `json:"text,omitempty"`
}

// AssumptionDecision is one decision on the assumptions tab.
type AssumptionDecision struct {
	ID     string `json:"id"`
	Accept bool   `json:"accept"` // false = turn it into a question
}

// RoundChat is one message of a round's chat thread.
type RoundChat struct {
	// From is "user" or the asking persona's id.
	From string `json:"from"`
	Text string `json:"text"`
}

// LogMarker turns a blueprint transcript row into a stage divider, a sheet
// reference, a review or a decision; the frame's Content keeps a plain
// fallback line. A sheet reference opens Stage at Version for Slice; a review
// renders the view's review of Stage at Version for Slice; a stage divider and
// a round header name the slice when the blueprint has two or more. Rows
// stored before v0.30.0 carry no review marker and stay text.
type LogMarker struct {
	// Kind is "stage" (a stage divider, on a "system" frame), "artifact" (a
	// sheet reference that opens Stage at Version, on a "text" frame),
	// "review" (a reviewer's verdict on Stage at Version for Slice, on a
	// "text" frame, rendered from the view's review for that version) or
	// "decision" (the architect decided the open prompt at Stage and Version
	// itself, without a reply, on a "system" frame; a consumer treats it as
	// the answer to the last unanswered prompt before it), so a consumer
	// without marker support shows the fallback as a fitting row. A consumer
	// shows Content for any other Kind, and for a review whose version the
	// view does not hold.
	Kind  string `json:"kind"`
	Stage string `json:"stage"`
	// Slice is the piece the stage runs for; "" for the whole blueprint.
	Slice string `json:"slice,omitempty"`
	// Persona is who runs the stage, on a stage divider; the reviewer, on a
	// review marker.
	Persona string `json:"persona,omitempty"`
	// Version is the artifact version a sheet reference opens.
	Version int `json:"version,omitempty"`
	// Note is a sheet reference's one-line summary, for example a review
	// outcome or who approved the version.
	Note string `json:"note,omitempty"`
}

// LogTokenUsage is the token accounting and cost on a "usage" frame, never a
// cumulative session total: a frame covers one model call, or, on a
// subscription closing frame (see CostUSD), one model's cost over a `claude`
// process or chat turn. On a per-call frame InputTokens + CacheReadTokens +
// CacheCreateTokens approximates the prompt size the model actually
// processed; consumers typically display that sum as "context used". A
// closing frame's counts are what no per-call frame carried, usually all
// zero. A frame whose four counts are all zero is not a context reading, and
// such a consumer skips it.
type LogTokenUsage struct {
	InputTokens       int64 `json:"input_tokens"`
	OutputTokens      int64 `json:"output_tokens"`
	CacheReadTokens   int64 `json:"cache_read_tokens"`
	CacheCreateTokens int64 `json:"cache_creation_tokens"`
	// CostUSD is never negative. On a metered frame it is the USD cost the
	// gateway reported for this call; 0, and absent from the wire, when the
	// gateway reported none. A subscription per-call frame never carries it.
	// At each result line of the vendor CLI (once per `claude` process for a
	// one-shot run, once per turn for a chat session) the producer emits at
	// most one closing frame per model, carrying that model's share of the
	// API-equivalent cost and its counts not streamed per call (usually all
	// zero). The CostUSD of a process's or turn's closing frames sums to the
	// vendor's total for it.
	CostUSD float64 `json:"cost_usd,omitempty"`
	// CostBasis is "subscription" (CostBasisSubscription) when a subscription
	// served the usage; absent for metered usage. A subscription CostUSD is
	// the vendor's API-equivalent figure, not money billed: a consumer that
	// books cost from frames books it as is and adds no price estimate to any
	// subscription frame, which would count it twice. A card run's cost reaches
	// CM on report_usage, so CM does not book it from the card's frames.
	CostBasis string `json:"cost_basis,omitempty"`
	// Subscription is the last-seen state of each subscription window as of
	// this frame, sorted by Window. Only on subscription frames; absent when
	// the CLI has reported none yet.
	Subscription []SubscriptionUsage `json:"subscription,omitempty"`
}
