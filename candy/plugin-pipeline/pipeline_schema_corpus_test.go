package pluginpipeline

// pipeline_schema_corpus_test.go — the closedness corpus for the `kind: pipeline`
// AUTHORED body, which is THIS repo's own CUE (`schema/pipeline.cue`'s `#PipelineValue` /
// `#PipelineSchedule`) plus the CONTRACT's stage vocabulary it imports
// (`spec/schema/stage.cue`: `#Stage` / `#StageAlt` / `#StageAsk` / `#Retry` / `#Lane`).
//
// The authored body is `stage:` (a MAP of stages) and the stage's fields are the contract's, so the
// corpus covers the four arms, every scheduling field, and the closedness that a typo must keep
// failing.
//
// WHY IT IS A CLOSEDNESS CORPUS AND NOT A DECODE ROUND-TRIP (R2): the closure lives ONLY
// in CUE. `cue exp gengotypes` renders every one of these fields as a plain Go `string` /
// `[]Step`, so a Go-level round-trip cannot tell a closed body from an open one — a test
// that only decodes VALID documents passes identically with the closedness reverted and
// therefore proves nothing. Every reject case below unifies a CONCRETE value into the def
// and demands the same judgement the host's value gate makes on an authored charly.yml,
// so it FAILS the moment a field is reopened or a retired alias is re-accepted.
//
// The schema is composed the way THIS plugin serves it — `schemacompose.ServedSchema` over
// the embedded `schema/` (the same call `schema_test.go` makes) — so the corpus exercises
// the shipped unit, never a hand-written excerpt of it.

import (
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
)

// pipelineValueUnify unifies a concrete value into a named def of the composed unit and
// reports the resulting error (nil = accepted).
func pipelineValueUnify(t *testing.T, schema cue.Value, defName, value string) error {
	t.Helper()
	def := schema.LookupPath(cue.ParsePath(defName))
	if err := def.Err(); err != nil {
		t.Fatalf("lookup %s: %v", defName, err)
	}
	val := cuecontext.New().CompileString(value)
	if err := val.Err(); err != nil {
		t.Fatalf("compile value: %v", err)
	}
	return def.Unify(val).Validate(cue.Concrete(false), cue.Final())
}

// TestPipelineValueClosedness is the authored `kind: pipeline` body's closedness corpus:
// the four arms and every scheduling field are ADMITTED, and every shape the contract or
// this repo's body closes is REFUSED.
func TestPipelineValueClosedness(t *testing.T) {
	schema := servedUnit(t)
	def := schema.LookupPath(cue.ParsePath("#PipelineValue"))
	if err := def.Err(); err != nil {
		t.Fatalf("lookup #PipelineValue: %v", err)
	}

	for _, tc := range []struct {
		name   string
		value  string
		reject bool
	}{
		// --- admitted: the four arms ---
		{
			"a step arm",
			`{description: "d", stage: {build: {step: {step: [{check: "build it", command: "make"}]}}}}`,
			false,
		},
		{
			"a pipeline arm",
			`{description: "d", stage: {verify: {pipeline: {pipeline: "verify"}}}}`,
			false,
		},
		{
			"a deployment arm",
			`{description: "d", stage: {bed: {deployment: {deployment: ["hello-pod"]}}}}`,
			false,
		},
		{
			"an ask arm with its answer channel",
			`{description: "d", stage: {confirm: {ask: {prompt: "publish?", answer: {expect: {equals: "yes"}}}}}}`,
			false,
		},
		// --- admitted: the scheduling fields, in the contract's spelling ---
		{
			"every scheduling field",
			`{description: "d", use: {parameter: {beds: {description: "x"}}},
			  stage: {gate: {
				after: ["build"], when: {publish: {equals: "yes"}},
				timeout: "30m", retry: {attempt: 3, interval: "5s"},
				on_error: "continue", lane: {over: "beds"}, concurrency: 2,
				step: {step: [{check: "check", command: "charly check run $LANE_ITEM"}]},
			  }}}`,
			false,
		},
		{
			"an empty stage map is a Go rule, not a CUE one",
			`{description: "d", stage: {}}`,
			false,
		},
		{
			"two arms is a Go rule too, so CUE must NOT reject it here",
			`{description: "d", stage: {s: {step: {step: [{check: "x", command: "true"}]}, pipeline: {pipeline: "other"}}}}`,
			false,
		},

		// --- refused: what the closure is for ---
		{"no stage at all rejected", `{description: "d"}`, true},
		{"no description rejected", `{stage: {s: {step: {step: [{check: "x", command: "true"}]}}}}`, true},
		{
			"an unknown stage field rejected",
			`{description: "d", stage: {s: {step: {step: [{check: "x", command: "true"}]}, bogus: 1}}}`,
			true,
		},
		{
			"the retired `steps:` body rejected",
			`{description: "d", steps: [{id: "s1", run: "true"}]}`,
			true,
		},
		{
			"the retired per-step `id:` rejected",
			`{description: "d", stage: {s: {id: "s1", step: {step: [{check: "x", command: "true"}]}}}}`,
			true,
		},
		{
			"the retired expression `when:` rejected",
			`{description: "d", stage: {s: {when: "$x.y == 1", step: {step: [{check: "x", command: "true"}]}}}}`,
			true,
		},
		{
			"an unknown on_error word rejected",
			`{description: "d", stage: {s: {on_error: "explode", step: {step: [{check: "x", command: "true"}]}}}}`,
			true,
		},
		{
			"an unknown retry field rejected",
			`{description: "d", stage: {s: {retry: {max: 3}, step: {step: [{check: "x", command: "true"}]}}}}`,
			true,
		},
		{
			"a timeout without a unit rejected",
			`{description: "d", stage: {s: {timeout: "30", step: {step: [{check: "x", command: "true"}]}}}}`,
			true,
		},
		{
			"a lane without its parameter rejected",
			`{description: "d", stage: {s: {lane: {}, step: {step: [{check: "x", command: "true"}]}}}}`,
			true,
		},
		{
			"an ask without an answer channel rejected",
			`{description: "d", stage: {s: {ask: {prompt: "publish?"}}}}`,
			true,
		},
		{
			"an unknown unanswered outcome rejected",
			`{description: "d", stage: {s: {ask: {prompt: "p?", answer: {unanswered: "maybe"}}}}}`,
			true,
		},
		{
			"an unknown body field rejected",
			`{description: "d", concurrency: {lanes: 2}, stage: {s: {step: {step: [{check: "x", command: "true"}]}}}}`,
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The value must be compiled in the SAME context as the schema; unifying
			// across contexts is not meaningful.
			val := cuecontext.New().CompileString(tc.value)
			if err := val.Err(); err != nil {
				t.Fatalf("compile value: %v", err)
			}
			got := def.Unify(val).Validate(cue.Concrete(false), cue.Final())

			if tc.reject && got == nil {
				t.Errorf("ACCEPTED a value the schema must reject:\n%s", tc.value)
			}
			if !tc.reject && got != nil {
				t.Errorf("REJECTED a valid value: %v\n%s", got, tc.value)
			}
		})
	}
}

// TestPipelineBodyFieldsAreDesigns holds the body to DESIGN's `#Pipeline`: the parameters a run
// takes are its `need:` and `use:`, a declared schedule is `schedule: {cron}`, and a field outside
// that shape — an engine word, runtime args, triggers, a config bag, inline entities — is refused
// rather than silently dropped.
func TestPipelineBodyFieldsAreDesigns(t *testing.T) {
	schema := servedUnit(t)
	stage := `stage: {s: {step: {step: [{check: "x", command: "true"}]}}}`

	for _, tc := range []struct {
		name   string
		def    string
		value  string
		reject bool
	}{
		{"need and use parameters", "#PipelineValue", `{description: "d", need: {parameter: {tag: {description: "the release"}}}, use: {parameter: {bed: {default: "web"}}}, ` + stage + `}`, false},
		{"a lane over a declared parameter, as the skill writes it", "#PipelineValue", `{description: "Check each bed.", use: {parameter: {beds: {description: "The beds to check, one per line.", default: "web-pod"}}}, stage: {check: {lane: {over: "beds"}, step: {step: [{check: "the bed passes", command: "charly check live \"$LANE_ITEM\""}]}}}}`, false},
		{"input and output files", "#PipelineValue", `{description: "d", input_file: ["a.yml"], output_file: ["b.yml"], ` + stage + `}`, false},
		{"a declared schedule", "#PipelineValue", `{description: "d", schedule: {cron: "0 3 * * *"}, ` + stage + `}`, false},
		{"a schedule without its cron", "#PipelineSchedule", `{}`, true},
		{"a schedule with a timezone", "#PipelineSchedule", `{cron: "0 3 * * *", timezone: "UTC"}`, true},
		{"an engine word", "#PipelineValue", `{description: "d", engine: "lobster", ` + stage + `}`, true},
		{"an args map", "#PipelineValue", `{description: "d", args: {x: {description: "y"}}, ` + stage + `}`, true},
		{"a triggers list", "#PipelineValue", `{description: "d", triggers: [{manual: true}], ` + stage + `}`, true},
		{"a config bag", "#PipelineValue", `{description: "d", config: {a: 1}, ` + stage + `}`, true},
		{"inline entities", "#PipelineValue", `{description: "d", entities: {x: {}}, ` + stage + `}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := pipelineValueUnify(t, schema, tc.def, tc.value)
			if tc.reject && got == nil {
				t.Errorf("%s ACCEPTED a value it must reject:\n%s", tc.def, tc.value)
			}
			if !tc.reject && got != nil {
				t.Errorf("%s REJECTED a valid value: %v\n%s", tc.def, got, tc.value)
			}
		})
	}
}
