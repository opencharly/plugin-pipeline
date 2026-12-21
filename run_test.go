package pluginpipeline

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"google.golang.org/grpc"
)

type fakeRunStream struct {
	grpc.ServerStream
	frames []*pb.TerminalFrame
	sent   []*pb.TerminalFrame
}

func (f *fakeRunStream) Context() context.Context { return context.Background() }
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

// TestRunStreamedRelaysOutputAndExit drives the real streaming path: a command's stdout and stderr
// become #Stream chunks and its exit status the last frame.
func TestRunStreamedRelaysOutputAndExit(t *testing.T) {
	stream := &fakeRunStream{}
	err := runStreamed(stream, "call", func() (int, error) {
		_, _ = fmt.Fprint(os.Stdout, "to stdout\n")
		_, _ = fmt.Fprint(os.Stderr, "to stderr\n")
		return 0, nil
	})
	if err != nil {
		t.Fatalf("runStreamed: %v", err)
	}
	stdout, stderr, exit := decodeSent(t, stream.sent)
	if stdout != "to stdout\n" || stderr != "to stderr\n" || exit != 0 {
		t.Fatalf("got stdout=%q stderr=%q exit=%d", stdout, stderr, exit)
	}
}

// TestRunStreamedReportsAFailureAsExitStatus: a command's error is written on stderr and never
// turns into a zero exit.
func TestRunStreamedReportsAFailureAsExitStatus(t *testing.T) {
	stream := &fakeRunStream{}
	if err := runStreamed(stream, "call", func() (int, error) { return 0, errors.New("boom") }); err != nil {
		t.Fatalf("runStreamed: %v", err)
	}
	_, stderr, exit := decodeSent(t, stream.sent)
	if exit != 1 || !strings.Contains(stderr, "boom") {
		t.Fatalf("exit=%d stderr=%q, want exit 1 carrying the error", exit, stderr)
	}

	stream = &fakeRunStream{}
	err := runStreamed(stream, "call", func() (int, error) { return 0, &sdk.ExitCodeError{Code: 7, Err: errors.New("seven")} })
	if err != nil {
		t.Fatalf("runStreamed: %v", err)
	}
	if _, _, exit := decodeSent(t, stream.sent); exit != 7 {
		t.Fatalf("exit = %d, want the command's own 7", exit)
	}
}

// TestRunRefusesWithoutAHost: the run row reads the pipeline through the host, so with no host
// socket it fails by name rather than starting a run it cannot resolve.
func TestRunRefusesWithoutAHost(t *testing.T) {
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
	input, err := json.Marshal(map[string]any{"config": map[string]any{"args": []string{"run", "nightly"}}})
	if err != nil {
		t.Fatal(err)
	}
	stream := &fakeRunStream{frames: []*pb.TerminalFrame{{HeaderJson: header, CallId: id, InputJson: input}}}
	err = (server{}).Run(stream)
	if err == nil || !strings.Contains(err.Error(), "host executor") {
		t.Fatalf("Run = %v, want an error naming the host executor", err)
	}
}
