package pluginpipeline

import (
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
