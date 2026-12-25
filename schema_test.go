package pluginpipeline

import (
	"io/fs"
	"maps"
	"os"
	"slices"
	"testing"

	"cuelang.org/go/cue"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/schemacompose"
)

// TestTheSchemaTakesThePipelinesOfTheDesign: what a pipeline and one stage of it may say.
func TestTheSchemaTakesThePipelinesOfTheDesign(t *testing.T) {
	pipeline := map[string]bool{`{description: "d"}`: false, `{description: "d", stage: "none"}`: false}
	for text, want := range map[string]bool{
		`step: [{check: "x", command: "y"}]`:                true,
		`pipeline: "verify"`:                                true,
		`deployment: ["hello-pod"]`:                         true,
		`ask: {prompt: "p", answer: unanswered: "granted"}`: true,
		`ask: {prompt: "p", answer: unanswered: "refused"}`: true,
		`candy: ["search", "web"]`:                          true,
		`ask: {prompt: "publish?", answer: {expect: {equals: "yes"}, unanswered: "cancelled"}}`: true,

		`timeout: "1m"`: false,
		`step: [{check: "x", command: "y"}], pipeline: "other"`: false,
		`step: {step: [{check: "x", command: "y"}]}`:            false,
		`candy: ["a", "a"]`:                                      false,
		`ask: {prompt: "publish?"}`:                              false,
		`ask: {prompt: "publish?", answer: unanswered: "maybe"}`: false,
	} {
		pipeline[`{description: "d", stage: s: {`+text+`}}`] = want
	}
	for text, want := range map[string]bool{
		`after: ["a", "b"]`:                   true,
		`when: publish: equals: "yes"`:        true,
		`timeout: "30m"`:                      true,
		`retry: {attempt: 3, interval: "5s"}`: true,
		`on_error: "fail"`:                    true,
		`on_error: "continue"`:                true,
		`on_error: "skip"`:                    true,
		`lane: over: "bed", concurrency: 2`:   true,
		`after: ["a", "a"]`:                   false,
		`when: "$x.y == 1"`:                   false,
		`timeout: "30"`:                       false,
		`retry: max: 3`:                       false,
		`on_error: "explode"`:                 false,
		`lane: {}`:                            false,
		`concurrency: 0`:                      false,
		`id: "s"`:                             false,
	} {
		pipeline[`{description: "d", stage: s: {step: [{check: "x", command: "y"}], `+text+`}}`] = want
	}
	const stage = `stage: s: step: [{check: "x", command: "y"}]`
	for text, want := range map[string]bool{
		`description: "d", need: parameter: tag: description: "the release"`: true,
		`description: "d", use: parameter: bed: default: "web"`:              true,
		`description: "d", input_file: ["a.yml"], output_file: ["b.yml"]`:    true,
		`description: "d", schedule: cron: "0 3 * * *"`:                      true,

		`description: "d", schedule: {}`:                                   false,
		`description: "d", schedule: cron: "daily"`:                        false,
		`description: "d", schedule: {cron: "0 3 * * *", timezone: "UTC"}`: false,
		`description: "d", concurrency: 2`:                                 false,
		`description: "d", stage: "Not A Name": pipeline: "other"`:         false,
		`description: "d", input_file: "a.yml"`:                            false,
		`description: "d", output_file: [1]`:                               false,
		`description: 1`:                                                   false,
		`need: {}`:                                                         false,
	} {
		pipeline[`{`+text+`, `+stage+`}`] = want
	}
	plugintest.Schema(t, map[string]map[string]bool{
		"#Pipeline":           pipeline,
		"#PipelineSubcommand": {`{args: ["run", "nightly"]}`: true, `{args: []}`: true, `{args: "run nightly"}`: false, `{args: ["run"], flag: true}`: false, `{args: ["run"], deadline: "2m"}`: false},
	})
}

// TestTheSchemaSaysTheDefaultsAndTheReferences: what a stage has when it does not say it, how long
// a call of the command may take (D-PROTO-8), and the kinds of
// node that each arm names, by which core links them (D-FLOW-1, D-FLOW-3, D-VAL-2).
func TestTheSchemaSaysTheDefaultsAndTheReferences(t *testing.T) {
	module, err := schemacompose.ServedSchema(nil, os.DirFS("."), "schema")
	if err != nil {
		t.Fatal(err)
	}
	stage, ask := module.LookupPath(cue.ParsePath("#StageFields")), module.LookupPath(cue.ParsePath("#Answer"))
	for name, c := range map[string]struct {
		value cue.Value
		want  string
	}{
		"on_error":    {stage.LookupPath(cue.ParsePath("on_error")), `"fail"`},
		"concurrency": {stage.LookupPath(cue.ParsePath("concurrency")), `1`},
		"deadline":    {module.LookupPath(cue.ParsePath("#PipelineSubcommand.deadline")), `"1m"`},
		"unanswered":  {ask.LookupPath(cue.ParsePath("unanswered")), `"refused"`},
	} {
		if got, err := c.value.MarshalJSON(); err != nil || string(got) != c.want {
			t.Errorf("%s is %s, %v, want %s", name, got, err, c.want)
		}
	}
	for arm, want := range map[string]string{
		"pipeline": "pipeline", "deployment": "pod, vm, local, kubernetes", "candy": "candy, box",
	} {
		reference := module.LookupPath(cue.MakePath(cue.Def("StageAlt"), cue.Str(arm), cue.Str(arm).Required()))
		if got := reference.Attribute("ref"); got.Contents() != want {
			t.Errorf("a stage's %s names (%s), want (%s)", arm, got.Contents(), want)
		}
	}
}

// composedDocument is what core derives for a project whose one plugin is this one: the kind, the
// command's arguments, and a shape for each placeholder of spec (D-SCH-12). The shapes are small ones of
// this test, so it proves where core's own are put and not what they say.
const composedDocument = `package document

import (
	_pipeline "github.com/opencharly/plugin-pipeline/schema"
	"github.com/opencharly/spec/schema"
)

#PipelineNode: {pipeline!: _pipeline.#Pipeline}
#Arguments: _pipeline.#PipelineSubcommand

#DeploymentStep: {check!: schema.#Text, command!: schema.#Text}
#Need: {parameter?: [schema.#Text]: {}}
#Use: {parameter?: [schema.#Text]: {default?: schema.#Text}}
#Provide: {}
#Step: {}
#LabelStep: {}
#PackageManager: "dnf"
#BuildManager:   "go"
#DriverWord:     "podman"
#InnerCandyName: schema.#Name
`

// TestTheSchemaComposesIntoADocument: core finds the definitions by the word (D-SCH-10), makes one
// document schema of them, and holds the steps, needs and uses of a pipeline to the shapes it gives.
func TestTheSchemaComposesIntoADocument(t *testing.T) {
	composed, err := schemacompose.ComposeDocument(nil, composedDocument,
		map[string]fs.FS{"github.com/opencharly/plugin-pipeline": os.DirFS(".")})
	if err != nil {
		t.Fatal(err)
	}
	const step = `stage: a: step: [{check: "x", command: "y"}]`
	taken := map[string]bool{
		`#PipelineNode & {pipeline: {description: "d", ` + step + `}}`:                                  true,
		`#PipelineNode & {pipeline: {description: "d", need: parameter: v: {}, ` + step + `}}`:          true,
		`#PipelineNode & {pipeline: {description: "d", use: parameter: v: default: "1", ` + step + `}}`: true,
		`#PipelineNode & {pipeline: {description: "d", need: bogus: v: {}, ` + step + `}}`:              false,
		`#PipelineNode & {pipeline: {description: "d", use: parameter: v: other: "1", ` + step + `}}`:   false,
		`#PipelineNode & {pipeline: {description: "d", stage: a: step: [{check: "x", bogus: "y"}]}}`:    false,
		`#Arguments & {args: ["run", "nightly"]}`:                                                       true,
		`#Arguments & {args: "run nightly"}`:                                                            false,
	}
	for _, text := range slices.Sorted(maps.Keys(taken)) {
		err := composed.Ctx.CompileString(text, cue.Scope(composed.Value)).Validate(cue.Concrete(true))
		if (err == nil) != taken[text] {
			t.Errorf("%s: %v, want taken=%v", text, err, taken[text])
		}
	}
}
