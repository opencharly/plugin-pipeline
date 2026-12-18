package pluginpipeline

// schema_test.go — the served-schema contract of this plugin, proved at the two boundaries the
// contract has. `charly box validate` checks the manifest and does not compile the served schema,
// so it stays green over a dangling definition or an unresolvable import, and `go test` of the
// server exercises the rows, never the schema. This file composes the schema the way each half of
// the contract composes it and judges the same authored documents through both:
//
//   - the SERVE side — `schemacompose.ServedSchema` over the embedded `schema/`, the call the
//     plugin makes when it advertises its capabilities;
//   - the HOST side — the `schema_cue` body that travelled over Describe, composed by
//     `schemacompose.ServedText`, the call charly's load gate makes on that same text.

import (
	"context"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/schemacompose"
)

// servedUnit composes the plugin's embedded schema the way the serve side does.
func servedUnit(t *testing.T) cue.Value {
	t.Helper()
	v, err := schemacompose.ServedSchema(nil, schemaFS, "schema")
	if err != nil {
		t.Fatalf("the serve side cannot compose candy/plugin-pipeline/schema: %v", err)
	}
	return v
}

// hostUnit composes the schema body the host receives over Describe the way the host does.
func hostUnit(t *testing.T) cue.Value {
	t.Helper()
	caps, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	body := caps.GetSchemaCue()
	if strings.TrimSpace(body) == "" {
		t.Fatal("the plugin advertises an EMPTY schema_cue")
	}
	v, err := schemacompose.ServedText(nil, body)
	if err != nil {
		t.Fatalf("the host side cannot compose the served schema_cue: %v", err)
	}
	return v
}

// TestServedSchemaBothSidesAgree judges the same documents through both compositions: every
// verdict must match, and the kind's gate def must exist on both.
func TestServedSchemaBothSidesAgree(t *testing.T) {
	serve, host := servedUnit(t), hostUnit(t)
	for _, side := range []struct {
		name string
		unit cue.Value
	}{{"serve", serve}, {"host", host}} {
		if err := side.unit.LookupPath(cue.ParsePath("#PipelineValue")).Err(); err != nil {
			t.Fatalf("%s side has no #PipelineValue: %v", side.name, err)
		}
	}
	stage := `stage: {s: {step: {step: [{run: "x", command: "true"}]}}}`
	for _, doc := range []string{
		`{description: "d", ` + stage + `}`,
		`{description: "d", schedule: {cron: "0 3 * * *"}, ` + stage + `}`,
		`{description: "d", need: {parameter: {tag: {description: "t"}}}, ` + stage + `}`,
		`{description: "d", engine: "lobster", ` + stage + `}`,
		`{description: "d"}`,
		`{` + stage + `}`,
	} {
		got := map[string]string{}
		for _, side := range []struct {
			name string
			unit cue.Value
		}{{"serve", serve}, {"host", host}} {
			def := side.unit.LookupPath(cue.ParsePath("#PipelineValue"))
			err := def.Unify(cuecontext.New().CompileString(doc)).Validate(cue.Concrete(false), cue.Final())
			got[side.name] = "accepted"
			if err != nil {
				got[side.name] = "rejected"
			}
		}
		if got["serve"] != got["host"] {
			t.Errorf("the two sides disagree on %s: serve=%s host=%s", doc, got["serve"], got["host"])
		}
	}
}
