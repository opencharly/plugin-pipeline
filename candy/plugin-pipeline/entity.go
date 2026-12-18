package pluginpipeline

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/opencharly/plugin-pipeline/candy/plugin-pipeline/params"
	"github.com/opencharly/plugin-pipeline/candy/plugin-pipeline/workflowkit"
	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/spec"
)

// kindWord is the one kind word this plugin serves.
const kindWord = "pipeline"

// loadEntity reads the named pipeline through the host's `project` row (D-PROTO-13): core owns
// loading the project, so the plugin never walks its files. The row answers the node's resolved
// value, which decodeValue validates with the gate every reader shares.
func loadEntity(ctx context.Context, name string, ex *sdk.Executor) (params.Pipeline, error) {
	if ex == nil {
		return params.Pipeline{}, fmt.Errorf("pipeline %q: no host executor — a pipeline is read through the host project row; run it through charly, not the plugin binary directly", name)
	}
	resolved, err := ex.Project(ctx, name)
	if err != nil {
		return params.Pipeline{}, fmt.Errorf("pipeline %q: project row: %w", name, err)
	}
	if string(resolved.Kind) != kindWord {
		return params.Pipeline{}, fmt.Errorf("pipeline %q is a %q node, not a pipeline", name, resolved.Kind)
	}
	return decodeValue(name, resolved.Value)
}

// decodeBody decodes a pipeline node's body or resolved value into params.Pipeline without
// judging it: the kind's `validate` row reports what is wrong with a body, so it must be able to
// read one that is.
func decodeBody(name string, value spec.Opaque) (params.Pipeline, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return params.Pipeline{}, fmt.Errorf("pipeline %q: encode value: %w", name, err)
	}
	var p params.Pipeline
	if err := json.Unmarshal(raw, &p); err != nil {
		return params.Pipeline{}, fmt.Errorf("pipeline %q: decode value: %w", name, err)
	}
	return p, nil
}

// decodeValue decodes a pipeline value and validates it with workflowkit, the one gate for a
// stage graph; the command surface runs only what passes it.
func decodeValue(name string, value spec.Opaque) (params.Pipeline, error) {
	p, err := decodeBody(name, value)
	if err != nil {
		return params.Pipeline{}, err
	}
	if err := workflowkit.ValidatePipeline(&p); err != nil {
		return params.Pipeline{}, fmt.Errorf("pipeline %q: %w", name, err)
	}
	return p, nil
}
