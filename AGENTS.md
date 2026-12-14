# AGENTS.md - contextmatrix-protocol

The CM↔backend wire contract: webhook DTOs, HMAC signing/verification, stable
error codes. Imported as a Go module by **contextmatrix**,
**contextmatrix-agent**, **contextmatrix-chat**, **contextmatrix-architect**,
**contextmatrix-backendkit** and **contextmatrix-vendorkit** - a change here
ripples to all six, so treat every edit as a public API change.

The root `package protocol` holds the DTOs, with the `selection/` and
`changelog/` subpackages beside it. `README.md` is the file-by-file contract
index; read it before editing a specific DTO.

## Boundary discipline

- **Stdlib only. No dependencies, ever.** `go.mod` has zero `require` lines; keep
  it that way.
- **DTOs are pure data - no business logic, no value validation.** Which worker
  statuses are valid, which models are allowed, which transitions are legal all
  live on the CM/backend side. This package pins field *shapes*, nothing more.
- **A closed wire vocabulary may ship one membership check.** When CM and a
  backend must accept the same set, its constants may come with one membership
  function (today only `ValidArchitectMode`). Membership only: no
  normalisation, defaults or policy.
- **The two package exceptions are `selection/` and `changelog/`.** `selection/`
  holds the role and tier vocabulary, and the Claude Code model check and
  alias list (`ClaudeCodeModelID`, `ClaudeCodeAliases`) that CM's validation,
  the agent and the architect apply and CM's picker mirrors, so the server
  rejects what the picker rejects.
  `changelog/`
  is the reference reading of a build's merge history: the `git log`
  arguments every component's build runs and a pure parse of their output
  into `[]protocol.Change`, so CM, the agent, chat and the architect filter
  their history by one rule. Each package's scope is exactly that. No logging,
  no I/O (the build runs git, not `changelog/`), no run-time state, no types
  from any other module. If a change needs one of those it belongs in the
  consumer, and if the line erodes the package moves to its own module.
- **Never break the wire shape.** Additive change only: new fields are
  `omitempty` (`omitzero` for a struct value), decoders tolerate unknown fields. The exception is a field whose
  zero value means something to the consumer: it carries no `omitempty`, and
  consumers read a missing or null list as empty. Examples are the blueprint
  view's lists (`pipeline`, `artifacts`, `slices`, a review's `findings`), its
  cost fields (`cap_usd` 0 = no cap, `priced` false = a run could not bind the cap), a step's
  `cost_usd`, and `BuildInfo.Changes`. `TestBlueprintZeroValuesStayOnTheWire`
  holds the blueprint shape. Renaming a field or changing a JSON tag breaks
  every consumer; removal follows the retirement rule below.
- **Versioning:** additive change = minor bump. A field may be retired only
  after every importer (contextmatrix, contextmatrix-agent, contextmatrix-chat,
  contextmatrix-architect, contextmatrix-backendkit, contextmatrix-vendorkit)
  has dropped it; the retiring commit is marked `!` and ships as a minor bump.
- **Secrets stay out of logs.** `LLMEndpoint.APIKey`, `LLMEndpoint.OAuthToken`,
  `GitToken`, `MCPAPIKey`, `GitCredentialsToken`, `GuestSpec.Token`,
  `TaskSkillsSource.Token`, and `ResearchStart.APIKey` are secrets. Never log
  them.

## Coding conventions

- Every DTO carries a doc comment; document each non-obvious field inline with its
  wire semantics and back-compat story (see `chat.go` for the pattern). These
  are the wire contract and stay despite the comment rule below.
- New optional field → `omitempty`, unless its zero value means something
  (see above). A struct value such as `time.Time` takes `omitzero`, because
  `omitempty` never omits a struct. Use a pointer (`*T`) when the consumer
  must distinguish "absent/legacy" from "present but zero".
- Stable error codes live in `codes.go`. Keep the set small - no codes for one-off
  situations. Each constant documents its HTTP status. Clients branch on `Code`,
  never on `Message`.
- Response bodies never echo raw `err.Error()` or user-supplied values. The single
  field name in a validation error is the only exception.

## Key domain rules

- **HMAC signs `method + "\n" + uri + "\n" + ts + "." + body`** (`hmac.go`).
  Binding method and URI stops a valid signature being replayed against another
  endpoint, or against a concurrent same-second request with a different query.
- **Asymmetric clock skew:** up to `DefaultMaxClockSkew` (5 min) in the past,
  `DefaultMaxFutureSkew` (30 s) in the future.
- **Replay defense** is a caller-supplied `ReplayCache` hook; `Verify` rejects a
  duplicate `(timestamp, signature)` pair when a cache is passed.
- **`Selection` is an agent-backend input** carrying the run channel's
  per-role model rows, the model list and the blacklist; the agent walks the
  rows itself.
- **`omitempty` is the back-compat proof:** an absent field marshals to nothing,
  so a pre-multi-user consumer sees byte-identical JSON. The pin tests assert this.

## Documentation

- Documentation must always be true: every statement matches the code at
  HEAD, and a change that makes a doc line false updates it in the same
  commit.
- Document the current state - what exists now and why, not how it got here.
- Comments explain only non-obvious decisions, constraints, safety invariants,
  or workarounds. Do not narrate what code does or record change history; git
  holds history. Keep comments to one or two tight lines unless a longer
  explanation is genuinely necessary. Rewrite or delete if you find comments
  that don't follow this rule.
- Never use em-dashes; use hyphens (-).
- Never reference plan phases, task numbers, or private card IDs in doc comments.

## Verification & commit discipline

Run before every commit:

```bash
make fmt && make test && make test-race && make lint && make build
```

CI enforces these on every pull request. The wire-pin tests are the safety
net, the selection package tests cover the Claude Code check and the tier set,
and the changelog tests pin every parse rule, with real `git log` runs proving
`GitLogArgs` and `Parse` agree.

The pin tests (`dto_test.go`, `architect_test.go`, `blueprint_test.go`,
`taskskills_test.go`, `selection_test.go`, `hmac_test.go`) marshal each DTO and
assert the exact JSON bytes. When you change a field tag on purpose,
update the expected bytes and confirm the matching decoder in every consumer repo.
When a pin test fails and you did not intend a wire change, you introduced drift -
fix the code, not the test.

- **Never commit to `main`.** Work on a feature branch; tasks of a plan or
  scope the user approved commit there without asking again. Pushing a
  feature branch and opening a PR need no approval; merging a PR, pushing
  to `main` and pushing a tag each need explicit user approval.
- Never reference plan phases, task numbers, or private card IDs in commit messages.
- No session links in commits or PRs.
- Write conventional commits - `type(scope): concise description`. Keep them
  short and focused; use bullet points in the body for the what and why, no
  long paragraphs.

```
feat(selection): map pinned model slugs to Claude Code model IDs
refactor(protocol)!: remove knowledge-base refresh DTOs
docs(current-state): document what exists now, not how we got here
```
