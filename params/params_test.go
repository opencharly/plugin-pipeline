package params_test

import (
	"flag"
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

var update = flag.Bool("update", false, "write the generated types")

// TestTheTypesAreGeneratedFromTheSchema: params holds what the plugin's own CUE module generates (D-SCH-3).
func TestTheTypesAreGeneratedFromTheSchema(t *testing.T) {
	plugintest.Params(t, "../schema", "cue_types_gen.go", *update)
}
