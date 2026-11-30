package pluginpipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
	"google.golang.org/grpc"
)

// entity_threaded_test.go — the registerer seam in `loadEntity(name, ex)`.
//
// `loadEntity` calls loaderkit.LoaderThreadedViaExecutor when a host executor is attached, and
// that registrar is what makes an authored `<word>: <scalar>` plugin-verb sugar desugarable: the
// scalar shorthand needs the verb's PRIMARY field (registry-derived DATA). The predecessor of this
// file called `decodePipelineInput` directly and re-used the SAME yaml node for both halves, so its
// "without a registrar" half re-decoded an already-desugared document and never exercised the
// empty registrar at all — a test that could not fail. This one drives the real branch.

const scalarSugarEntity = `probe:
    pipeline:
        description: a probe whose step uses a scalar-sugar verb
        stage:
            only:
                step:
                    step:
                        - check: the probe answers
                          probepluginverb: localhost
`

// fakeLoaderThreadedClient answers the ONE HostBuild seam the registrar needs. The embedded
// interface keeps every other reverse-channel method out of scope: a call to any of them panics
// with a nil dereference, which is the correct signal that the test drove an unmodelled seam.
type fakeLoaderThreadedClient struct {
	pb.ExecutorServiceClient
	threaded spec.Threaded
}

func (f *fakeLoaderThreadedClient) HostBuild(_ context.Context, in *pb.HostBuildRequest, _ ...grpc.CallOption) (*pb.HostBuildReply, error) {
	if in.GetKind() != "loader-threaded" {
		return nil, fmt.Errorf("unexpected HostBuild kind %q", in.GetKind())
	}
	b, err := json.Marshal(f.threaded)
	if err != nil {
		return nil, err
	}
	return &pb.HostBuildReply{ResultJson: b}, nil
}

// TestLoadEntityThreadsTheRegistrar is the failing-without-it test for `entity.go`'s
// `if ex != nil { threaded = loaderkit.LoaderThreadedViaExecutor(...) }` branch:
//
//   - WITH a non-nil executor the scalar sugar is rewritten to the primary-keyed
//     plugin/plugin_input pair — the capability the file table claims;
//   - WITHOUT one the SAME FRESH document is refused by the desugar, so deleting the
//     threading branch makes this test fail.
func TestLoadEntityThreadsTheRegistrar(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "charly.yml"), []byte(scalarSugarEntity), 0o644); err != nil {
		t.Fatalf("write the fixture project: %v", err)
	}
	t.Setenv("CHARLY_PROJECT_DIR", dir)

	ex := sdk.NewInProcExecutor(&fakeLoaderThreadedClient{threaded: spec.Threaded{
		Primaries:        map[string]string{"probepluginverb": "target"},
		Kinds:            map[string]bool{},
		DeploySubstrates: map[string]bool{},
	}})
	got, err := loadEntity("probe", ex)
	if err != nil {
		t.Fatalf("loadEntity with a threaded registrar must resolve the scalar sugar: %v", err)
	}
	stage, ok := got.Stage["only"]
	if !ok {
		t.Fatalf("decoded stages = %v, want the `only` stage", got.Stage)
	}
	if len(stage.Step.Step) != 1 {
		t.Fatalf("decoded %d steps, want 1", len(stage.Step.Step))
	}
	step := stage.Step.Step[0]
	if step.Plugin != "probepluginverb" {
		t.Fatalf("the scalar sugar was not rewritten to plugin: probepluginverb (Plugin=%q)", step.Plugin)
	}
	if v, ok := step.PluginInput["target"]; !ok || v != "localhost" {
		t.Fatalf("the primary-keyed input is missing: want {target: localhost}, got %#v", step.PluginInput)
	}

	// The SAME document, read FRESH, has no registrar here — and the desugar must refuse it.
	// If the threading branch is removed, the FIRST half fails instead; either way the branch
	// is load-bearing.
	_, err = loadEntity("probe", nil)
	if err == nil {
		t.Fatal("a scalar sugar with no registrar must be refused: the empty registrar has no primary field")
	}
	if !strings.Contains(err.Error(), "declares no primary field") {
		t.Fatalf("want the primary-field refusal, got: %v", err)
	}
}
