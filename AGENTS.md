# AGENTS.md — plugin-pipeline

Standalone plugin repo owning the `pipeline` word: `kind:pipeline` and `subcommand:pipeline`
(D-PLUG-1). The plugin is a Go module at `candy/plugin-pipeline/` (module path
`github.com/opencharly/plugin-pipeline/candy/plugin-pipeline`); the root `charly.yml` declares
`discover: candy` so the repo is a project and its candy is scanned.

`charly pipeline run <name>` reads the pipeline through the host `project` row, validates it with
`workflowkit.ValidatePipeline`, and hands one request to the runner seam in `runner.go`. The
`kind: pipeline` body is this repo's own (`schema/pipeline.cue`'s `#Pipeline` / `#PipelineValue`),
declared on the `kind` capability as `InputDef: "#PipelineValue"`; the stage vocabulary is the
contract's (`schema.#Stage`). The plugin serves no verb: a verb is a fact or a protocol
observation (D-VERB-6).

Canonical files:

- `candy/plugin-pipeline/charly.yml` — the `plugin-pipeline:` candy entity (`plugin:` block,
  `plan:` checks) and the `pipeline-skill:` skill entity.
- `candy/plugin-pipeline/` — the Go source: `plugin.go` (the server rows), `cli.go`, `entity.go`,
  `runner.go`, `workflowkit/`, `schema/pipeline.cue`, `params/cue_types_gen.go` (generated — never
  hand-edit), `cmd/serve/main.go`.

## Load these skills first (R0)

- `/charly-pipeline:pipeline` — the `charly pipeline` reference, projected from this candy's
  `pipeline-skill:` entity.
- `/charly-internals:plugin` — the plugin authoring reference and the per-plugin CUE schema.
- `/charly-internals:go` — SDD and the schema → generated-code pipeline.
- `/charly-internals:git-workflow` — before any git/PR action.

## Build / validate / test

- `go build ./...`, `go vet ./...`, `gofmt -l .` and `go test ./...` in `candy/plugin-pipeline/`.
- `charly box validate` at the repo root — the structural check of the candy and its `plugin:` block.
- The merge gate is the org-wide `charly/pr-validator` (`validate / validate`, defined in
  `opencharly/.github`); this repo has no per-repo candy gate.

## Modify this repo

- Edit the candy entity, the Go source and `schema/pipeline.cue` together: the schema is the single
  source for `params/cue_types_gen.go`, and `TestGeneratedParamsAreCurrentAndReproducible` fails when
  the committed file is stale or not reproducible.
- The stage-graph rules live in `workflowkit` (`stage.go` — the arm dispatcher, the `after:`
  topology and the schema defaults — and `validate.go`); the kind's `validate` row serves them.
- Persistent run state goes through the host `record` rows, never a file in the project tree.
- Keep the `pipeline-skill:` entity in step with any change to the command or the kind.

## Landing

Load `/charly-internals:git-workflow` before any git/PR action. The authoritative rulebook is the
umbrella `AGENTS.md` in `opencharly/opencharly`.
