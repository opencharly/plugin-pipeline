# plugin-pipeline

The pipeline plugin for OpenCharly: the one workflow kind and its command. A pipeline is a
named set of stages run in the host venue, ordered by `after:`; `charly pipeline run <name>`
runs one, and it is also what a declared `schedule:` fires.

The plugin is an out-of-tree Go module served over the method-table service. One word, two roles:

| Role | Surface |
|---|---|
| `kind:pipeline` | the `pipeline:` node — `description`, `stage`, optionally `need`, `use`, `input_file`, `output_file`, `schedule` — resolved and validated here |
| `subcommand:pipeline` | `charly pipeline run <name>`, `charly pipeline resume <name>`, `charly pipeline schedule <apply\|list\|remove\|run-now>` |

- **Validation.** The schema (`schema/pipeline.cue`) declares the body and imports the contract's
  stage vocabulary; the kind's `validate` row enforces what a schema cannot — exactly one arm per
  stage, `after:` naming a stage, no cycle, a `lane:` over a declared parameter.
- **The runner.** The command surface resolves the pipeline through the host and hands one request
  to the runner seam in `runner.go`; each seam refuses until the stage runner is wired in.
- **Schema.** `schema/pipeline.cue` is the single source for `params/cue_types_gen.go`; regenerate
  it with `charly candy params plugin-pipeline`.

## Layout

The repository is the plugin's one candy and its one Go module:

- `charly.yml` — the `plugin-pipeline:` candy (`module:`, `provide:`) and the `pipeline:` skill node.
- `plugin.go` (the server), `cli.go` (the command), `entity.go`, `runner.go`, `workflowkit/` (the
  stage model and the stage-graph rules), `schema/pipeline.cue`, `params/cue_types_gen.go`,
  `cmd/serve/main.go`.
- `.github/workflows/` — the CalVer tag at every merge commit, and the release image.

## Related

- `/charly-pipeline:pipeline` — the `charly pipeline` reference, the skill `.agents/skills/pipeline/SKILL.md`,
  routed by the `pipeline:` node in `charly.yml`.
- `/charly-internals:plugin` — the plugin model.
- [`opencharly/charly`](https://github.com/opencharly/charly) — the charly CLI.
