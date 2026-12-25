// Package pluginpipeline serves the kind `pipeline` and the command `charly pipeline` (D-FLOW-1).
//
// cmd/serve starts the server as a process of its own (D-PROTO-3).
package pluginpipeline

import (
	"embed"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed schema cue.mod
var schema embed.FS

type server struct {
	*sdk.Meta
	*sdk.KindRow
}

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	row := sdk.NewKindRow(schema, "schema", map[string]sdk.KindRules{"pipeline": rules})
	d := spec.DescribeOutput{Module: "github.com/opencharly/plugin-pipeline"}
	d.Method.Kind = row.Method()
	d.Method.Subcommand = map[string][]spec.Word{"pipeline": {"run"}}
	return server{sdk.NewMeta(d), row}
}

// Run answers the `run` row of the command.
func (server) Run(stream pb.Charly_RunServer) error {
	return sdk.ServeCommand(stream, "pipeline", run)
}
