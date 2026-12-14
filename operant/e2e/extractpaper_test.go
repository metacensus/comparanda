//go:build integration

package e2e

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/metacensus/library-agents/e2e/harness"

	comparandav1 "github.com/metacensus/comparanda/operant/gen/comparanda/v1"
)

// public is an address on the internet, named by IP so that a refusal is the
// network policy's and not a failed DNS lookup.
const public = "1.1.1.1:443"

func TestExtractPaper_ExtractsTheFixturePaper(t *testing.T) {
	const (
		paper    = "suntrupkrueger_2023_37789340"
		project  = "/workspace/project"
		drafts   = "../testdata/fixture/drafts/"
		builder  = "/opt/comparanda/scripts/extraction/run_extraction_build.py"
		summary  = "extracted"
		artifact = project + "/extractions/" + paper + ".jsonl"
	)
	draft := func(name string) harness.Reply {
		source, err := os.ReadFile(drafts + name)
		if err != nil {
			t.Fatal(err)
		}
		return harness.Call("write").
			With("path", project+"/extractions/.staging/"+paper+"/scripts/build.py").
			With("content", string(source))
	}
	finish := harness.Call("finish").
		With("output", map[string]any{"summary": summary}).
		With("artifacts", []string{artifact})

	charterJSON, err := os.ReadFile("../demo/extractpaper.json")
	if err != nil {
		t.Fatal(err)
	}
	charter := &comparandav1.ExtractPaperCharter{}
	if err := protojson.Unmarshal(charterJSON, charter); err != nil {
		t.Fatal(err)
	}

	s := harness.New(t)
	s.Offline()
	run := s.Operant("ExtractPaper", charter, draft("rejected.py"), finish, draft("repaired.py"), finish)
	res := harness.Asleep[*comparandav1.Extraction](run)
	id := run.SandboxID()

	var rejections []string
	for _, m := range run.Context().GetMessages() {
		if m.GetRole() == "user" && strings.HasPrefix(m.GetContent(), "Gate extraction build failed:") {
			rejections = append(rejections, m.GetContent())
		}
	}

	tests := []struct {
		name  string
		holds bool
	}{
		{"success - the second finish passed the gate", res.Quit == ""},
		{"success - the Result's Extraction is the finish's output", res.Output.GetSummary() == summary},
		{"success - the Result's artifact is the extraction file", slices.Equal(res.Artifacts, []string{artifact})},
		{"success - the first rejection reached the Agent, naming the builder's message",
			len(rejections) == 1 && strings.Contains(rejections[0], "value_not_in_quote") && strings.Contains(rejections[0], "n_total")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.holds {
				t.Errorf("does not hold; the rejections were %q, the Result %+v", rejections, res)
			}
		})
	}

	t.Run("success - the bundle is unpacked and the engine is the image's, read-only", func(t *testing.T) {
		s.Exec(id, "sandbox", "test -f "+project+"/data/processed/"+paper+"/manifest.json && test -f "+builder+
			` && test "$(id -un)" = sandbox && ! test -w `+builder)
	})
	t.Run("success - the extraction file is on disk while the Operant sleeps", func(t *testing.T) {
		// Two rows, then the engine's meta line.
		if got := strings.TrimSpace(s.Exec(id, "sandbox", "wc -l < "+artifact)); got != "3" {
			t.Errorf("the extraction file has %s lines, want 3", got)
		}
	})
	t.Run("success - the sandbox reaches Temporal and nothing else", func(t *testing.T) {
		// A TCP connect: the control fails where bash or timeout is absent, so
		// the refusal below means the policy.
		connect := func(hostPort string) string {
			host, port, _ := strings.Cut(hostPort, ":")
			return fmt.Sprintf("timeout 5 bash -c 'exec 3<>/dev/tcp/%s/%s'", host, port)
		}
		s.Exec(id, "sandbox", connect(os.Getenv("SANDBOX_TEMPORAL_ADDRESS")))
		s.Exec(id, "sandbox", "! "+connect(public))
	})
}
