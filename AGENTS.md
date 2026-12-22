# plugin-pipeline — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md).
> It governs this repo. This file adds the rules only this repo has; read the org rulebook first.
> The D-numbers are rows of the umbrella's [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md).

## C0 for this repo

- `/charly-pipeline:pipeline` — the kind and its command; before any change here.
- `/charly-internals:plugin` — before a change to `plugin.go`, `cmd/` or `charly.yml`.
- `/charly-internals:go` — before a change to `schema/` or `params/`.

## The schema decides what one stage may be

*Enforces: C4.* **When:** a rule about a pipeline is added or changed. **Do:** a rule one stage can
answer goes into `#Stage` (`schema/stage.cue`); only a rule that needs the whole pipeline — an `after:`
naming a stage, a cycle, a `lane:` over a declared parameter — goes into `workflowkit`, which the kind's
`validate` method serves. **Done when:** `pipeline_schema_corpus_test.go` refuses the bad stage, or
`workflowkit/validate_test.go` the bad pipeline, and not both.

## The Go types follow the schema

*Enforces: C6.* **When:** `schema/` changes. **Do:** regenerate `params/cue_types_gen.go` with
`charly candy params plugin-pipeline`, never by hand. `params/stage.go` is written by hand, because the
generator renders the `#Stage` union as an untyped map: an arm added to `#StageAlt` is added there.
**Done when:** `TestGeneratedParamsAreCurrentAndReproducible` and `TestStageHasTheArmsOfTheSchema`
pass.

## One spec release

*Enforces: C5.* **When:** the spec pin moves. **Do:** move it in `go.mod` and `cue.mod/module.cue`
together. **Done when:** `TestTheCueModuleNamesTheSpecTheGoModuleLinks` passes.

## Core is the only way out

*Enforces: C3.* **When:** the command needs a pipeline, or a run needs to keep state. **Do:** ask core's
host service (D-PROTO-13); never read or write a file of the project. **Done when:**
`TestRunReadsThePipelineFromCore` passes.

## The gate

| Change class | Command, at the repository root |
|---|---|
| any | `gofmt -l .`, `go vet ./...`, `golangci-lint run ./...`, `go test ./...` |
| `charly.yml` | the above and `charly box validate` |

## Where things are documented

- `README.md` — what the plugin is, and its layout.
- `.agents/skills/pipeline/SKILL.md` — authoring and running a pipeline; it changes with the kind and the
  command. `cold-read.md` beside it holds the tasks a new reader must pass.
