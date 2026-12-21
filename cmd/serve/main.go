// Command serve is the plugin as a process of its own: it serves the plugin's rows of the Charly
// service on the descriptor core inherits to it (D-PROTO-2).
package main

import (
	pluginpipeline "github.com/opencharly/plugin-pipeline"
	"github.com/opencharly/sdk"
)

func main() { sdk.Main(pluginpipeline.NewServer(), pluginpipeline.CLIMain) }
