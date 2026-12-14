package protocol

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSelectionContextWireShape(t *testing.T) {
	sc := SelectionContext{
		Blacklist: []string{"bad/model"},
	}

	b, err := json.Marshal(sc)
	if err != nil {
		t.Fatal(err)
	}

	want := `{"blacklist":["bad/model"]}`
	if string(b) != want {
		t.Errorf("wire drift:\n got %s\nwant %s", b, want)
	}
}

func TestSelectionContextEmptyOmits(t *testing.T) {
	b, err := json.Marshal(SelectionContext{})
	if err != nil {
		t.Fatal(err)
	}

	if string(b) != `{}` {
		t.Errorf("empty SelectionContext should marshal to {}, got %s", b)
	}
}

func TestTriggerPayloadSelectionRoundTrip(t *testing.T) {
	p := TriggerPayload{
		CardID: "CM-001", Project: "alpha", RepoURL: "r",
		Selection: &SelectionContext{Blacklist: []string{"x"}},
	}

	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}

	var got TriggerPayload
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}

	if got.Selection == nil || len(got.Selection.Blacklist) != 1 || got.Selection.Blacklist[0] != "x" {
		t.Errorf("Selection did not round-trip: %+v", got.Selection)
	}
}

func TestSelectionContextRowsWireShape(t *testing.T) {
	// A shape pin: a real run never carries effort, prices and a blacklist together.
	sc := SelectionContext{
		Rows: &ModelRows{
			Orchestrator: ModelRow{Models: []string{"vendor/model-a", "vendor/model-b"}, Effort: "high"},
			Coder:        ModelRow{Models: []string{"vendor/model-b"}},
			Reviewer:     ModelRow{Models: []string{"vendor/model-a"}, Effort: "max"},
		},
		Models: []ModelInfo{
			{Slug: "vendor/model-a", ContextWindow: 200000, PromptPricePerTok: 0.5, CompletionPricePerTok: 1.5},
			{Slug: "vendor/model-b", ContextWindow: 1000000},
			{Slug: "vendor/model-c"},
		},
		Blacklist: []string{"bad/model"},
	}

	b, err := json.Marshal(sc)
	if err != nil {
		t.Fatal(err)
	}

	want := `{"rows":{` +
		`"orchestrator":{"models":["vendor/model-a","vendor/model-b"],"effort":"high"},` +
		`"coder":{"models":["vendor/model-b"]},` +
		`"reviewer":{"models":["vendor/model-a"],"effort":"max"}},` +
		`"models":[{"slug":"vendor/model-a","context_window":200000,` +
		`"prompt_price_per_tok":0.5,"completion_price_per_tok":1.5},` +
		`{"slug":"vendor/model-b","context_window":1000000},` +
		`{"slug":"vendor/model-c"}],` +
		`"blacklist":["bad/model"]}`
	if string(b) != want {
		t.Errorf("wire drift:\n got %s\nwant %s", b, want)
	}
}

func TestSelectionContextRowsZeroValues(t *testing.T) {
	cases := []struct {
		name string
		v    any
		want string
	}{
		{"no rows set", SelectionContext{Rows: &ModelRows{}}, `{"rows":{}}`},
		{"nil rows", SelectionContext{Models: []ModelInfo{{Slug: "a"}}}, `{"models":[{"slug":"a"}]}`},
		{"one role", ModelRows{Coder: ModelRow{Models: []string{"a"}}}, `{"coder":{"models":["a"]}}`},
		{"row without effort", ModelRow{Models: []string{"a", "b"}}, `{"models":["a","b"]}`},
		{"effort without models", ModelRow{Effort: "high"}, `{"models":null,"effort":"high"}`},
		{"model without window or prices", ModelInfo{Slug: "a"}, `{"slug":"a"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.v)
			if err != nil {
				t.Fatal(err)
			}

			if string(got) != tc.want {
				t.Errorf("got  %s\nwant %s", got, tc.want)
			}
		})
	}
}

func TestSelectionContextDecodesRows(t *testing.T) {
	in := `{"rows":{"orchestrator":{"models":["opus","sonnet"],"effort":"xhigh"},` +
		`"coder":{"models":["claude-sonnet-5"]},"reviewer":{"models":null}},` +
		`"models":[{"slug":"opus","context_window":1000000},{"slug":"claude-sonnet-5"}],` +
		`"blacklist":["bad/model"]}`

	var got SelectionContext
	if err := json.Unmarshal([]byte(in), &got); err != nil {
		t.Fatal(err)
	}

	want := SelectionContext{
		Rows: &ModelRows{
			Orchestrator: ModelRow{Models: []string{"opus", "sonnet"}, Effort: "xhigh"},
			Coder:        ModelRow{Models: []string{"claude-sonnet-5"}},
		},
		Models:    []ModelInfo{{Slug: "opus", ContextWindow: 1000000}, {Slug: "claude-sonnet-5"}},
		Blacklist: []string{"bad/model"},
	}
	// DeepEqual tells a nil list from an empty one, so the reviewer's "models": null must decode to nil.
	if !reflect.DeepEqual(got, want) {
		t.Errorf("decode drift:\n got %+v\nwant %+v", got, want)
	}
}
