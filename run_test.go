package pluginpipeline

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"google.golang.org/grpc"
)

type fakeRunStream struct {
	grpc.ServerStream
	ctx    context.Context
	frames []*pb.TerminalFrame
	sent   []*pb.TerminalFrame
}

func (f *fakeRunStream) Context() context.Context { return f.ctx }
func (f *fakeRunStream) Send(frame *pb.TerminalFrame) error {
	f.sent = append(f.sent, frame)
	return nil
}
func (f *fakeRunStream) Recv() (*pb.TerminalFrame, error) {
	if len(f.frames) == 0 {
		return nil, io.EOF
	}
	frame := f.frames[0]
	f.frames = f.frames[1:]
	return frame, nil
}

// decodeSent splits the frames a run sent into its stdout, its stderr and its exit status.
func decodeSent(t *testing.T, sent []*pb.TerminalFrame) (stdout, stderr string, exit int) {
	t.Helper()
	exit = -1
	var out, errb strings.Builder
	for _, frame := range sent {
		var arm struct {
			Chunk *struct {
				Stream string `json:"stream"`
				Data   string `json:"data"`
			} `json:"chunk"`
			Exit *struct {
				Status int `json:"exit_status"`
			} `json:"exit"`
		}
		if err := json.Unmarshal(frame.GetStreamJson(), &arm); err != nil {
			t.Fatalf("decode frame: %v", err)
		}
		if arm.Chunk != nil {
			data, err := base64.StdEncoding.DecodeString(arm.Chunk.Data)
			if err != nil {
				t.Fatalf("decode chunk: %v", err)
			}
			if arm.Chunk.Stream == "stdout" {
				out.Write(data)
			} else {
				errb.Write(data)
			}
		}
		if arm.Exit != nil {
			exit = arm.Exit.Status
		}
	}
	return out.String(), errb.String(), exit
}

// runWith sends one first frame whose #RunInput carries config, and returns the frames the command
// sent. The host is the one ctx holds, if any.
func runWith(ctx context.Context, t *testing.T, config map[string]any) ([]*pb.TerminalFrame, error) {
	t.Helper()
	t.Setenv("CHARLY_HOST_SOCKET", "")
	id := strings.Repeat("a", 32)
	header, err := json.Marshal(map[string]any{
		"call_id":  id,
		"key":      "subcommand:pipeline",
		"project":  "sha256:" + strings.Repeat("b", 64),
		"deadline": "1m",
	})
	if err != nil {
		t.Fatal(err)
	}
	input, err := json.Marshal(map[string]any{"config": config, "directory": "/work"})
	if err != nil {
		t.Fatal(err)
	}
	stream := &fakeRunStream{ctx: ctx, frames: []*pb.TerminalFrame{{HeaderJson: header, CallId: id, InputJson: input}}}
	err = (server{}).Run(stream)
	return stream.sent, err
}

// TestRunFailsWithoutAHost: the command reads the pipeline through the host, so with no host it exits 1
// and names the host, rather than starting a run it cannot resolve.
func TestRunFailsWithoutAHost(t *testing.T) {
	sent, err := runWith(t.Context(), t, map[string]any{"args": []string{"run", "nightly"}})
	if err != nil {
		t.Fatal(err)
	}
	if stdout, stderr, exit := decodeSent(t, sent); exit != 1 || stdout != "" || !strings.Contains(stderr, "host executor") {
		t.Fatalf("exit=%d stdout=%q stderr=%q, want exit 1 naming the host executor", exit, stdout, stderr)
	}
}

// TestRunAnswersAUsageErrorWithItsExitStatus: a command line without a command, which core may send as
// null, exits 2 and says what is missing.
func TestRunAnswersAUsageErrorWithItsExitStatus(t *testing.T) {
	host := sdk.ContextWithExecutor(t.Context(), &sdk.Executor{})
	for _, args := range []any{nil, []string{}} {
		sent, err := runWith(host, t, map[string]any{"args": args})
		if err != nil {
			t.Fatal(err)
		}
		if _, stderr, exit := decodeSent(t, sent); exit != 2 || !strings.Contains(stderr, "need run|resume|schedule") {
			t.Errorf("args %v: exit=%d stderr=%q, want exit 2 naming the commands", args, exit, stderr)
		}
	}
}

// TestRunTakesTheArgumentsTheSchemaDefines: `config` is a #PipelineSubcommand, and the command runs for a
// value exactly when the schema the plugin ships accepts it.
func TestRunTakesTheArgumentsTheSchemaDefines(t *testing.T) {
	unit := servedUnit(t)
	for name, c := range map[string]struct {
		config map[string]any
		valid  bool
	}{
		"arguments":       {map[string]any{"args": []string{"run", "nightly"}}, true},
		"no argument":     {map[string]any{"args": []string{}}, true},
		"args is no list": {map[string]any{"args": "run nightly"}, false},
		"another field":   {map[string]any{"args": []string{"run"}, "flag": true}, false},
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := json.Marshal(c.config)
			if err != nil {
				t.Fatal(err)
			}
			if verdict := pipelineValueUnify(t, unit, "#PipelineSubcommand", string(raw)); (verdict == nil) != c.valid {
				t.Errorf("the schema says %v of %s, want valid=%v", verdict, raw, c.valid)
			}
			if _, err := runWith(t.Context(), t, c.config); (err == nil) != c.valid {
				t.Errorf("Run = %v for %s, want valid=%v", err, raw, c.valid)
			}
		})
	}
}
