package pluginpipeline

import (
	"io/fs"
	"os"
	"regexp"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/mod/modfile"

	"github.com/opencharly/spec/schemacompose"
)

// servedUnit composes the plugin's CUE module the way core composes it (D-PAT-2): the module's
// schema/ with the contract it imports. It fails on a dangling definition or an unresolvable
// import, which `charly box validate` of the manifest does not see.
func servedUnit(t *testing.T) cue.Value {
	t.Helper()
	v, err := schemacompose.ServedSchema(nil, os.DirFS("."), "schema")
	if err != nil {
		t.Fatalf("compose schema/: %v", err)
	}
	return v
}

// TestTheCueModuleNamesTheSpecTheGoModuleLinks: the CUE module (D-SCH-2) and the Go module name one
// spec release, so a reader of either sees the contract the plugin is built on.
func TestTheCueModuleNamesTheSpecTheGoModuleLinks(t *testing.T) {
	gomod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	linked := regexp.MustCompile(`(?m)^\s*github\.com/opencharly/spec (v\S+)`).FindSubmatch(gomod)
	raw, err := os.ReadFile("cue.mod/module.cue")
	if err != nil {
		t.Fatal(err)
	}
	mod, err := modfile.Parse(raw, "cue.mod/module.cue")
	if err != nil {
		t.Fatal(err)
	}
	if mod.Module != "github.com/opencharly/plugin-pipeline" && mod.Module != "github.com/opencharly/plugin-pipeline@v0" {
		t.Errorf("the CUE module is %q", mod.Module)
	}
	dep := mod.Deps["github.com/opencharly/spec@v0"]
	if linked == nil || dep == nil || dep.Version != string(linked[1]) {
		t.Fatalf("cue.mod names spec %+v, go.mod links %s", dep, linked)
	}
}

// composedDocument is what core would derive for a project whose one plugin is this one: the kind, the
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
#PackageManager: "dnf"
#BuildManager:   "go"
#DriverWord:     "podman"
#InnerCandyName: schema.#Name
`

// TestTheModuleComposesIntoADocument: core finds this plugin's definitions by the word (D-SCH-10), makes
// one document schema of them, and holds a pipeline's steps, needs and uses to the shapes it gives.
func TestTheModuleComposesIntoADocument(t *testing.T) {
	inst, err := schemacompose.ComposeDocument(nil, composedDocument,
		map[string]fs.FS{"github.com/opencharly/plugin-pipeline": os.DirFS(".")})
	if err != nil {
		t.Fatal(err)
	}
	const steps = `stage: a: step: [{check: "x", command: "y"}]`
	for value, c := range map[string]struct {
		def string
		ok  bool
	}{
		`{pipeline: ` + goodBody + `}`:                                                   {"#PipelineNode", true},
		`{pipeline: {description: "d", need: parameter: v: {}, ` + steps + `}}`:          {"#PipelineNode", true},
		`{pipeline: {description: "d", use: parameter: v: default: "1", ` + steps + `}}`: {"#PipelineNode", true},
		`{pipeline: {description: "d", need: bogus: v: {}, ` + steps + `}}`:              {"#PipelineNode", false},
		`{pipeline: {description: "d", use: parameter: v: other: "1", ` + steps + `}}`:   {"#PipelineNode", false},
		`{pipeline: {description: "d", stage: a: step: [{check: "x", bogus: "y"}]}}`:     {"#PipelineNode", false},
		`{pipeline: {description: "d", stage: a: {}}}`:                                   {"#PipelineNode", false},
		`{args: ["run", "nightly"]}`:                                                     {"#Arguments", true},
		`{args: "run nightly"}`:                                                          {"#Arguments", false},
	} {
		err := inst.Value.LookupPath(cue.ParsePath(c.def)).Unify(inst.Ctx.CompileString(value)).Validate(cue.Concrete(true))
		if (err == nil) != c.ok {
			t.Errorf("%s of %s: accepted=%v, want %v: %v", c.def, value, err == nil, c.ok, err)
		}
	}
}
