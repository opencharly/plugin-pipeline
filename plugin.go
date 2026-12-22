// Package pluginpipeline is the pipeline plugin: the one workflow kind and its command
// (D-FLOW-1). It serves `kind:pipeline` — the node body, resolved and validated — and
// `subcommand:pipeline`, the `charly pipeline run|resume|schedule` command surface. The same server
// is served as a process by cmd/serve.
package pluginpipeline

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/opencharly/plugin-pipeline/params"
	"github.com/opencharly/plugin-pipeline/workflowkit"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/storekit"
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
	node, err := decodeInput[spec.NodeInput](in.GetResolve())
	if err != nil {
		return nil, err
	}
	value, err := json.Marshal(node.Body)
	if err != nil {
		return nil, fmt.Errorf("pipeline kind: marshal resolved value: %w", err)
	}
	digest, err := storekit.DigestOf(value)
	if err != nil {
		return nil, fmt.Errorf("pipeline kind: digest resolved value: %w", err)
	}
	out, err := json.Marshal(spec.ResolveOutput{Value: node.Body, Digest: spec.Digest(digest)})
	if err != nil {
		return nil, fmt.Errorf("pipeline kind: marshal reply: %w", err)
	}
	return &pb.ResolveOutput{Resolve: out}, nil
}

// Validate answers the `validate` row: the stage-graph rules the schema cannot express, reported
// as diagnostics so the host shows every one of them rather than the first.
func (server) Validate(_ context.Context, in *pb.ValidateInput) (*pb.ValidateOutput, error) {
	node, err := decodeInput[spec.ValidateInput](in.GetValidate())
	if err != nil {
		return nil, err
	}
	p, err := decodeBody(string(node.Identity), node.Body)
	if err != nil {
		return nil, err
	}
	var diags []spec.Diagnostic
	if verr := workflowkit.ValidatePipeline(&p); verr != nil {
		diags = append(diags, spec.Diagnostic{Severity: "error", Message: verr.Error()})
	}
	reply, err := json.Marshal(struct {
		Diagnostic []spec.Diagnostic `json:"diagnostic"`
	}{Diagnostic: diags})
	if err != nil {
		return nil, fmt.Errorf("pipeline kind: marshal reply: %w", err)
	}
	return &pb.ValidateOutput{Validate: reply}, nil
}

// decodeInput decodes what a kind method receives into the type spec gives that method's input.
func decodeInput[T spec.NodeInput | spec.ValidateInput](raw []byte) (T, error) {
	var in T
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &in); err != nil {
			return in, fmt.Errorf("pipeline kind: decode input: %w", err)
		}
	}
	return in, nil
}

// Run answers the `run` row for subcommand:pipeline: the first terminal frame carries
// `#RunInput`, whose `config` is a #PipelineSubcommand, the command runs with its stdout and stderr relayed
// as #Stream chunks, and the exit status streams back (D-PROTO-10).
func (server) Run(stream pb.Charly_RunServer) error {
	call, err := sdk.ReceiveTerminalCall(stream)
	if err != nil {
		return err
	}
	var runIn spec.RunInput
	if len(call.Input()) > 0 {
		if err := json.Unmarshal(call.Input(), &runIn); err != nil {
			return fmt.Errorf("pipeline: decode #RunInput: %w", err)
		}
	}
	cmd, err := decodeSubcommand(runIn.Config)
	if err != nil {
		return err
	}
	ctx := call.Context()
	ex, err := sdk.ExecutorForInvoke(ctx, "")
	if err != nil {
		return fmt.Errorf("pipeline: host executor: %w", err)
	}
	return runStreamed(stream, string(call.Header().CallID), func() (int, error) {
		return runCLI(ctx, cmd.Args, ex)
	})
}

// decodeSubcommand reads `#RunInput.config` as the #PipelineSubcommand it must be. A value that is
// none is refused by name, so it never runs as a command without arguments.
func decodeSubcommand(config map[string]any) (params.PipelineSubcommand, error) {
	var cmd params.PipelineSubcommand
	raw, err := json.Marshal(config)
	if err != nil {
		return cmd, fmt.Errorf("pipeline: marshal the arguments: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cmd); err != nil {
		return cmd, fmt.Errorf("pipeline: %s is no #PipelineSubcommand: %w", raw, err)
	}
	if cmd.Args == nil {
		return cmd, fmt.Errorf("pipeline: %s is no #PipelineSubcommand: it has no args", raw)
	}
	return cmd, nil
}

// runStreamed runs the command with its stdout and stderr relayed into the run stream and sends
// the exit status as the last frame. A command that returns an error reports it on stderr.
func runStreamed(stream pb.Charly_RunServer, callID string, run func() (int, error)) error {
	outR, outW, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("pipeline: stdout pipe: %w", err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		_ = outR.Close()
		_ = outW.Close()
		return fmt.Errorf("pipeline: stderr pipe: %w", err)
	}
	oldOut, oldErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = outW, errW
	// A gRPC stream's Send is not safe across goroutines, so every chunk the two relays and the
	// error path send goes through one lock.
	var sendMu sync.Mutex
	send := func(name string, data []byte) {
		sendMu.Lock()
		defer sendMu.Unlock()
		sendChunk(stream, callID, name, data)
	}
	var wg sync.WaitGroup
	relay := func(name string, r *os.File) {
		defer wg.Done()
		buf := make([]byte, 32*1024)
		for {
			n, rerr := r.Read(buf)
			if n > 0 {
				send(name, buf[:n])
			}
			if rerr != nil {
				return
			}
		}
	}
	wg.Add(2)
	go relay("stdout", outR)
	go relay("stderr", errR)

	code, runErr := run()
	os.Stdout, os.Stderr = oldOut, oldErr
	_ = outW.Close()
	_ = errW.Close()
	wg.Wait()
	_ = outR.Close()
	_ = errR.Close()

	if runErr != nil {
		var ee *sdk.ExitCodeError
		switch {
		case errors.As(runErr, &ee) && ee.Code != 0:
			code = ee.Code
		case code == 0:
			code = 1
		}
		send("stderr", []byte(runErr.Error()+"\n"))
	}
	arm, err := json.Marshal(map[string]any{"exit": map[string]any{"exit_status": code}})
	if err != nil {
		return fmt.Errorf("pipeline: encode exit frame: %w", err)
	}
	return stream.Send(&pb.TerminalFrame{StreamJson: arm, CallId: callID})
}

func sendChunk(stream pb.Charly_RunServer, callID, name string, data []byte) {
	arm, err := json.Marshal(map[string]any{"chunk": map[string]any{
		"stream": name,
		"data":   base64.StdEncoding.EncodeToString(data),
	}})
	if err != nil {
		return
	}
	_ = stream.Send(&pb.TerminalFrame{StreamJson: arm, CallId: callID})
}

// CLIMain is the direct command-mode entry (charly fork/execs the binary with the tokens after
// `charly pipeline`). A pipeline is read through the host's project row, so without a host the
// command refuses by name rather than reading project files itself.
func CLIMain(args []string) int {
	ctx := context.Background()
	ex, err := sdk.ExecutorForInvoke(ctx, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "pipeline: host executor: %v\n", err)
		return 1
	}
	code, runErr := runCLI(ctx, args, ex)
	if runErr != nil {
		fmt.Fprintln(os.Stderr, "pipeline: "+runErr.Error())
		if code == 0 {
			code = 1
		}
	}
	return code
}
