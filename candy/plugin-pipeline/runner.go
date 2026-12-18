package pluginpipeline

import (
	"context"
	"errors"
	"fmt"

	"github.com/opencharly/plugin-pipeline/candy/plugin-pipeline/params"
	"github.com/opencharly/sdk"
)

// runner.go — the seam between the command surface and the stage runner (DESIGN §15.1, D-FLOW-1):
// `charly pipeline run <name>` is the one runner, and `resume` and `schedule` are CLI maintenance
// over the pipelines a project declares. The command surface (cli.go) resolves and validates the
// pipeline, then hands one request to the function below; the runner owns execution.

// errNoRunner is what each seam answers until the stage runner is wired in: a refusal, never a
// success, so a pipeline that did not run is never reported as one.
var errNoRunner = errors.New("the stage runner is not implemented")

// runRequest is one `pipeline run`: the pipeline's name, its validated body, the stage names in
// the order its `after:` graph gives, and the invocation's parameter values.
type runRequest struct {
	Name     string
	Pipeline params.Pipeline
	Order    []string
	Args     map[string]any
}

// resumeRequest is one `pipeline resume`: the answer to the gate a paused run waits on. Approve is
// tri-state — absent, false (a refusal) or true — so a caller that gave no decision is never read
// as one that refused; Cancel is an abort and a different arm from either.
type resumeRequest struct {
	Name     string
	Approve  *bool
	Response map[string]any
	Cancel   bool
}

// scheduleRequest is one `pipeline schedule <op>`: apply installs the declared schedule, list reads
// every installed one, remove deletes one and run-now fires it before its time.
type scheduleRequest struct {
	Op       string
	Name     string
	Pipeline params.Pipeline
}

// runPipeline runs one pipeline to its exit status.
func runPipeline(_ context.Context, _ *sdk.Executor, req runRequest) (int, error) {
	return 1, fmt.Errorf("pipeline run %s: %w", req.Name, errNoRunner)
}

// resumePipeline answers the gate a paused run waits on.
func resumePipeline(_ context.Context, _ *sdk.Executor, req resumeRequest) (int, error) {
	return 1, fmt.Errorf("pipeline resume %s: %w", req.Name, errNoRunner)
}

// schedulePipeline maintains the schedule a pipeline declares.
func schedulePipeline(_ context.Context, _ *sdk.Executor, req scheduleRequest) (int, error) {
	return 1, fmt.Errorf("pipeline schedule %s %s: %w", req.Op, req.Name, errNoRunner)
}
