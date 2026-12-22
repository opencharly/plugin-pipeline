package pluginpipeline

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// goodBody is a pipeline body that passes the stage-graph rules.
const goodBody = `{"description":"d","stage":{"build":{"step":[{"check":"build","command":"make"}]},` +
	`"verify":{"after":["build"],"step":[{"check":"verify","command":"make check"}]}}}`

func nodeInput(t *testing.T, name, body string) []byte {
	t.Helper()
	var b spec.Opaque
	if err := json.Unmarshal([]byte(body), &b); err != nil {
		t.Fatalf("body: %v", err)
	}
	raw, err := json.Marshal(spec.NodeInput{Identity: spec.Ref(name), Body: b, Reference: map[string]spec.Resolved{}})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestDescribeNamesTheModuleAndTheMethods: the reply is the module and the methods of the two keys
// of the one word, and nothing else (D-PROTO-5).
func TestDescribeNamesTheModuleAndTheMethods(t *testing.T) {
	reply, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	const want = `{"module":"github.com/opencharly/plugin-pipeline","method":{"kind":{"pipeline":["resolve","validate"]},"subcommand":{"pipeline":["run"]}}}`
	var got, expected any
	if err := json.Unmarshal(reply.GetDescribe(), &got); err != nil {
		t.Fatalf("decode the reply: %v", err)
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("describe = %s, want %s", reply.GetDescribe(), want)
	}
}

// TestResolveReturnsTheBodyAndItsDigest: the resolved value carries the body as the schema knows
// it, and the digest is the same for the same body and differs for a different one.
func TestResolveReturnsTheBodyAndItsDigest(t *testing.T) {
	resolve := func(body string) spec.ResolveOutput {
		t.Helper()
		out, err := (server{}).Resolve(context.Background(), &pb.ResolveInput{Resolve: nodeInput(t, "nightly", body)})
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		var reply spec.ResolveOutput
		if err := json.Unmarshal(out.GetResolve(), &reply); err != nil {
			t.Fatalf("decode reply: %v", err)
		}
		return reply
	}
	a, b := resolve(goodBody), resolve(goodBody)
	if a.Digest == "" || a.Digest != b.Digest {
		t.Fatalf("digest %q and %q must be equal and non-empty for one body", a.Digest, b.Digest)
	}
	other := resolve(`{"description":"other","stage":{"x":{"step":[{"check":"x","command":"true"}]}}}`)
	if other.Digest == a.Digest {
		t.Fatal("two different bodies produced one digest")
	}
	raw, err := json.Marshal(a.Value)
	if err != nil {
		t.Fatal(err)
	}
	var got, want any
	if json.Unmarshal(raw, &got) != nil || json.Unmarshal([]byte(goodBody), &want) != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("the resolved value is not the body: %s", raw)
	}
	if err := pipelineValueUnify(t, servedUnit(t), "#Pipeline", string(raw)); err != nil {
		t.Fatalf("the schema refuses the resolved value: %v", err)
	}
}

// TestValidateReportsEveryStageGraphRule: the validate row answers diagnostics, none for a good
// body and a named one for each rule the schema cannot express.
func TestValidateReportsEveryStageGraphRule(t *testing.T) {
	validate := func(body string) []spec.Diagnostic {
		t.Helper()
		var b spec.Opaque
		if err := json.Unmarshal([]byte(body), &b); err != nil {
			t.Fatalf("body: %v", err)
		}
		input, err := json.Marshal(spec.ValidateInput{Identity: "p", Body: b, Repo_root: "/project",
			Reference: map[string]spec.Ref{"release": "shop.release"},
			Node:      map[string]spec.KindNode{"shop.release": {Identity: "release", Kind: "pipeline", Body: b, Reference: map[string]spec.Ref{}}},
			Stack:     map[string][]spec.Ref{"web": {"nginx"}}})
		if err != nil {
			t.Fatal(err)
		}
		out, err := (server{}).Validate(context.Background(), &pb.ValidateInput{Validate: input})
		if err != nil {
			t.Fatalf("Validate: %v", err)
		}
		var reply struct {
			Diagnostic []spec.Diagnostic `json:"diagnostic"`
		}
		if err := json.Unmarshal(out.GetValidate(), &reply); err != nil {
			t.Fatalf("decode reply: %v", err)
		}
		return reply.Diagnostic
	}
	const calls = `{"description":"d","stage":{"release":{"pipeline":"release"}}}`
	for _, body := range []string{goodBody, calls} {
		if d := validate(body); len(d) != 0 {
			t.Fatalf("a valid pipeline drew diagnostics: %v", d)
		}
	}
	for name, tc := range map[string]struct{ body, want string }{
		"an after naming no stage": {`{"description":"d","stage":{"a":{"after":["ghost"],"step":[{"check":"a","command":"true"}]}}}`, `"ghost"`},
		"a cycle":                  {`{"description":"d","stage":{"a":{"after":["b"],"step":[{"check":"a","command":"true"}]},"b":{"after":["a"],"step":[{"check":"b","command":"true"}]}}}`, "cycle"},
		"a lane over no parameter": {`{"description":"d","stage":{"a":{"lane":{"over":"beds"},"step":[{"check":"a","command":"true"}]}}}`, `"beds"`},
	} {
		d := validate(tc.body)
		if len(d) == 0 || !strings.Contains(d[0].Message, tc.want) {
			t.Errorf("%s: diagnostics %v, want one naming %q", name, d, tc.want)
		}
	}
}

// TestRunCLIUsage: a malformed command line is a usage error (exit 2) naming what was expected,
// and it is refused before any host row is asked for.
func TestRunCLIUsage(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		want string
	}{
		"no command":               {nil, "need run|resume|schedule"},
		"an unknown command":       {[]string{"validate", "x"}, "unknown command"},
		"run without a name":       {[]string{"run"}, "pipeline run <name>"},
		"run with a bad args json": {[]string{"run", "x", "--args-json", "[1]"}, "want a JSON object"},
		"resume with a bad answer": {[]string{"resume", "x", "--approve", "maybe"}, "accepted values are yes, no"},
		"schedule without an op":   {[]string{"schedule"}, "pipeline schedule <apply"},
		"schedule unknown op":      {[]string{"schedule", "pause", "x"}, "unknown operation"},
		"schedule apply no name":   {[]string{"schedule", "apply"}, "pipeline schedule apply <name>"},
	} {
		code, err := runCLI(context.Background(), tc.args, nil)
		if code != 2 || err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got (%d, %v), want exit 2 naming %q", name, code, err, tc.want)
		}
	}
}

// TestPipelineIsReadThroughTheHost: without a host executor the command refuses by name, never
// reading project files itself.
func TestPipelineIsReadThroughTheHost(t *testing.T) {
	code, err := runCLI(context.Background(), []string{"run", "nightly"}, nil)
	if code != 1 || err == nil || !strings.Contains(err.Error(), "no host executor") {
		t.Fatalf("got (%d, %v), want exit 1 naming the missing host executor", code, err)
	}
}

// TestTheRunnerSeamRefusesUntilItIsWired: every seam answers a refusal, never a success, so a
// pipeline that did not run is never reported as one.
func TestTheRunnerSeamRefusesUntilItIsWired(t *testing.T) {
	ctx := context.Background()
	for name, run := range map[string]func() (int, error){
		"run":      func() (int, error) { return runPipeline(ctx, nil, runRequest{Name: "x"}) },
		"resume":   func() (int, error) { return resumePipeline(ctx, nil, resumeRequest{Name: "x"}) },
		"schedule": func() (int, error) { return schedulePipeline(ctx, nil, scheduleRequest{Op: "apply", Name: "x"}) },
	} {
		code, err := run()
		if code == 0 || !errors.Is(err, errNoRunner) {
			t.Errorf("%s: got (%d, %v), want a non-zero exit wrapping errNoRunner", name, code, err)
		}
	}
}
