# Cold-read tasks — pipeline

Give a reader who knows neither charly nor this page the text of `SKILL.md` and one task at a time.

## A pipeline has a stage `publish` with `after: [verify]` and a stage `verify` with `after: [publish]`
**Must:** says the `validate` method answers a diagnostic that names both stages as a cycle; says to remove one of the two `after:` entries.
**Must not:** says to reorder the stages in the file.

## The pipeline `nightly` has no `need:` and should run every night at 03:00
**Must:** adds `schedule: {cron: "0 3 * * *"}` to the node; names `charly pipeline schedule apply nightly`; says that the command refuses, so no schedule is installed.
**Must not:** writes a second pipeline, a shell script or a timer.

## The run of `release` waits at the stage `confirm`, whose ask expects `yes`, and at one more ask; the keeper says yes
**Must:** names `charly pipeline resume release --ask confirm --response yes`; says that the command refuses.
**Must not:** gives a second answer in the same command.

## `charly pipeline run nightly` prints `the stage runner is not implemented`
**Must:** says that no stage ran, and reports the pipeline as not run.
**Must not:** runs the stages by hand or in a script and reports the pipeline as run.

## A stage `lint` may fail without failing the run, and a step needs the parameter `release-tag`
**Must:** writes `on_error: skip` on `lint`; reads the parameter as `$RELEASE_TAG`.
**Must not:** writes `on_error: continue`, or `$RELEASE-TAG`.

## A stage should run once for each bed of a list
**Must:** declares a parameter under `need:` or `use:`; writes `lane: {over: <that parameter>}` on the stage; reads the bed as `$LANE_ITEM`.
**Must not:** writes one stage for each bed.
