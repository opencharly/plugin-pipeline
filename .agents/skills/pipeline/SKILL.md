---
name: pipeline
description: 'The `pipeline` kind and the `charly pipeline` command: authoring a
  stage graph, an ask and a schedule, and what the command answers.'
---

# charly pipeline — the one workflow kind

A pipeline declares a named set of stages to run on the host, ordered by `after:` (DESIGN D-PIPELINE-1).

**`plugin-pipeline` has no stage runner.** It checks a pipeline and runs none. Every `charly pipeline`
command, `schedule list` included, ends with exit status 1. If its arguments are of the right form and `<name>` is
a pipeline of the project, it says `the stage runner is not implemented`, and otherwise what is wrong. It does
not compare the arguments with the pipeline: a missing or unknown parameter is not reported. So this page says
what an author declares and what each command asks for, and no command here runs a stage.

## When to load

Before you author a `pipeline:` node, change its rules, or use `charly pipeline`.

## Rules that never bend

1. **A stage does exactly one thing**: it runs steps (`step:`), runs another pipeline (`pipeline: <name>`),
   realizes deployments and runs their checks (`deployment: [<name>, …]`), checks candies
   (`candy: [<name>, …]`), or asks the keeper (`ask:`). The schema refuses a stage that says none or
   more than one.
2. **`after:` names other stages of the pipeline and forms no cycle.** The stages that wait for nothing
   run together; the order of the stages in the file has no effect.
3. **`lane:` and `when:` name parameters of the pipeline.** A parameter holds text, and is declared under
   `need: {parameter: …}` when a run must be given it, or under `use: {parameter: …}` with its default.
   A step reads it as an environment variable in upper case, each `-` written `_`: `release-tag` is `$RELEASE_TAG`.
   - `lane: {over: <parameter>}` asks for one run of the stage per line of the parameter; its steps read
     the line as `$LANE_ITEM`, and `concurrency:` says how many lanes run at once (1 without it).
   - `when: {<parameter>: <matcher>}`, as `when: {tag: {matches: "^v"}}`, asks for the stage only if every
     named parameter matches. A stage that is skipped counts as passed.
4. **`charly box validate` prints a diagnostic for each wrong name in `after:`, `lane:` or `when:`, and
   for a cycle in `after:`**; it asks the kind's `validate` method. A diagnostic names the stage it is
   about, and for a cycle every stage on it. Of several cycles it may name only one.
5. **`on_error:` says what a failed stage does to the run.** `fail`, the default, fails the run and starts no other
   stage; `continue` fails the run too, and goes on as if the stage had passed; `skip` goes on as if the stage
   had been skipped, and the run does not fail.
6. **Only `charly pipeline` asks for a run**: `run <name>`, or a schedule. A pipeline declares
   `schedule: {cron: "<minute> <hour> <day> <month> <weekday>"}` beside `stage:`, and `schedule apply <name>` asks
   for its installation. A scheduled run is given no parameter, so such a pipeline must not declare
   `need: {parameter: …}`, which `charly box validate` does not report: give each parameter a default under `use:`.
   Do not write a shell script or a timer that runs a pipeline.
7. **When the command refuses, nothing has happened**: no stage ran, no ask was answered and no schedule was
   installed. Report the pipeline as not run, and do not run its stages by hand in its place.

## The procedure

1. Write the node. This one checks each bed, then asks, and then publishes:

   ```yaml
   release:
       pipeline:
           description: Check each bed, then ask before publishing.
           need:
               parameter: {tag: {description: "The release to publish."}}
           use:
               parameter: {beds: {description: "The beds to check, one per line.", default: web-pod}}
           stage:
               check:
                   lane: {over: beds}
                   concurrency: 2
                   step:
                       - check: the bed passes
                         command: charly check live "$LANE_ITEM"
               confirm:
                   after: [check]
                   ask: {prompt: "Publish the release?", answer: {expect: {equals: "yes"}}}
               publish:
                   after: [confirm]
                   step:
                       - run: publish the release
                         command: ./publish "$TAG"
                         guard: {unless: './published "$TAG"'}
   ```

   A `check:` step observes and a `run:` step acts, so a `run:` step has a `guard:` that says when it has nothing
   to do: with `unless:`, when that command ends with exit status 0.
2. Validate the project: `charly box validate`.
3. Use the command. It first checks its arguments, then looks up `<name>` if it takes one, and then ends with
   the refusal above.

   | Command | What it asks for |
   |---|---|
   | `charly pipeline run <name> [--parameter NAME=VALUE]…` | a run, with the value of each parameter |
   | `charly pipeline resume <name> [--ask STAGE] --response TEXT` | an answer to the ask of a paused run: it grants the ask if it satisfies the ask's `expect:` |
   | `charly pipeline resume <name> [--ask STAGE] --refuse`, or `--cancel` | the ask refused, or cancelled: either one fails the stage of the ask, and its `on_error:` says what follows |
   | `charly pipeline schedule apply <name>`, `remove <name>`, `run-now <name>` | the declared schedule installed, removed, or fired before its time |
   | `charly pipeline schedule list` | the installed schedules |

   `resume` takes exactly one answer. When more than one ask waits, name the stage of the one you answer:
   `charly pipeline resume release --ask confirm --response yes`.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `the stage runner is not implemented` | the plugin has no stage runner | report the pipeline as not run |
| `after:` names no stage, or the stages wait for each other | the graph is wrong | correct the `after:` it names; for a cycle, remove one `after:` entry on it |
| `lane:` or `when:` names no parameter | the name is not under `need:` or `use:` | correct the name, or declare the parameter if it is missing |
| `<name> is a <kind>, not a pipeline` | the node is of another kind | name a `pipeline:` node |
| `unexpected argument pipeline` | neither a project in this directory nor charly's local document declares the plugin | go to the project, or declare the plugin in it: `plugin: {pipeline: '@github.com/opencharly/plugin-pipeline:<release>'}` |
| `no project in <directory>` | the command ran outside a project | go to one, or name it with `charly -C <directory>` |

## References

- `cold-read.md` — the tasks that prove this skill usable.
- `/charly-internals:plugin` — the plugin model, before you change the plugin itself.
