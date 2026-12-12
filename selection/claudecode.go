package selection

import (
	"regexp"
	"slices"
	"strings"
)

// claudeCodeIDPattern is the form CM's picker checks; keep the two patterns
// identical so the server rejects what the picker rejects.
var claudeCodeIDPattern = regexp.MustCompile(`^claude-[a-z0-9]+(-[a-z0-9]+)*$`)

// claudeCodeAliases is mirrored by CM's picker; keep the two lists identical.
var claudeCodeAliases = [...]string{"opus", "sonnet", "haiku", "fable"}

// ClaudeCodeModelID maps a model slug to the name Claude Code runs: an alias
// (opus, sonnet, haiku, fable) maps to itself, and "claude-<rest>" or
// "anthropic/claude-<rest>" maps to "claude-<rest>" with any ":variant"
// dropped and dots turned into hyphens ("anthropic/claude-opus-5.5:thinking"
// -> "claude-opus-5-5"), which must then match
// ^claude-[a-z0-9]+(-[a-z0-9]+)*$. Anything else returns ok=false. No
// trimming or case folding: an alias counts only bare and lower-case. CM's
// validation, the agent and the architect call it and CM's picker mirrors
// it, so the server rejects exactly what the picker rejects. It does not
// check the ID against any catalog; a caller that needs membership checks its
// own list.
func ClaudeCodeModelID(slug string) (id string, ok bool) {
	if slices.Contains(claudeCodeAliases[:], slug) {
		return slug, true
	}

	rest, found := strings.CutPrefix(strings.TrimPrefix(slug, "anthropic/"), "claude-")
	if !found {
		return "", false
	}

	rest, _, _ = strings.Cut(rest, ":")

	id = "claude-" + strings.ReplaceAll(rest, ".", "-")
	if !claudeCodeIDPattern.MatchString(id) {
		return "", false
	}

	return id, true
}

// ClaudeCodeAliases returns the Claude Code model aliases ClaudeCodeModelID
// accepts (opus, sonnet, haiku, fable), in a fresh slice on each call.
func ClaudeCodeAliases() []string {
	return slices.Clone(claudeCodeAliases[:])
}
