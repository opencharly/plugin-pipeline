package workflowkit

import "github.com/opencharly/spec/spec"

// stepStage is a stage whose arm is a list of plan steps.
func stepStage(steps ...spec.Step) spec.Stage {
	return spec.Stage{Step: spec.StageStep{Step: steps}}
}

// ranAfter attaches `after:` edges to a stage, in the order given.
func ranAfter(st spec.Stage, names ...string) spec.Stage {
	for _, n := range names {
		st.After = append(st.After, spec.StageName(n))
	}
	return st
}

// charlyCmd is one `run:` step carrying a host command.
func charlyCmd(intent, command string) spec.Step {
	return spec.Step{Run: intent, Command: command}
}
