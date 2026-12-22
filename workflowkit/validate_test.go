package workflowkit

import (
	"strings"
	"testing"

	"github.com/opencharly/plugin-pipeline/params"
	"github.com/opencharly/spec/spec"
)

// validate_test.go — the stage gate. Every case is a document defect that must be named at
// LOAD, not discovered at 03:00 when the cron fires.

// validPipeline is the control every case starts from: it must validate clean, so a failure
// below is the case's mutation and not the fixture's noise.
func validPipeline() *params.Pipeline {
	return &params.Pipeline{
		Description: "valid fixture",
		Use: spec.Use{Parameter: map[string]struct {
			Default     spec.Text    `yaml:"default,omitempty" json:"default,omitempty"`
			Description spec.Text    `yaml:"description,omitempty" json:"description,omitempty"`
			One_of      spec.TextSet `yaml:"one_of,omitempty" json:"one_of,omitempty"`
		}{"beds": {Description: "the beds"}}},
		Stage: map[string]params.Stage{
			"build": stepStage(charlyCmd("build it", `echo build`)),
			"check": ranAfter(stepStage(charlyCmd("check it", `echo check`)), "build"),
		},
	}
}

func TestValidateAcceptsTheControl(t *testing.T) {
	if err := ValidatePipeline(validPipeline()); err != nil {
		t.Fatalf("the control pipeline must validate clean: %v", err)
	}
}

func TestValidateRejectsNoStage(t *testing.T) {
	err := ValidatePipeline(&params.Pipeline{Description: "empty"})
	if err == nil || !strings.Contains(err.Error(), "at least one stage") {
		t.Fatalf("a pipeline with no stage must be refused: %v", err)
	}
}

func TestValidateRejectsBadAfter(t *testing.T) {
	p := validPipeline()
	p.Stage["orphan"] = ranAfter(stepStage(charlyCmd("x", `echo x`)), "ghost")
	err := ValidatePipeline(p)
	if err == nil || !strings.Contains(err.Error(), `"ghost"`) {
		t.Fatalf("an `after:` naming no stage must be refused by name: %v", err)
	}

	p = validPipeline()
	p.Stage["self"] = ranAfter(stepStage(charlyCmd("x", `echo x`)), "self")
	err = ValidatePipeline(p)
	if err == nil || !strings.Contains(err.Error(), "itself") {
		t.Fatalf("a stage that runs after itself must be refused: %v", err)
	}
}

func TestValidateRejectsLaneOverUndeclaredParameter(t *testing.T) {
	p := validPipeline()
	st := stepStage(charlyCmd("x", `echo x`))
	st.Lane = params.Lane{Over: "ghost"}
	p.Stage["lane"] = st
	err := ValidatePipeline(p)
	if err == nil || !strings.Contains(err.Error(), `"ghost"`) {
		t.Fatalf("a lane over an undeclared parameter must be refused by name: %v", err)
	}
}

// TestValidateJoinsEveryProblem pins the one-round contract: an author fixes the document
// once, so the gate names every defect it found rather than only the first.
func TestValidateJoinsEveryProblem(t *testing.T) {
	p := &params.Pipeline{Stage: map[string]params.Stage{
		"selfish":  ranAfter(stepStage(charlyCmd("x", `echo x`)), "selfish"),
		"ghostbed": ranAfter(stepStage(charlyCmd("x", `echo x`)), "ghost"),
	}}
	err := ValidatePipeline(p)
	if err == nil {
		t.Fatal("want refusals")
	}
	for _, want := range []string{"selfish", "ghostbed", "ghost"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the joined error does not name %q: %v", want, err)
		}
	}
}
