# DESIGN.md — plugin-pipeline: the word `pipeline`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of the
workflow kind `pipeline` and its command `charly pipeline`, which this repository serves. Its rules have ids of
their own, `D-PIPELINE-<n>`.

**D-PIPELINE-1 A pipeline is the one workflow kind: a named set of stages run in the host venue.** Its body
carries `description`, the parameters it must be given (`need:`) or may be given with a default (`use:`), optional `input_file:` and
`output_file:`, an optional `schedule:`, and the required `stage:`, a map keyed by stage name. The map carries
no order, so the one order is the graph `after:` declares: a stage starts as soon as the stages its `after:`
names are over, so stages that wait for nothing run together. `after:` names other stages of the same pipeline
and forms no cycle. A gate over deployments, an agent loop over a run and an approval are stages, never fields
of their own.

**D-PIPELINE-2 A stage does exactly one thing**, by one of five arms: it runs steps (`step:`, which observe the
host venue), runs another pipeline (`pipeline:`, a `pipeline` node), realizes deployments and runs their checks
(`deployment:`, nodes of the `pod`, `vm`, `local` and `kubernetes` kinds), checks candies on their check
instances (`candy:`, `candy` and `box` nodes), or asks (`ask:`). The schema refuses a stage that says none or
more than one.

**D-PIPELINE-3 Every stage carries the same fields beside its arm:** `after:`, `when:`, `timeout:`, `retry:`,
`on_error:`, `lane:` and `concurrency:`.
- `when:` holds a matcher for each parameter it names, never an expression; every named parameter must match,
  and a stage whose condition does not match is skipped and counts as passed.
- `lane: {over: <parameter>}` runs the stage once for each line of the list the parameter holds; its steps read
  the line as `$LANE_ITEM`, and `concurrency:` (1 without it) bounds how many lanes, deployments or candies run
  at once.
- `timeout:` bounds all lanes and tries of the stage together; when it ends nothing more of the stage starts,
  what still runs is cancelled and the stage fails, whatever an inner pipeline makes of it. Only a stage that is
  itself an ask takes its `unanswered:` outcome instead.
- `on_error:` says what follows a failed stage, for the run of the pipeline that names it: `fail`, the default,
  fails the run and starts no further stage, those already started running to their own end except a waiting
  ask; `continue` fails the run too and goes on as if the stage had passed; `skip` goes on as if the stage had
  been skipped, and the run does not fail.
- `retry:` (the contract's `#Retry`) re-runs the stage while it fails: until a deadline, for a declared bounded
  count of tries, or until the tries stall — a try's score is the number of checks it passed, and tries stall
  when that many in a row beat no earlier try's. A try after the first finds the previous try's verdicts, each
  check by `id` and whether it passed, in the file `RETRY_RESULT` names. A repetition never repeats a failed
  plugin call and is never blind. A failed step, lane, deployment or candy fails the stage, and the other lanes,
  deployments and candies still run; a step whose call ends in an error and not in a verdict is a failed step
  and gets no further try; a `pipeline:` stage fails when the run of that pipeline fails. Nothing else repeats
  a stage.

**D-PIPELINE-4 An ask is a stage that waits for an answer through its answer channel.** `ask:` carries
`prompt:` and `answer:`: `expect:`, a matcher, and `unanswered:`, the outcome when nobody answers — one of the
three answer words `granted`, `refused` and `cancelled`, `refused` by default. While an ask waits the run is
paused, and the stages that do not wait for it still start and end. A response that satisfies `expect:` — or
any where there is none — grants the ask; one that does not is an error
naming `expect:`, and the ask waits on. The words `refused` and `cancelled` settle the ask on themselves and
fail the stage under its `on_error:`. When an `on_error: fail` ends the run, or the `timeout:` of a stage around
the ask ends, the ask settles on `cancelled`. Where more than one ask waits, the command names one by the stage
that holds it.

**D-PIPELINE-5 The whole-pipeline rules are the kind's `validate` method; one stage is the schema's.**
`schema/pipeline.cue` and `schema/stage.cue` decide what a pipeline and one stage may be. `rules.go` enforces
D-PIPELINE-1's rule on `after:` across the whole pipeline — naming each `after:` that names no stage and, for a
cycle, every stage on it, one cycle of several — and refuses a `lane:` or `when:` that names no parameter
declared under `need:` or `use:`. `charly box validate` prints a diagnostic for each of them, naming the stage
it is about.

**D-PIPELINE-6 The command is `charly pipeline`**: `run <name> [--parameter NAME=VALUE]…`; `resume <name>
[--ask STAGE]` with exactly one of `--response TEXT`, `--refuse` and `--cancel`; `schedule apply <name>`,
`schedule remove <name>`, `schedule run-now <name>` and `schedule list`; `--format text|json` picks how a result
is printed, and one call has a deadline of `1m` (`#PipelineSubcommand.deadline`). A step reads each parameter
as an environment variable in upper case with each `-` written `_`: `release-tag` is `$RELEASE_TAG`. A schedule is `schedule: {cron: "<minute> <hour> <day> <month> <weekday>"}`,
five whitespace-separated fields. A scheduled run is given no parameter, so a pipeline that declares a
`schedule:` declares no `need:`; `charly box validate` does not report that conflict, so each parameter of such
a pipeline takes a default under `use:`.

**D-PIPELINE-7 This repository has no stage runner: it checks a pipeline and runs none.** Every operation
checks the form of its arguments, looks the pipeline up in the project through core where it takes a name — it
never reads or writes a file of the project, and it does not compare the arguments with the pipeline, so a
missing or unknown parameter is not reported — and ends with exit status 1, saying what is wrong with the call
or else `the stage runner is not implemented`. When the command refuses, nothing has happened: no stage ran, no
ask was answered and no schedule was installed.

## Shapes

`schema/pipeline.cue` holds `#Pipeline`, `#Schedule`, `#Cron` and `#PipelineSubcommand`; `schema/stage.cue`
holds `#Stage`, `#StageAlt`, `#StageFields`, `#StageAsk`, `#Answer` and `#Lane`; the Go types generated from
them stand in `params/cue_types_gen.go`.
