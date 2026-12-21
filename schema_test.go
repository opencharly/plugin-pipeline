package pluginpipeline

import (
	"os"
	"testing"

	"cuelang.org/go/cue"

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
