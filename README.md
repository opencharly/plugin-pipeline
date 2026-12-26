# plugin-pipeline

The workflow kind `pipeline`, a named set of stages ordered by `after:`, which this plugin checks and does not run, and its command `charly pipeline`, which refuses.

## What it provides

- `kind:pipeline` — the `pipeline:` node. Core loads it, and `charly box validate` names each rule it breaks.
- `subcommand:pipeline` — `charly pipeline run`, `resume` and `schedule`. Each ends with an error: what is wrong with
  the call, or else `the stage runner is not implemented`.

## Use it

A repository that writes a pipeline declares this plugin in its `charly.yml`, unless its charly has the word built in:

```yaml
plugin:
  pipeline: '@github.com/opencharly/plugin-pipeline:<release>'

nightly:
  pipeline:
    description: Build the project, then test it.
    stage:
      build:
        step:
          - run: build the project
            command: make
            guard: {unless: make --question}
      test:
        after: [build]
        step:
          - check: the tests pass
            command: make test
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-pipeline/tags).
`charly box validate`, run in the repository's root, checks the pipeline.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-pipeline/plugin-pipeline/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
