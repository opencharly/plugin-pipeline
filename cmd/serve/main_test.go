package main_test

// main_test.go — the plugin as a process of its own: it builds this command, starts it as core does
// (D-PROTO-2, one inherited descriptor), and asks it `describe` over it.

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/transport"
)

// startPlugin starts bin serving on one end of a socket pair and returns the connection of the other.
func startPlugin(t *testing.T, bin string) *transport.Conn {
	t.Helper()
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatalf("socketpair: %v", err)
	}
	coreEnd, pluginEnd := os.NewFile(uintptr(fds[0]), "core"), os.NewFile(uintptr(fds[1]), "plugin")
	conn, err := net.FileConn(coreEnd)
	_ = coreEnd.Close()
	if err != nil {
		t.Fatalf("connect the core end: %v", err)
	}
	cmd := exec.Command(bin, "serve")
	cmd.Env = []string{transport.PluginSocketEnv + "=3"}
	cmd.ExtraFiles = []*os.File{pluginEnd}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start the plugin: %v", err)
	}
	_ = pluginEnd.Close()
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	plugin, err := transport.Connect(conn)
	if err != nil {
		t.Fatalf("connect to the plugin: %v", err)
	}
	t.Cleanup(func() { _ = plugin.Close() })
	return plugin
}

// TestAStartedPluginAnswersItsMethods: the built binary, started as core starts it, names its module
// and methods, and its `validate` method answers a diagnostic for a stage graph the schema admits and
// the plugin refuses.
func TestAStartedPluginAnswersItsMethods(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "plugin-pipeline-serve")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build cmd/serve: %v\n%s", err, out)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	plugin := startPlugin(t, bin)
	described, err := plugin.Charly.Describe(ctx, &pb.Empty{})
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	const want = `{"module":"github.com/opencharly/plugin-pipeline","method":{"kind":{"pipeline":["resolve","validate"]},"subcommand":{"pipeline":["run"]}}}`
	if got := string(described.GetDescribe()); got != want {
		t.Fatalf("describe answered %s, want %s", got, want)
	}
	const node = `{"identity":"p","body":{"description":"d","stage":{"a":{"after":["gone"],"step":{"step":[{"run":"x","command":"true"}]}}}}}`
	validated, err := plugin.Charly.Validate(ctx, &pb.ValidateInput{Validate: []byte(node)})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if got := string(validated.GetValidate()); !strings.Contains(got, "gone") {
		t.Fatalf("validate answered %s, want a diagnostic naming the unknown stage", got)
	}
}
