package pluginpipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/opencharly/plugin-pipeline/params"
	"github.com/opencharly/spec/spec"
)

// rules are those of D-PIPELINE-5 that need the whole pipeline: `after:` names its stages and forms no cycle,
// and `lane:` and `when:` name its parameters. What one stage may say is the schema's to decide.
func rules(_ context.Context, node spec.ValidateInput) ([]string, error) {
	raw, err := json.Marshal(node.Body)
	if err != nil {
		return nil, err
	}
	var p struct {
		params.Pipeline
		// A stage is a union, which its generated type holds as an open map. These are the fields every stage has.
		Stage map[string]params.StageFields `json:"stage"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	var broken []string
	for _, name := range slices.Sorted(maps.Keys(p.Stage)) {
		stage := p.Stage[name]
		for _, before := range stage.After {
			if _, ok := p.Stage[string(before)]; !ok {
				broken = append(broken, fmt.Sprintf("stage %q: `after:` names %q, which is no stage of this pipeline (D-PIPELINE-5)", name, before))
			}
		}
		if over := string(stage.Lane.Over); over != "" && !hasParameter(p.Pipeline, over) {
			broken = append(broken, fmt.Sprintf("stage %q: `lane:` names %q, which is no parameter of this pipeline: declare it under `need:` or `use:` (D-PIPELINE-5)", name, over))
		}
		for _, parameter := range slices.Sorted(maps.Keys(stage.When)) {
			if !hasParameter(p.Pipeline, parameter) {
				broken = append(broken, fmt.Sprintf("stage %q: `when:` names %q, which is no parameter of this pipeline: declare it under `need:` or `use:` (D-PIPELINE-5)", name, parameter))
			}
		}
	}
	for _, cycle := range cycles(p.Stage) {
		broken = append(broken, fmt.Sprintf("the stages %s wait for each other: `after:` forms a cycle (D-PIPELINE-5)", strings.Join(cycle, " -> ")))
	}
	return broken, nil
}

// hasParameter reports whether the pipeline needs or uses the parameter. Core gives `need:` and `use:`
// their shape, so here they are open values.
func hasParameter(p params.Pipeline, name string) bool {
	for _, capabilities := range []map[string]any{p.Need, p.Use} {
		parameters, _ := capabilities["parameter"].(map[string]any)
		if _, ok := parameters[name]; ok {
			return true
		}
	}
	return false
}

// cycles names at least one cycle if `after:` forms any, as the stages on it with the first one again at the
// end. It follows each `after:` once, so of two cycles that share a stage it may name one.
func cycles(stages map[string]params.StageFields) [][]string {
	var found [][]string
	done := map[string]bool{}
	var follow func(name string, way []string)
	follow = func(name string, way []string) {
		if at := slices.Index(way, name); at >= 0 {
			found = append(found, append(slices.Clone(way[at:]), name))
			return
		}
		if done[name] {
			return
		}
		for _, before := range stages[name].After {
			follow(string(before), append(way, name))
		}
		done[name] = true
	}
	for _, name := range slices.Sorted(maps.Keys(stages)) {
		follow(name, nil)
	}
	return found
}
