// Package selection is the shared reading of the model selector's inputs and
// the shared Claude Code model check. The first is the selector over the
// SelectionContext inputs that retire in v0.50.0 (candidates, favorites, tier
// bars, price headroom) and the blacklist: which model a role and tier
// resolve to and why, panel seats and tier reachability.
// contextmatrix uses it to preview picks; contextmatrix-agent uses it to make
// them, so both see one rule. Nothing here reads Rows or Models: the agent
// walks rows itself. The second is ClaudeCodeModelID and ClaudeCodeAliases,
// the Claude Code model check and alias list that CM's validation, the agent
// and the architect apply and CM's picker mirrors, so the server rejects what
// the picker rejects.
//
// Scope, deliberately narrow: pure functions from wire types to picks, plus
// that model check and alias list. No logging, no I/O, no run-time state, no
// types from any other module. What a caller does with a pick - log it,
// retry, exclude a model that failed - stays with the caller. If a change
// here needs any of those, it does not belong here.
package selection
