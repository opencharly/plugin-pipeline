package pluginpipeline

import (
	"context"
	"errors"
	"fmt"

	"github.com/alecthomas/kong"

	"github.com/opencharly/sdk"
)

// errNoRunner ends every operation: this plugin has no stage runner, and a pipeline that did not run is
// never reported as one that did.
var errNoRunner = errors.New("the stage runner is not implemented")

// call is one call of the command.
type call struct {
	sdk.Command
	ctx context.Context
}

// grammar is the whole command (D-FLOW-1, D-FLOW-3).
type grammar struct {
	Run      runPipeline `cmd:"" help:"Run a pipeline"`
	Resume   resume      `cmd:"" help:"Answer an ask that a paused run waits for"`
	Schedule schedule    `cmd:"" help:"Maintain the schedule that a pipeline declares"`
	Format   string      `enum:"text,json" default:"text" help:"How to print a result: text or json"`
}

func run(ctx context.Context, c sdk.Command) error {
	return sdk.RunInProcCLI("pipeline", &grammar{}, c.Args, kong.Bind(&call{c, ctx}), kong.Writers(c.Stdout, c.Stderr))
}

// named is the pipeline an operation is for.
type named struct {
	Name string `arg:"" help:"The name of the pipeline"`
}

// refuse looks the pipeline up in the project, so a wrong name is reported as one, and refuses.
func (n named) refuse(c *call) error {
	if c.RepoRoot == "" {
		return fmt.Errorf("no project in %s: go to one, or name it with -C <directory>", c.Directory)
	}
	core, err := sdk.ExecutorForInvoke(c.ctx, "")
	if err != nil {
		return err
	}
	node, err := core.Project(c.ctx, n.Name)
	if err != nil {
		return err
	}
	if node.Kind != "pipeline" {
		return fmt.Errorf("%s is a %s, not a pipeline", n.Name, node.Kind)
	}
	return fmt.Errorf("pipeline %s: %w", n.Name, errNoRunner)
}

// runPipeline is `charly pipeline run`.
type runPipeline struct {
	named
	Parameter map[string]string `mapsep:"none" placeholder:"NAME=VALUE" help:"The value of a parameter; repeat it for each one"`
}

// Run refuses.
func (r *runPipeline) Run(c *call) error { return r.refuse(c) }

// resume is `charly pipeline resume`. It gives exactly one answer.
type resume struct {
	named
	Ask      string  `placeholder:"STAGE" help:"The stage that asks; needed where more than one ask waits"`
	Response *string `xor:"answer" required:"" placeholder:"TEXT" help:"Answer with a response: it grants the ask if it satisfies the ask's expect"`
	Refuse   bool    `xor:"answer" required:"" help:"Refuse the ask"`
	Cancel   bool    `xor:"answer" required:"" help:"Cancel the ask"`
}

// Run refuses. An option that is given as false is no answer.
func (r *resume) Run(c *call) error {
	if r.Response == nil && !r.Refuse && !r.Cancel {
		return errors.New("no answer: give --response, --refuse or --cancel")
	}
	return r.refuse(c)
}

// schedule is `charly pipeline schedule`.
type schedule struct {
	Apply  scheduled `cmd:"" help:"Install the schedule of a pipeline"`
	List   list      `cmd:"" help:"List the installed schedules"`
	Remove scheduled `cmd:"" help:"Remove the installed schedule of a pipeline"`
	RunNow scheduled `cmd:"" help:"Run a pipeline before its schedule does"`
}

type scheduled struct{ named }

// Run refuses.
func (s *scheduled) Run(c *call) error { return s.refuse(c) }

type list struct{}

// Run refuses.
func (*list) Run() error { return fmt.Errorf("the installed schedules: %w", errNoRunner) }
