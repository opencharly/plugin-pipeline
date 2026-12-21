# AGENTS.md — plugin-pipeline

Standalone plugin repo owning the `pipeline` word: `kind:pipeline` and `subcommand:pipeline`
(D-PLUG-1). The repository is the plugin candy and its Go module (`github.com/opencharly/plugin-pipeline`).

`charly pipeline run <name>` reads the pipeline through the host `project` row, validates it with
`workflowkit.ValidatePipeline`, and hands one request to the runner seam in `runner.go`. The
`pipeline:` node's body is `schema/pipeline.cue`'s `#Pipeline`; the stage vocabulary is the
contract's (`schema.#Stage`). The plugin serves no verb: a verb is a fact or a protocol
observation (D-VERB-6).

Canonical files:

- `charly.yml` — the `plugin-pipeline:` candy (`module:`, `provide:`, `step:`) and the `pipeline:`
  skill node.
- `plugin.go` (the methods), `cli.go`, `entity.go`, `runner.go`, `workflowkit/`,
  `schema/pipeline.cue`, `params/cue_types_gen.go` (generated — never hand-edit),
  `cmd/serve/main.go`.

## Load these skills first (R0)

- `/charly-pipeline:pipeline` — the `charly pipeline` reference, `.agents/skills/pipeline/SKILL.md`.
- `/charly-internals:plugin` — the plugin authoring reference and the per-plugin CUE schema.
- `/charly-internals:go` — SDD and the schema → generated-code pipeline.
- `/charly-internals:git-workflow` — before any git/PR action.

## Build / validate / test

- `go build ./...`, `go vet ./...`, `gofmt -l .` and `go test ./...` at the repository root.
- `charly box validate` at the repo root — the structural check of the candy.
- The merge gate is the org-wide `charly/pr-validator` (`validate / validate`, defined in
  `opencharly/.github`); this repo has no per-repo candy gate.

## Modify this repo

- Edit the candy, the Go source and `schema/pipeline.cue` together: the schema is the single
  source for `params/cue_types_gen.go`, and `TestGeneratedParamsAreCurrentAndReproducible` fails when
  the committed file is stale or not reproducible.
- The stage-graph rules live in `workflowkit` (`stage.go` — the arm dispatcher, the `after:`
  topology and the schema defaults — and `validate.go`); the kind's `validate` row serves them.
- Persistent run state goes through the host `record` rows, never a file in the project tree.
- Keep the `pipeline` skill in step with any change to the command or the kind.

## Landing

Load `/charly-internals:git-workflow` before any git/PR action. The authoritative rulebook is the
umbrella `AGENTS.md` in `opencharly/opencharly`.
