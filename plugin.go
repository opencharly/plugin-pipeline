// Package pluginpipeline is the pipeline plugin: the one workflow kind and its command
// (D-FLOW-1). It serves `kind:pipeline` — the node body, resolved and validated — and
// `subcommand:pipeline`, the `charly pipeline run|resume|schedule` command surface. The same server
// is served as a process by cmd/serve.
package pluginpipeline

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/opencharly/plugin-pipeline/workflowkit"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/storekit"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// NewMeta is what the plugin says about itself: its module and the methods of its two keys
// (D-PROTO-5, D-PLUG-1). Its schemas are the CUE module in schema/, which core reads as data.
func NewMeta() *sdk.Meta {
	d := spec.DescribeOutput{Module: "github.com/opencharly/plugin-pipeline"}
	d.Method.Kind = map[string][]spec.Word{kindWord: {"resolve", "validate"}}
	d.Method.Subcommand = map[string][]spec.Word{kindWord: {"run"}}
	return sdk.NewMeta(d)
}

// server serves the rows of the roles this plugin provides. sdk.Meta answers `describe` and embeds
// pb.UnimplementedCharlyServer, so every row the plugin does not serve refuses loudly.
type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the one constructor cmd/serve passes to sdk.Main.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// Resolve answers the `resolve` method of kind:pipeline: the node's resolved value and the digest of
// exactly the bytes that travel. The value is the body as core sends it, validated against #Pipeline
// with its defaults applied (D-DEF-3), so nothing is added to it or dropped from it.
func (server) Resolve(_ context.Context, in *pb.ResolveInput) (*pb.ResolveOutput, error) {
	node, err := decodeInput[spec.NodeInput]("#NodeInput", in.GetResolve())
	if err != nil {
		return nil, err
	}
	value, err := json.Marshal(node.Body)
	if err != nil {
		return nil, callerror.Answer(err)
	}
	digest, err := storekit.DigestOf(value)
	if err != nil {
		return nil, callerror.Answer(err)
	}
	out, err := json.Marshal(spec.ResolveOutput{Value: node.Body, Digest: spec.Digest(digest)})
	if err != nil {
		return nil, callerror.Answer(err)
	}
	return &pb.ResolveOutput{Resolve: out}, nil
}

// Validate answers the `validate` row: the stage-graph rules the schema cannot express, reported
// as diagnostics so the host shows every one of them rather than the first.
func (server) Validate(_ context.Context, in *pb.ValidateInput) (*pb.ValidateOutput, error) {
	node, err := decodeInput[spec.ValidateInput]("#ValidateInput", in.GetValidate())
	if err != nil {
		return nil, err
	}
	p, err := decodeBody(string(node.Identity), node.Body)
	if err != nil {
		return nil, &callerror.Error{Said: spec.Error{Code: "invalid", Message: spec.Text(err.Error()), Identity: node.Identity}}
	}
	var diags []spec.Diagnostic
	if verr := workflowkit.ValidatePipeline(&p); verr != nil {
		diags = append(diags, spec.Diagnostic{Severity: "error", Message: verr.Error()})
	}
	reply, err := json.Marshal(struct {
		Diagnostic []spec.Diagnostic `json:"diagnostic"`
	}{Diagnostic: diags})
	if err != nil {
		return nil, callerror.Answer(err)
	}
	return &pb.ValidateOutput{Validate: reply}, nil
}

// decodeInput decodes what a kind method receives and holds it to the definition spec gives that
// method's input (D-PROTO-6). An input that is none fails the call as `invalid` (D-PROTO-7).
func decodeInput[T spec.NodeInput | spec.ValidateInput](definition string, raw []byte) (T, error) {
	var in T
	if err := json.Unmarshal(raw, &in); err != nil {
		return in, callerror.Errorf("invalid", "%s: %s", definition, err)
	}
	if err := sdk.ValidateGenerated(definition, in); err != nil {
		return in, callerror.Errorf("invalid", "%s", err)
	}
	return in, nil
}

// Run answers the `run` row of subcommand:pipeline. sdk reads the call and streams the output and the
// exit status (D-PROTO-10); a command that knows its exit status carries it in an *ExitCodeError.
func (server) Run(stream pb.Charly_RunServer) error {
	return sdk.ServeCommand(stream, kindWord, func(ctx context.Context, c sdk.Command) error {
		ex, err := sdk.ExecutorForInvoke(ctx, "")
		if err != nil {
			return fmt.Errorf("pipeline: host executor: %w", err)
		}
		code, err := runCLI(ctx, c.Args, ex)
		if code != 0 {
			return &sdk.ExitCodeError{Code: code, Err: err}
		}
		return err
	})
}
