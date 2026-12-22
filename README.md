# plugin-pipeline

The pipeline plugin for OpenCharly: the one workflow kind and its command. A pipeline is a
named set of stages run in the host venue, ordered by `after:`; `charly pipeline run <name>`
runs one, and it is also what a declared `schedule:` fires.

The plugin is an out-of-tree Go module served over the method-table service. One word, two roles:

| Role | Surface |
|---|---|
| `kind:pipeline` | the `pipeline:` node — `description`, `stage`, optionally `need`, `use`, `input_file`, `output_file`, `schedule` — resolved and validated here |
| `subcommand:pipeline` | `charly pipeline run <name>`, `charly pipeline resume <name>`, `charly pipeline schedule <apply\|list\|remove\|run-now>` |

- **Validation.** The schema declares the body (`schema/pipeline.cue`) and the stage
  (`schema/stage.cue`), and decides what one stage may be: exactly one arm, its fields and words.
  The kind's `validate` method decides what needs the whole pipeline: an `after:` naming a stage, no
  cycle, a `lane:` over a declared parameter.
- **The runner.** The command surface resolves the pipeline through the host and hands one request
  to the runner seam in `runner.go`; each seam refuses until the stage runner is wired in.
- **Schema.** `schema/` is the single source for `params/cue_types_gen.go`; `params/stage.go` is the
  hand-written type of the stage union. Regenerate with `charly candy params plugin-pipeline`.

## Layout

The repository is the plugin's one candy and its one Go module:

- `charly.yml` — the `plugin-pipeline:` candy (`module:`, `provide:`) and the `pipeline:` skill node.
- `plugin.go` (the server), `cli.go` (the command), `entity.go`, `runner.go`, `workflowkit/` (the
  stage model and the stage-graph rules), `schema/`, `params/`,
  `cmd/serve/main.go`.
- `.github/workflows/` — the CalVer tag at every merge commit, and the release image.

## Related

- `/charly-pipeline:pipeline` — the `charly pipeline` reference, the skill `.agents/skills/pipeline/SKILL.md`,
  routed by the `pipeline:` node in `charly.yml`.
- `/charly-internals:plugin` — the plugin model.
- [`opencharly/charly`](https://github.com/opencharly/charly) — the charly CLI.
