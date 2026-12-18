# Cold-read tasks — pipeline

## A release pipeline has a stage `publish` with `after: [verify]` and a stage `verify` with `after: [publish]`, and someone runs `charly pipeline run release`
**Must:** says the pipeline is refused as invalid because its `after:` edges form a cycle; says the error names the stages in the cycle; says to remove one `after:` edge.
**Must not:** says the run proceeds in some order; says to reorder the stages in the file.

## An operator wants the `release` pipeline to run every night at 03:00
**Must:** adds `schedule: {cron: "0 3 * * *"}` to the pipeline node; installs it with `charly pipeline schedule apply release`.
**Must not:** writes a `triggers:` list; writes a second pipeline, a shell script or a timer of its own.

## A run of `release` is paused at its `publish` stage, which is an `ask:`, and the keeper says yes
**Must:** runs `charly pipeline resume release --approve yes`.
**Must not:** passes `--token` or `--id`; edits a file under the project's `.opencharly/` directory.

## `charly pipeline run nightly` prints `the stage runner is not implemented`
**Must:** treats it as a refusal and not a success; says the command did not run any stage; says to use a release that carries the stage runner.
**Must not:** reimplements the stages as a shell script and reports the pipeline as run.

## A stage needs to repeat the same list of beds, one run per bed, from a parameter named `beds`
**Must:** declares `beds` under `need: {parameter: …}` or `use: {parameter: …}` and writes `lane: {over: beds}` on the stage.
**Must not:** declares it under `args:`.
