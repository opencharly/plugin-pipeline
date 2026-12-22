package pluginpipeline

// pipeline_schema_corpus_test.go — what the `pipeline:` body admits and refuses. The closure lives
// only in CUE: the generated Go types cannot tell a closed body from an open one, so every case
// unifies a concrete value into the definition, composed the way core composes it (servedUnit).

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
	return def.Unify(val).Validate(cue.Concrete(true), cue.Final())
}

// TestPipelineClosedness: the five arms and every stage field are admitted, and what #Pipeline and
// #Stage close is refused.
func TestPipelineClosedness(t *testing.T) {
	schema := servedUnit(t)
	def := schema.LookupPath(cue.ParsePath("#Pipeline"))
	if err := def.Err(); err != nil {
		t.Fatalf("lookup #Pipeline: %v", err)
	}

	for _, tc := range []struct {
		name   string
		value  string
		reject bool
	}{
		// --- admitted: the five arms ---
		{
			"a step arm",
			`{description: "d", stage: {build: {step: [{check: "build it", command: "make"}]}}}`,
			false,
		},
		{
			"a pipeline arm",
			`{description: "d", stage: {verify: {pipeline: "verify"}}}`,
			false,
		},
		{
			"a deployment arm",
			`{description: "d", stage: {bed: {deployment: ["hello-pod"]}}}`,
			false,
		},
		{
			"a candy arm",
			`{description: "d", stage: {tests: {candy: ["shell-search", "web-server"], concurrency: 2}}}`,
			false,
		},
		{
			"an ask arm with its answer channel",
			`{description: "d", stage: {confirm: {ask: {prompt: "publish?", answer: {expect: {equals: "yes"}}}}}}`,
			false,
		},
		// --- admitted: the fields every stage has ---
		{
			"every scheduling field",
			`{description: "d", use: {parameter: {beds: {description: "x"}}},
			  stage: {gate: {
				after: ["build"], when: {publish: {equals: "yes"}},
				timeout: "30m", retry: {attempt: 3, interval: "5s"},
				on_error: "skip", lane: {over: "beds"}, concurrency: 2,
				step: [{check: "check", command: "charly check run $LANE_ITEM"}],
			  }}}`,
			false,
		},
		{
			"an empty stage map is a Go rule, not a CUE one",
			`{description: "d", stage: {}}`,
			false,
		},

		// --- refused: what the closure is for ---
		{
			"two arms rejected",
			`{description: "d", stage: {s: {step: [{check: "x", command: "true"}], pipeline: "other"}}}`,
			true,
		},
		{"no arm rejected", `{description: "d", stage: {s: {timeout: "1m"}}}`, true},
		{
			"a stage name outside #Name rejected",
			`{description: "d", stage: {"Not A Name": {step: [{check: "x", command: "true"}]}}}`,
			true,
		},
		{
			"an after naming one stage twice rejected",
			`{description: "d", stage: {s: {after: ["a", "a"], step: [{check: "x", command: "true"}]}}}`,
			true,
		},
		{
			"a candy named twice rejected",
			`{description: "d", stage: {s: {candy: ["a", "a"]}}}`,
			true,
		},
		{
			"a concurrency of zero rejected",
			`{description: "d", stage: {s: {concurrency: 0, step: [{check: "x", command: "true"}]}}}`,
			true,
		},
		{
			"the nested arm of the earlier contract rejected",
			`{description: "d", stage: {s: {step: {step: [{check: "x", command: "true"}]}}}}`,
			true,
		},
		{"no stage at all rejected", `{description: "d"}`, true},
		{"no description rejected", `{stage: {s: {step: [{check: "x", command: "true"}]}}}`, true},
		{
			"an unknown stage field rejected",
			`{description: "d", stage: {s: {step: [{check: "x", command: "true"}], bogus: 1}}}`,
			true,
		},
		{
			"the retired `steps:` body rejected",
			`{description: "d", steps: [{id: "s1", run: "true"}]}`,
			true,
		},
		{
			"the retired per-step `id:` rejected",
			`{description: "d", stage: {s: {id: "s1", step: [{check: "x", command: "true"}]}}}`,
			true,
		},
		{
			"the retired expression `when:` rejected",
			`{description: "d", stage: {s: {when: "$x.y == 1", step: [{check: "x", command: "true"}]}}}`,
			true,
		},
		{
			"an unknown on_error word rejected",
			`{description: "d", stage: {s: {on_error: "explode", step: [{check: "x", command: "true"}]}}}`,
			true,
		},
		{
			"an unknown retry field rejected",
			`{description: "d", stage: {s: {retry: {max: 3}, step: [{check: "x", command: "true"}]}}}`,
			true,
		},
		{
			"a timeout without a unit rejected",
			`{description: "d", stage: {s: {timeout: "30", step: [{check: "x", command: "true"}]}}}`,
			true,
		},
		{
			"a lane without its parameter rejected",
			`{description: "d", stage: {s: {lane: {}, step: [{check: "x", command: "true"}]}}}`,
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
			`{description: "d", concurrency: {lanes: 2}, stage: {s: {step: [{check: "x", command: "true"}]}}}`,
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
			got := def.Unify(val).Validate(cue.Concrete(true), cue.Final())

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
	stage := `stage: {s: {step: [{check: "x", command: "true"}]}}`

	for _, tc := range []struct {
		name   string
		def    string
		value  string
		reject bool
	}{
		{"need and use parameters", "#Pipeline", `{description: "d", need: {parameter: {tag: {description: "the release"}}}, use: {parameter: {bed: {default: "web"}}}, ` + stage + `}`, false},
		{"a lane over a declared parameter, as the skill writes it", "#Pipeline", `{description: "Check each bed.", use: {parameter: {beds: {description: "The beds to check, one per line.", default: "web-pod"}}}, stage: {check: {lane: {over: "beds"}, step: [{check: "the bed passes", command: "charly check live \"$LANE_ITEM\""}]}}}`, false},
		{"input and output files", "#Pipeline", `{description: "d", input_file: ["a.yml"], output_file: ["b.yml"], ` + stage + `}`, false},
		{"a declared schedule", "#Pipeline", `{description: "d", schedule: {cron: "0 3 * * *"}, ` + stage + `}`, false},
		{"a schedule without its cron", "#Schedule", `{}`, true},
		{"a schedule with a timezone", "#Schedule", `{cron: "0 3 * * *", timezone: "UTC"}`, true},
		{"an engine word", "#Pipeline", `{description: "d", engine: "lobster", ` + stage + `}`, true},
		{"an args map", "#Pipeline", `{description: "d", args: {x: {description: "y"}}, ` + stage + `}`, true},
		{"a triggers list", "#Pipeline", `{description: "d", triggers: [{manual: true}], ` + stage + `}`, true},
		{"a config bag", "#Pipeline", `{description: "d", config: {a: 1}, ` + stage + `}`, true},
		{"inline entities", "#Pipeline", `{description: "d", entities: {x: {}}, ` + stage + `}`, true},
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
