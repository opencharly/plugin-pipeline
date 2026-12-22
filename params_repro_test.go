package pluginpipeline

// params_repro_test.go — the Go types are the schema's: the generated file is current, and the one
// hand-written type, params.Stage, has the arms of #StageAlt.

import (
	"bytes"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"cuelang.org/go/cue"

	"github.com/opencharly/plugin-pipeline/params"
	"github.com/opencharly/spec/schemaparams"
)

func TestGeneratedParamsAreCurrentAndReproducible(t *testing.T) {
	committed, err := os.ReadFile("params/cue_types_gen.go")
	if err != nil {
		t.Fatalf("reading the committed params: %v", err)
	}
	first, err := schemaparams.Generate("schema", "params")
	if err != nil {
		t.Fatalf("regenerating params from schema/: %v", err)
	}
	if !bytes.Equal(first, committed) {
		t.Fatalf("params/cue_types_gen.go is STALE: regenerate it with `charly candy params plugin-pipeline` (schema/pipeline.cue is the source; the file is generated, never hand-edited)")
	}
	second, err := schemaparams.Generate("schema", "params")
	if err != nil {
		t.Fatalf("second regeneration: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("the schema→params pipeline is NOT reproducible: two runs of spec/schemaparams.Generate differ")
	}
}

// TestStageHasTheArmsOfTheSchema: the generator renders the #Stage union as an untyped map, so its Go
// type is written by hand. An arm of #StageAlt it lacks would be dropped when a pipeline is decoded.
func TestStageHasTheArmsOfTheSchema(t *testing.T) {
	arms, err := servedUnit(t).LookupPath(cue.ParsePath("#StageAlt")).Fields()
	if err != nil {
		t.Fatal(err)
	}
	var want, got []string
	for arms.Next() {
		want = append(want, arms.Selector().Unquoted())
	}
	stage := reflect.TypeFor[params.Stage]()
	for i := range stage.NumField() {
		if f := stage.Field(i); !f.Anonymous {
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			got = append(got, name)
		}
	}
	slices.Sort(want)
	slices.Sort(got)
	if len(want) == 0 || !slices.Equal(got, want) {
		t.Fatalf("params.Stage has the arms %v, #StageAlt has %v", got, want)
	}
}
