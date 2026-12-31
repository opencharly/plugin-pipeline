# plugin-pipeline — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md).
> It governs this repo. This file adds the rules only this repo has; read the org rulebook first.
> The D-numbers are rows of the umbrella's [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md), and the
> `pipeline` word's of this repository's [`DESIGN.md`](DESIGN.md).

## C0 for this repo

- `/charly-pipeline:pipeline` — the kind and its command; before any change here.
- `/charly-internals:plugin` — before a change to `plugin.go`, `cmd/` or `charly.yml`.
- `/charly-internals:go` — before a change to `schema/` or `params/`.

## The schema decides what one stage may be

*Enforces: C4.* **When:** a rule about a pipeline is added or changed. **Do:** a rule one stage can
answer goes into `#Stage` (`schema/stage.cue`); only a rule that needs the whole pipeline goes into
`rules.go`, which the kind's `validate` method serves. **Done when:** the rule stands in one
of the two, and a test refuses what breaks it: in `schema_test.go` for the schema, in
`TestValidateNamesEachBrokenRule` for `rules.go`.

## The Go types follow the schema

*Enforces: C6.* **When:** `schema/` changes. **Do:** regenerate `params/cue_types_gen.go` with
`go test ./params -update`, never by hand.
**Done when:** `TestTheTypesAreGeneratedFromTheSchema` passes.

## One spec release

*Enforces: C5.* **When:** the release of `github.com/opencharly/spec`, the contract module, moves. **Do:** move it in `go.mod` and `cue.mod/module.cue`
together. **Done when:** `TestTheRepositoryStatesWhatThePluginAnswers` passes.

## Core is the only way out

*Enforces: C3.* **When:** the command needs to know something of the project. **Do:** ask core's host
service (D-PIPELINE-7); never read or write a file of the project. **Done when:** `TestTheCommandRefuses`
passes: its project has no files, only core's answers.

## The gate

| Change class | Command, at the repository root |
|---|---|
| any | `gofmt -l .`, which must print nothing, `go vet ./...`, `golangci-lint run ./...`, `go test -count=1 ./...` — always with `-count=1`: the tests build and start the plugin, and Go's test cache does not see that it changed |
| `charly.yml` | the above and `charly box validate` |

## Where things are documented

- `README.md` — what the plugin is, for a person who has never seen it.
- `.agents/skills/pipeline/SKILL.md` — authoring a pipeline and using the command; it changes with the kind and the
  command. `cold-read.md` beside it holds the tasks a new reader must pass.
