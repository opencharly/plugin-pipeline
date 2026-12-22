package pluginpipeline

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

// TestTheRepositoryStatesWhatThePluginAnswers: core starts the plugin only when charly.yml names the
// module and the words that the running plugin describes (D-PROTO-5).
func TestTheRepositoryStatesWhatThePluginAnswers(t *testing.T) {
	plugintest.Repository(t, plugintest.Start(t, "./cmd/serve", nil))
}
