package main_test

// main_test.go — the plugin as a process of its own, started as core starts it.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const graph = `{"description":"d","stage":{"build":{"step":[{"run":"x","command":"true"}]}}}`

// TestAStartedPluginAnswersItsMethods: the process names its module and methods, and its `validate`
// method answers a diagnostic for a stage graph the schema admits and the plugin refuses.
func TestAStartedPluginAnswersItsMethods(t *testing.T) {
	plugin := plugintest.Start(t, ".", nil)
	described, err := plugin.Describe(t.Context(), &pb.Empty{})
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	const want = `{"module":"github.com/opencharly/plugin-pipeline","method":{"kind":{"pipeline":["resolve","validate"]},"subcommand":{"pipeline":["run"]}}}`
	if got := string(described.GetDescribe()); got != want {
		t.Fatalf("describe answered %s, want %s", got, want)
	}
	const node = `{"identity":"p","body":{"description":"d","stage":{"a":{"after":["gone"],"step":[{"run":"x","command":"true"}]}}},"reference":{},"repo_root":"/project","node":{},"stack":{}}`
	validated, err := plugin.Validate(t.Context(), &pb.ValidateInput{Validate: []byte(node)})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if got := string(validated.GetValidate()); !strings.Contains(got, "gone") {
		t.Fatalf("validate answered %s, want a diagnostic naming the unknown stage", got)
	}
}

// TestAFailedCallEndsWithItsError: over the wire a request the plugin cannot take is an #Error with its code,
// and one about a node names it (D-PROTO-7).
func TestAFailedCallEndsWithItsError(t *testing.T) {
	plugin := plugintest.Start(t, ".", nil)
	for name, c := range map[string]struct{ input, identity string }{
		"no input":             {``, ""},
		"an incomplete one":    {`{"identity":"p","body":{}}`, ""},
		"a body it can't read": {`{"identity":"p","body":{"stage":"none"},"reference":{},"repo_root":"/project","node":{},"stack":{}}`, "p"},
	} {
		_, err := plugin.Validate(t.Context(), &pb.ValidateInput{Validate: []byte(c.input)})
		var said *callerror.Error
		if !errors.As(callerror.Received(err, nil), &said) || said.Said.Code != "invalid" || string(said.Said.Identity) != c.identity {
			t.Errorf("%s: %v, want the code invalid and the identity %q", name, err, c.identity)
		}
	}
	if _, err := plugin.Resolve(t.Context(), &pb.ResolveInput{}); status.Code(err) != codes.InvalidArgument {
		t.Errorf("resolve of no input: %v, want invalid", err)
	}
}

// host is core's side of the test: it answers `project` with one pipeline and records what was asked.
type host struct {
	pb.UnimplementedCharlyServer
	asked chan string
}

func (h host) Project(_ context.Context, in *pb.ProjectInput) (*pb.ProjectOutput, error) {
	h.asked <- string(in.GetProject())
	var value spec.Opaque
	if err := json.Unmarshal([]byte(graph), &value); err != nil {
		return nil, err
	}
	reply, err := json.Marshal(spec.Resolved{Kind: "pipeline", Digest: spec.Digest("sha256:" + strings.Repeat("0", 64)), Value: value})
	return &pb.ProjectOutput{Project: reply}, err
}

// TestRunReadsThePipelineFromCore: `charly pipeline run nightly` asks core for the node and gets as far
// as the stage runner, which refuses by name and never reports success.
func TestRunReadsThePipelineFromCore(t *testing.T) {
	core := host{asked: make(chan string, 1)}
	stream, err := plugintest.Start(t, ".", core).Run(t.Context())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	id := strings.Repeat("a", 32)
	header := `{"call_id":"` + id + `","key":"subcommand:pipeline","project":"sha256:` + strings.Repeat("b", 64) + `","deadline":"1m"}`
	if err := stream.Send(&pb.TerminalFrame{HeaderJson: []byte(header), CallId: id, InputJson: []byte(`{"config":{"args":["run","nightly"]},"directory":"/work"}`)}); err != nil {
		t.Fatalf("send: %v", err)
	}
	var stderr strings.Builder
	exit := -1
	for exit < 0 {
		frame, err := stream.Recv()
		if err != nil {
			t.Fatalf("receive: %v", err)
		}
		var arm struct {
			Chunk struct {
				Stream string `json:"stream"`
				Data   string `json:"data"`
			} `json:"chunk"`
			Exit *struct {
				Status int `json:"exit_status"`
			} `json:"exit"`
		}
		if err := json.Unmarshal(frame.GetStreamJson(), &arm); err != nil {
			t.Fatal(err)
		}
		if arm.Chunk.Stream == "stderr" {
			data, err := base64.StdEncoding.DecodeString(arm.Chunk.Data)
			if err != nil {
				t.Fatal(err)
			}
			stderr.Write(data)
		}
		if arm.Exit != nil {
			exit = arm.Exit.Status
		}
	}
	select {
	case got := <-core.asked:
		if !strings.Contains(got, `"nightly"`) {
			t.Errorf("the plugin asked core for %s, want the node nightly", got)
		}
	default:
		t.Error("the plugin never asked core for the pipeline")
	}
	if exit == 0 || !strings.Contains(stderr.String(), "the stage runner is not implemented") {
		t.Fatalf("exit %d, stderr %q: want a refusal naming the missing stage runner", exit, stderr.String())
	}
}
