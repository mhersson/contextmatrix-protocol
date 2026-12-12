package selection

import (
	"slices"
	"testing"
)

func TestClaudeCodeModelID(t *testing.T) {
	cases := []struct {
		slug, want string
		ok         bool
	}{
		{"anthropic/claude-opus-5.5", "claude-opus-5-5", true},
		{"anthropic/claude-sonnet-5-5", "claude-sonnet-5-5", true},
		{"anthropic/claude-haiku-5.5:thinking", "claude-haiku-5-5", true},
		{"claude-sonnet-5-5", "claude-sonnet-5-5", true}, // a stored Claude Code ID maps to itself
		{"claude-opus-5.5", "claude-opus-5-5", true},
		{"claude-opus-5-5:thinking", "claude-opus-5-5", true},
		{"claude-opus-5-5:a:b", "claude-opus-5-5", true}, // cut at the first colon
		{"anthropic/claude-", "", false},
		{"anthropic/claude-:thinking", "", false},
		{"claude-", "", false},
		{"anthropic/gpt-oss", "", false},
		{"openai/gpt-6", "", false},
		{"z-ai/claude-lookalike", "", false},
		{"Anthropic/Claude-Opus-5.5", "", false}, // slugs are lower-case; no case folding
		{"", "", false},

		{"opus", "opus", true},
		{"sonnet", "sonnet", true},
		{"haiku", "haiku", true},
		{"fable", "fable", true},
		{"anthropic/opus", "", false},                      // only the bare alias
		{"anthropic/anthropic/claude-opus-5-5", "", false}, // one prefix is dropped, not every
		{"Opus", "", false},
		{"opus:thinking", "", false},
		{"default", "", false},
		{"claude-x_y", "", false},
		{"claude--x", "", false},
		{"claude-x-", "", false},
		{"claude-Opus-5", "", false},
		{"claude-opus-5..5", "", false},
		{" claude-opus-5-5", "", false}, // no trimming
	}
	for _, tc := range cases {
		id, ok := ClaudeCodeModelID(tc.slug)
		if id != tc.want || ok != tc.ok {
			t.Errorf("ClaudeCodeModelID(%q) = (%q, %v), want (%q, %v)", tc.slug, id, ok, tc.want, tc.ok)
		}
	}
}

func TestClaudeCodeAliases(t *testing.T) {
	want := []string{"opus", "sonnet", "haiku", "fable"}

	got := ClaudeCodeAliases()
	if !slices.Equal(got, want) {
		t.Fatalf("ClaudeCodeAliases() = %q, want %q", got, want)
	}

	got[0] = "mutated"

	if again := ClaudeCodeAliases(); !slices.Equal(again, want) {
		t.Errorf("ClaudeCodeAliases() after mutating an earlier result = %q, want %q", again, want)
	}

	for _, alias := range ClaudeCodeAliases() {
		id, ok := ClaudeCodeModelID(alias)
		if id != alias || !ok {
			t.Errorf("ClaudeCodeModelID(%q) = (%q, %v), want (%q, true)", alias, id, ok, alias)
		}
	}
}
