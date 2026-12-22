package workflowkit

// validate.go — the rules of a stage graph that need the whole pipeline, which the schema cannot
// express. What one stage may be — exactly one arm, its name, fields, words and durations, and no
// name twice under `after:` — is #Stage's (schema/stage.cue), and every body has passed it.
//
//   - a pipeline declares at least one stage;
//   - every `after:` names another stage of this pipeline: an ordering edge to nothing would run a
//     consumer before its producer;
//   - a `lane:` iterates a parameter the pipeline declares under `need:` or `use:` (D-FLOW-1);
//   - the graph has no cycle (StageOrder).
//
// It returns a joined error naming every problem, so an author fixes one round.

import (
	"errors"
	"fmt"
	"sort"

	"github.com/opencharly/plugin-pipeline/params"
)

// ValidatePipeline validates one authored pipeline: its ordering edges, its lanes, and the graph
// itself (no cycle).
func ValidatePipeline(p *params.Pipeline) error {
	if p == nil {
		return errors.New("pipeline is nil")
	}
	var errs []error
	if len(p.Stage) == 0 {
		errs = append(errs, errors.New("stage: a pipeline declares at least one stage"))
	}

	for _, name := range StageNames(p) {
		st := p.Stage[name]
		where := fmt.Sprintf("stage %q", name)
		for _, ref := range st.After {
			producer := string(ref)
			if producer == name {
				errs = append(errs, fmt.Errorf("%s: after: names itself — a stage cannot run after itself", where))
				continue
			}
			if _, ok := p.Stage[producer]; !ok {
				errs = append(errs, fmt.Errorf("%s: after: %q names no stage of this pipeline", where, producer))
			}
		}

		if over := string(st.Lane.Over); over != "" {
			if !declaresParameter(p, over) {
				errs = append(errs, fmt.Errorf("%s: lane: over %q names no parameter — declare it under `need: {parameter: …}` or `use: {parameter: …}`", where, over))
			}
		}
	}

	// The graph. A cycle is a load error, and it names the stages in it.
	if _, oerr := StageOrder(p.Stage); oerr != nil {
		errs = append(errs, oerr)
	}
	return errors.Join(errs...)
}

// declaresParameter reports whether the pipeline names the parameter under `need:` or `use:`
// (D-FLOW-1: a pipeline's parameters are its needs and uses). Core gives both their shape and holds the
// body to it (D-SCH-12); here they are open values, and one that holds no parameters declares none.
func declaresParameter(p *params.Pipeline, name string) bool {
	for _, table := range []map[string]any{p.Need, p.Use} {
		parameters, _ := table["parameter"].(map[string]any)
		if _, ok := parameters[name]; ok {
			return true
		}
	}
	return false
}

// StageNames returns the pipeline's stage names in declaration-independent (sorted) order:
// the map carries no order, and every reader that needs a stable list (a count, a
// diagnostic) must not re-derive one.
func StageNames(p *params.Pipeline) []string {
	if p == nil {
		return nil
	}
	out := make([]string, 0, len(p.Stage))
	for name := range p.Stage {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
