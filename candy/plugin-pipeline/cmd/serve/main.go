// Command serve is the OUT-OF-PROCESS entrypoint for the pipeline plugin: a thin shim serving the
// importable CharlyServer over go-plugin gRPC (the SAME server compiles INTO charly in-process via
// plugins_generated.go, its default compiled-in placement).
package main

import (
	pluginpipeline "github.com/opencharly/plugin-pipeline/candy/plugin-pipeline"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(pluginpipeline.NewServer(), pluginpipeline.CLIMain) }
