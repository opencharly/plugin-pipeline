package pluginpipeline

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"go.yaml.in/yaml/v4"

	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// TestTheManifestStatesWhatDescribeAnswers: core starts the plugin only when the module and the keys
// of the reply are those of the candy in charly.yml, so the two are compared here (D-PROTO-5).
func TestTheManifestStatesWhatDescribeAnswers(t *testing.T) {
	raw, err := os.ReadFile("charly.yml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Candy struct {
			Module  string                               `yaml:"module"`
			Provide map[string]map[string]map[string]any `yaml:"provide"`
		} `yaml:"plugin-pipeline"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	reply, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	var said spec.DescribeOutput
	if err := json.Unmarshal(reply.GetDescribe(), &said); err != nil {
		t.Fatal(err)
	}
	if doc.Candy.Module != string(said.Module) {
		t.Errorf("charly.yml states the module %q, describe %q", doc.Candy.Module, said.Module)
	}
	var methods struct {
		Method map[string]map[string][]string `json:"method"`
	}
	if err := json.Unmarshal(reply.GetDescribe(), &methods); err != nil {
		t.Fatal(err)
	}
	provided, answered := map[string]bool{}, map[string]bool{}
	for role, words := range doc.Candy.Provide {
		for word := range words {
			provided[role+":"+word] = true
		}
	}
	for role, words := range methods.Method {
		for word := range words {
			answered[role+":"+word] = true
		}
	}
	if len(provided) == 0 || !reflect.DeepEqual(provided, answered) {
		t.Errorf("charly.yml provides %v, describe answers %v", provided, answered)
	}
}
