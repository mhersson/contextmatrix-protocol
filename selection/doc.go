// Package selection holds the role and tier vocabulary and the Claude Code
// model check. Role names a model's seat on a card, with the coder and
// reviewer roles; Tier and Tiers name the closed set of complexity tiers.
// ClaudeCodeModelID and ClaudeCodeAliases are the Claude Code model check and
// alias list that CM's validation, the agent and the architect apply and CM's
// picker mirrors, so the server rejects what the picker rejects.
//
// Scope, deliberately narrow: that vocabulary, plus pure functions over model
// slugs. No logging, no I/O, no run-time state, no types from any other
// module. If a change here needs any of those, it does not belong here.
package selection
