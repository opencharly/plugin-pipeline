package pluginpipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/opencharly/plugin-pipeline/candy/plugin-pipeline/workflowkit"
	"github.com/opencharly/sdk"
)

// runCLI is the `charly pipeline` command surface (DESIGN §15.1, §22):
//
//	pipeline run <name> [--args-json <json-object>]
//	pipeline resume <name> [--approve yes|no] [--response-json <json-object>] [--cancel]
//	pipeline schedule <apply|list|remove|run-now> [<name>]
//
// `run` resolves the named pipeline through the host and hands it to the one runner (runner.go);
// `resume` supplies the answer an `ask:` stage waits on; `schedule` installs, lists and removes a
// pipeline's declared schedule and fires it before its time. A usage error exits 2, a failure 1.
func runCLI(ctx context.Context, args []string, ex *sdk.Executor) (int, error) {
	if len(args) == 0 {
		return 2, fmt.Errorf("pipeline: need run|resume|schedule")
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "run":
		return runCmd(ctx, rest, ex)
	case "resume":
		return resumeCmd(ctx, rest, ex)
	case "schedule":
		return scheduleCmd(ctx, rest, ex)
	}
	return 2, fmt.Errorf("pipeline: unknown command %q (want run, resume or schedule)", sub)
}

func runCmd(ctx context.Context, rest []string, ex *sdk.Executor) (int, error) {
	if len(rest) == 0 || strings.HasPrefix(rest[0], "-") {
		return 2, fmt.Errorf("pipeline run <name> [--args-json <json-object>]")
	}
	name := rest[0]
	argv, err := objectFlag(rest[1:], "--args-json")
	if err != nil {
		return 2, fmt.Errorf("pipeline run %s: %w", name, err)
	}
	p, err := loadEntity(ctx, name, ex)
	if err != nil {
		return 1, err
	}
	order, err := workflowkit.StageOrder(p.Stage)
	if err != nil {
		return 1, fmt.Errorf("pipeline run %s: %w", name, err)
	}
	return runPipeline(ctx, ex, runRequest{Name: name, Pipeline: p, Order: order, Args: argv})
}

func resumeCmd(ctx context.Context, rest []string, ex *sdk.Executor) (int, error) {
	if len(rest) == 0 || strings.HasPrefix(rest[0], "-") {
		return 2, fmt.Errorf("pipeline resume <name> [--approve yes|no] [--response-json <json-object>] [--cancel]")
	}
	name := rest[0]
	req := resumeRequest{Name: name, Cancel: hasFlag(rest[1:], "--cancel")}
	if hasFlag(rest[1:], "--approve") {
		switch v := flagValue(rest[1:], "--approve"); v {
		case "yes":
			t := true
			req.Approve = &t
		case "no":
			f := false
			req.Approve = &f
		default:
			return 2, fmt.Errorf("pipeline resume %s: --approve %q: accepted values are yes, no", name, v)
		}
	}
	resp, err := objectFlag(rest[1:], "--response-json")
	if err != nil {
		return 2, fmt.Errorf("pipeline resume %s: %w", name, err)
	}
	req.Response = resp
	return resumePipeline(ctx, ex, req)
}

func scheduleCmd(ctx context.Context, rest []string, ex *sdk.Executor) (int, error) {
	if len(rest) == 0 {
		return 2, fmt.Errorf("pipeline schedule <apply|list|remove|run-now> [<name>]")
	}
	op, rest := rest[0], rest[1:]
	switch op {
	case "apply", "list", "remove", "run-now":
	default:
		return 2, fmt.Errorf("pipeline schedule: unknown operation %q (want apply, list, remove or run-now)", op)
	}
	req := scheduleRequest{Op: op}
	if op != "list" {
		if len(rest) == 0 || strings.HasPrefix(rest[0], "-") {
			return 2, fmt.Errorf("pipeline schedule %s <name>", op)
		}
		req.Name = rest[0]
		p, err := loadEntity(ctx, req.Name, ex)
		if err != nil {
			return 1, err
		}
		req.Pipeline = p
	}
	return schedulePipeline(ctx, ex, req)
}

// hasFlag reports whether the flag is present among args.
func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

// flagValue returns the token after flag, or "" when the flag is absent or last.
func flagValue(args []string, flag string) string {
	for i, a := range args {
		if a == flag && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

// objectFlag parses a `--flag '<json-object>'` value into a map. An absent flag is an empty map;
// a present one that is not a JSON object is a named error rather than a silent drop.
func objectFlag(args []string, flag string) (map[string]any, error) {
	if !hasFlag(args, flag) {
		return nil, nil
	}
	raw := flagValue(args, flag)
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return nil, fmt.Errorf("%s: want a JSON object, got %q", flag, raw)
	}
	return out, nil
}
