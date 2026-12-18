---
name: pipeline
description: 'The `charly pipeline` command and the `pipeline` kind: authoring a
  stage graph, running it, answering an ask, and scheduling it.'
---

# charly pipeline — the one workflow kind

A pipeline is a named set of stages run in the host venue, ordered by `after:` (DESIGN §15.1,
D-FLOW-1). `candy/plugin-pipeline` serves it as `kind:pipeline` and as `subcommand:pipeline`,
the `charly pipeline` command, over the method-table service.

## When to load

Before you author a `pipeline:` node, change its stage rules, or touch `charly pipeline run`,
`resume` or `schedule`.

## Rules that never bend

1. **A stage does exactly one thing**: runs steps, runs another pipeline, realizes deployments
   and runs their checks, checks candies, or asks the keeper. The kind's `validate` row refuses a
   stage that sets none or more than one, an `after:` that names no stage or itself, a cycle (it
   names the stages in it), and a `lane:` over a parameter the pipeline does not declare.
2. **There is one runner.** `charly pipeline run <name>` runs a pipeline and is what a declared
   `schedule: {cron}` fires; no second engine exists.
3. **A run that reaches an `ask:` waits in `paused`**; `charly pipeline resume <name> --approve
   yes|no`, `--response-json <object>` or `--cancel` answers it.
4. **A pipeline is read through the host** (the `project` row), never from the project's files.
5. **A pipeline's parameters are its `need:` and `use:`**, any text, and `--args-json <object>`
   gives a run their values. A stage runs once per item of a parameter's list with
   `lane: {over: <parameter>}`, and the parameter must be declared:

   ```yaml
   release:
       pipeline:
           description: Check each bed.
           use:
               parameter: {beds: {description: "The beds to check, one per line.", default: web-pod}}
           stage:
               check:
                   lane: {over: beds}
                   step:
                       step:
                           - check: the bed passes
                             command: charly check live "$LANE_ITEM"
   ```

## The procedure

1. Write the node: `description`, the stages under `stage:`, optionally `need:`, `use:`,
   `input_file:`, `output_file:` and `schedule: {cron: "<5-field cron>"}`.
2. Run it with `charly pipeline run <name>`; install or inspect its schedule with `charly
   pipeline schedule apply|list|remove|run-now [<name>]`.
3. Regenerate the Go params after a schema edit with `charly candy params plugin-pipeline`; a
   test fails when the committed file is stale.

## When it goes wrong

| Symptom | Cause | The ONE action |
|---|---|---|
| `pipeline run: the stage runner is not implemented` | the release you run does not carry the stage runner | run a release that carries it; the command never reports a success it did not perform, so no stage ran and nothing is to be worked around |
| `no host executor` | the binary ran outside charly | run `charly pipeline …` through charly |
| a load error naming stages in a cycle | `after:` forms a cycle | break the cycle in the named stages |

## References

- `/charly-internals:plugin` — the plugin model and the per-plugin CUE schema.
- `/charly-internals:go` — SDD and the schema → generated-code pipeline.
