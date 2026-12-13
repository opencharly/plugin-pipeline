package pluginpipeline

import (
	"context"
	"testing"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// The release a plugin advertises over Describe is derived from the build (D-PLUG-3), never a
// hand-kept literal: the builder-injected sdk.PluginVersion, else "(devel)" for a plain go
// build or go test of the tree. NewMeta names no module here (the plugin is not compiled into
// charly), so no module version applies.
func TestDescribeAdvertisesTheDerivedRelease(t *testing.T) {
	caps, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	want := sdk.PluginVersion
	if want == "" {
		want = "(devel)"
	}
	if got := caps.GetCalver(); got != want {
		t.Fatalf("Describe advertises %q, want the derived release %q", got, want)
	}
}
