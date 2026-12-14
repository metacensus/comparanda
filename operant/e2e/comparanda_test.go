//go:build integration

package e2e

import (
	"io"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"

	"github.com/metacensus/library-agents/e2e/harness"

	"github.com/metacensus/comparanda/operant/extractpaper"
)

// importsDeclared imports every module of each distribution named in argv,
// which only a script's own dependencies make installed. It reads each
// distribution's top_level.txt, so it assumes the distribution ships one.
const importsDeclared = `import importlib, importlib.metadata as m, sys
for d in sys.argv[1:]:
    for mod in m.distribution(d).read_text("top_level.txt").split():
        importlib.import_module(mod)`

func TestComparandaImage_RunsItsOwnTools(t *testing.T) {
	t.Parallel()
	tools := []struct{ command, prints string }{
		{"python3 --version", "Python 3.12."},
		{"uv --version", "uv 0."},
		{"pdftotext -v 2>&1", "pdftotext version"},
		{"pdfinfo -v 2>&1", "pdfinfo version"},
		{"pdftoppm -v 2>&1", "pdftoppm version"},
		{"echo UV_OFFLINE=$UV_OFFLINE", "UV_OFFLINE=1"},
	}
	commands := make([]string, len(tools))
	for i, tool := range tools {
		commands[i] = tool.command
	}

	output := harness.New(t).Sandbox(extractpaper.SandboxType, harness.Sh(strings.Join(commands, "; ")), harness.Done()).ToolOutputs()[0].GetOutput()
	for _, tool := range tools {
		if !strings.Contains(output, tool.prints) {
			t.Errorf("%s printed no %q", tool.command, tool.prints)
		}
	}
	if t.Failed() {
		t.Logf("the sandbox printed:\n%s", output)
	}
}

func TestComparandaImage_RunsEngineOffline(t *testing.T) {
	t.Parallel()
	c, err := testcontainers.Run(t.Context(), os.Getenv("COMPARANDA_IMAGE"),
		testcontainers.WithCmd("sleep", "infinity"),
		testcontainers.WithHostConfigModifier(func(hc *container.HostConfig) { hc.NetworkMode = "none" }),
	)
	testcontainers.CleanupContainer(t, c)
	if err != nil {
		t.Fatal(err)
	}
	run := func(t *testing.T, argv ...string) (int, string) {
		t.Helper()
		code, out, err := c.Exec(t.Context(), argv, tcexec.Multiplexed())
		if err != nil {
			t.Fatal(err)
		}
		printed, err := io.ReadAll(out)
		if err != nil {
			t.Fatal(err)
		}
		return code, string(printed)
	}

	// The scripts in the image, each as path:header.
	code, found := run(t, "grep", "-rH", "--include=*.py", "^# dependencies = \\[", "/opt/comparanda/scripts")
	if code != 0 {
		t.Fatalf("grep exited %d:\n%s", code, found)
	}
	// A header that spans lines matches grep but not header, and fails here.
	header := regexp.MustCompile(`^(/\S+\.py):# dependencies = \[(.*)\]$`)
	distribution := regexp.MustCompile(`"([A-Za-z0-9._-]+)`)
	var scripts []string
	for _, line := range strings.Split(strings.TrimSpace(found), "\n") {
		m := header.FindStringSubmatch(line)
		if m == nil {
			t.Errorf("%q is a dependency header this test cannot read", line)
			continue
		}
		script := m[1]
		scripts = append(scripts, path.Base(script))
		argv := []string{"uv", "run", "--no-project", "--with-requirements", script, "python3", "-c", importsDeclared}
		for _, d := range distribution.FindAllStringSubmatch(m[2], -1) {
			argv = append(argv, d[1])
		}
		t.Run("success - "+path.Base(script)+" starts", func(t *testing.T) {
			if code, out := run(t, "uv", "run", "--script", script, "--help"); code != 0 {
				t.Errorf("uv run exited %d:\n%s", code, out)
			}
		})
		t.Run("success - "+path.Base(script)+" imports what it declares", func(t *testing.T) {
			if code, out := run(t, argv...); code != 0 {
				t.Errorf("uv run exited %d:\n%s", code, out)
			}
		})
	}
	slices.Sort(scripts)
	if want := []string{"extraction_builder.py", "normalization_api.py", "normalization_reconcile.py", "run_extraction_build.py", "write_extraction.py"}; !slices.Equal(scripts, want) {
		t.Errorf("the engine's scripts declaring dependencies are %v, want %v", scripts, want)
	}
}
