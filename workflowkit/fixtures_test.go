package workflowkit

import (
	"github.com/opencharly/plugin-pipeline/params"
	"github.com/opencharly/spec/spec"
)

// stepStage is a stage whose arm is a list of plan steps.
func stepStage(steps ...spec.Step) params.Stage {
	return params.Stage{Step: steps}
}

// ranAfter attaches `after:` edges to a stage, in the order given.
func ranAfter(st params.Stage, names ...string) params.Stage {
	for _, n := range names {
		st.After = append(st.After, spec.Name(n))
	}
	return st
}

// charlyCmd is one `run:` step carrying a host command.
func charlyCmd(intent, command string) spec.Step {
	return spec.Step{Run: intent, Command: command}
}
