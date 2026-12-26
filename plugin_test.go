package pluginpipeline

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// TestTheRepositoryStatesWhatThePluginAnswers: core starts the plugin only when charly.yml names the
// module and the words that the running plugin describes (D-PROTO-5).
func TestTheRepositoryStatesWhatThePluginAnswers(t *testing.T) {
	plugintest.Repository(t, plugintest.Start(t, "./cmd/serve", nil))
}

// body reads a node's body from its JSON.
func body(t *testing.T, text string) (b spec.Opaque) {
	t.Helper()
	if err := json.Unmarshal([]byte(text), &b); err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	return b
}

// TestResolveAnswersTheBody: the value of a pipeline is its body, with a digest of its own.
func TestResolveAnswersTheBody(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	digests := map[spec.Digest]bool{}
	for _, text := range []string{
		`{"description":"d","stage":{"build":{"step":[{"run":"x","command":"true"}]}}}`,
		`{"description":"d","stage":{"build":{"pipeline":"other","concurrency":2}}}`,
	} {
		out, failed := plugintest.Resolve(t.Context(), t, plugin, "pipeline", spec.NodeInput{Identity: "p", Body: body(t, text)})
		if failed != "" || !reflect.DeepEqual(out.Value, body(t, text)) {
			t.Errorf("%s: value %v, failed %q", text, out.Value, failed)
		}
		digests[out.Digest] = true
	}
	if len(digests) != 2 {
		t.Errorf("two pipelines have the digests %v", digests)
	}
	if _, failed := plugintest.Resolve(t.Context(), t, plugin, "pipeline", spec.NodeInput{Identity: "p", Body: body(t, `{"stage":"none"}`)}); failed == "" {
		t.Error("a body that is no pipeline has a value")
	}
}

// TestValidateNamesEachBrokenRule: D-FLOW-1's rules over the whole pipeline. Each case says what a
// diagnostic must name, in order, and no more than that is reported.
func TestValidateNamesEachBrokenRule(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	const need, use = `"need":{"parameter":{"bed":{"description":"d"}}},`, `"use":{"parameter":{"bed":{"default":"web"}}},`
	lane, when := `"a":{"pipeline":"p","lane":{"over":"bed"}}`, `"a":{"pipeline":"p","when":{"bed":{"equals":"web"}}}`
	for _, c := range []struct {
		name, fields, stage string
		want                []string
	}{
		{"no stage", ``, ``, nil},
		{"an order", ``, `"a":{"pipeline":"p"},"b":{"pipeline":"p","after":["a"]},"c":{"pipeline":"p","after":["a","b"]}`, nil},
		{"after no stage", ``, `"a":{"pipeline":"p","after":["ghost"]}`, []string{"stage \"a\": `after:` names \"ghost\""}},
		{"after itself", ``, `"a":{"pipeline":"p","after":["a"]}`, []string{"a -> a"}},
		{"a cycle", ``, `"a":{"pipeline":"p","after":["b"]},"b":{"pipeline":"p","after":["c"]},"c":{"pipeline":"p","after":["a"]},"d":{"pipeline":"p","after":["a"]}`, []string{"a -> b -> c -> a"}},
		{"a cycle that a stage leads into", ``, `"a":{"pipeline":"p","after":["b"]},"b":{"pipeline":"p","after":["c"]},"c":{"pipeline":"p","after":["b"]}`, []string{"the stages b -> c -> b wait"}},
		{"two cycles", ``, `"a":{"pipeline":"p","after":["b"]},"b":{"pipeline":"p","after":["a"]},"c":{"pipeline":"p","after":["c"]}`, []string{"a -> b -> a", "c -> c"}},
		{"two cycles through one stage", ``, `"a":{"pipeline":"p","after":["b","c"]},"b":{"pipeline":"p","after":["a"]},"c":{"pipeline":"p","after":["b"]}`, []string{"a -> b -> a"}},
		{"two broken stages", ``, `"b":{"pipeline":"p","after":["y"]},"a":{"pipeline":"p","after":["x"]}`, []string{`stage "a": `, `stage "b": `}},
		{"a lane over a need", need, lane, nil},
		{"a lane over a use", use, lane, nil},
		{"a lane over nothing", ``, lane, []string{"stage \"a\": `lane:` names \"bed\""}},
		{"a lane over an env need", `"need":{"env":{"bed":{}}},`, lane, []string{"`lane:` names \"bed\""}},
		{"a condition on a need", need, when, nil},
		{"a condition on a use", use, when, nil},
		{"a condition on nothing", ``, when, []string{"stage \"a\": `when:` names \"bed\""}},
		{"every problem", ``, `"a":{"pipeline":"p","after":["ghost"],"lane":{"over":"x"},"when":{"y":{"equals":"1"},"z":{"equals":"1"}}}`,
			[]string{`"ghost"`, `"x"`, `"y"`, `"z"`}},
	} {
		node := spec.ValidateInput{Identity: "p", Body: body(t, `{"description":"d",`+c.fields+`"stage":{`+c.stage+`}}`)}
		diagnostics, failed := plugintest.Validate(t.Context(), t, plugin, "pipeline", node)
		if failed != "" || len(diagnostics) != len(c.want) {
			t.Errorf("%s: %v, failed %q, want one for each of %q", c.name, diagnostics, failed, c.want)
			continue
		}
		for i, want := range c.want {
			if !strings.Contains(diagnostics[i].Message, want) {
				t.Errorf("%s: %q does not name %s", c.name, diagnostics[i].Message, want)
			}
		}
	}
}

// project is core's side of a command: it has the pipeline `nightly` and the box `web`.
type project struct {
	pb.UnimplementedCharlyServer
}

func (project) Project(_ context.Context, in *pb.ProjectInput) (*pb.ProjectOutput, error) {
	var asked struct{ Identity string }
	if err := json.Unmarshal(in.GetProject(), &asked); err != nil {
		return nil, err
	}
	kind, ok := map[string]spec.Word{"nightly": "pipeline", "web": "box"}[asked.Identity]
	if !ok {
		return nil, callerror.Errorf("not_found", "no node %s", asked.Identity)
	}
	reply, err := json.Marshal(spec.Resolved{Kind: kind, Digest: spec.Digest("sha256:" + strings.Repeat("0", 64)), Value: spec.Opaque{}})
	return &pb.ProjectOutput{Project: reply}, err
}

// command runs `charly pipeline` with these arguments, as core does.
func command(t *testing.T, plugin pb.CharlyClient, root string, args []string) (stdout, stderr string, exit int) {
	t.Helper()
	stream, err := plugin.Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	config := map[string]any{"config": map[string]any{"args": args}, "directory": "/work"}
	if root != "" {
		config["repo_root"] = root
	}
	input, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	id := strings.Repeat("a", 32)
	header := `{"call_id":"` + id + `","key":"subcommand:pipeline","project":"sha256:` + strings.Repeat("b", 64) + `","deadline":"1m"}`
	if err := stream.Send(&pb.TerminalFrame{HeaderJson: []byte(header), CallId: id, InputJson: input}); err != nil {
		t.Fatal(err)
	}
	exit = -1
	said := map[string]string{}
	for {
		frame, err := stream.Recv()
		if err == io.EOF {
			return said["stdout"], said["stderr"], exit
		}
		if err != nil {
			t.Fatal(err)
		}
		var message struct {
			Chunk struct{ Stream, Data string }
			Exit  *struct {
				Status int `json:"exit_status"`
			}
		}
		if err := json.Unmarshal(frame.GetStreamJson(), &message); err != nil {
			t.Fatal(err)
		}
		data, err := base64.StdEncoding.DecodeString(message.Chunk.Data)
		if err != nil {
			t.Fatal(err)
		}
		said[message.Chunk.Stream] += string(data)
		if message.Exit != nil {
			exit = message.Exit.Status
		}
	}
}

// TestTheCommandRefuses: a command line is read in full before anything else, a pipeline is one of the
// project, and an operation that cannot run ends with a failure that says so.
func TestTheCommandRefuses(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", project{})
	const missing = "the stage runner is not implemented"
	for line, want := range map[string]string{
		"run nightly": missing,
		"run nightly --parameter tag=v1;v2 --parameter bed=a=b": missing,
		"resume nightly --response yes":                         missing,
		"resume nightly --ask confirm --refuse":                 missing,
		"resume nightly --cancel":                               missing,
		"resume nightly --response=":                            missing,
		"schedule apply nightly":                                missing,
		"schedule remove nightly":                               missing,
		"schedule run-now nightly":                              missing,
		"schedule list":                                         missing,
		"schedule list --format json":                           missing,

		"run web":                                "web is a box, not a pipeline",
		"run ghost":                              "no node ghost",
		"":                                       "expected one of",
		"stop nightly":                           "unexpected argument stop",
		"run":                                    `expected "<name>"`,
		"run nightly weekly":                     "unexpected argument weekly",
		"run nightly --parameter tag":            "--parameter",
		"run nightly --force":                    "unknown flag --force",
		"resume nightly":                         "missing flags: --response",
		"resume nightly --refuse=false":          "no answer",
		"resume nightly --cancel=false":          "no answer",
		"resume nightly --refuse --cancel":       "can't be used together",
		"resume nightly --response yes --refuse": "can't be used together",
		"schedule pause nightly":                 "unexpected argument pause",
		"schedule apply":                         `expected "<name>"`,
		"run nightly --format xml":               `--format must be one of "text","json"`,
		"schedule list nightly":                  "unexpected argument nightly",
	} {
		stdout, stderr, exit := command(t, plugin, "/work", strings.Fields(line))
		if exit != 1 || stdout != "" || !strings.Contains(stderr, want) {
			t.Errorf("%q: exit %d, stdout %q, stderr %q, want exit 1 and %q", line, exit, stdout, stderr, want)
		}
	}
	if _, stderr, exit := command(t, plugin, "", []string{"run", "nightly"}); exit != 1 || !strings.Contains(stderr, "no project in /work") {
		t.Errorf("outside a project: exit %d, stderr %q", exit, stderr)
	}
	if stdout, _, exit := command(t, plugin, "/work", []string{"resume", "--help"}); exit != 0 || !strings.Contains(stdout, "--response=TEXT") {
		t.Errorf("help: exit %d, stdout %q", exit, stdout)
	}
}
