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
	agentv1 "github.com/metacensus/library-agents/gen/agent/v1"

	comparandav1 "github.com/metacensus/comparanda/operant/gen/comparanda/v1"
)

func TestExtractPaper_ExtractsTheFixturePaper(t *testing.T) {
	// Its Offline policy cuts every sandbox's network but Temporal's: the tests
	// beside it run sandboxes that need no other address.
	t.Parallel()
	const (
		paper    = "suntrupkrueger_2023_37789340"
		project  = "/workspace/project"
		drafts   = "../extractpaper/testdata/fixture/drafts/"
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
	figure := harness.Call("read").With("path", project+"/data/processed/"+paper+"/figures/figure_0.png")
	page := harness.Call("read").With("path", project+"/data/raw/pdfs/"+paper+".pdf").With("page", 2)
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
	// A page read after the figure is scaled to fit the image budget the context has left.
	// The second run reads the page alone, in a sandbox of its own.
	run := s.Operant("ExtractPaper", charter, figure, page, draft("rejected.py"), finish, draft("repaired.py"), finish)
	// Both sleep at once.
	pageRun := s.Operant("ExtractPaper", charter, page, draft("repaired.py"), finish)
	res := harness.Asleep[*comparandav1.Extraction](run)
	harness.Asleep[*comparandav1.Extraction](pageRun)
	id := run.SandboxID()

	var rejections []string
	for _, m := range run.Context().GetMessages() {
		if m.GetRole() == "user" && strings.HasPrefix(m.GetContent(), "Gate extraction build failed:") {
			rejections = append(rejections, m.GetContent())
		}
	}

	// A read of an image or a PDF page is a tool output carrying the picture the model took in; a refused read carries none.
	outputs := func(r harness.Run) (pictures, refusals []*agentv1.ToolOutput) {
		for _, m := range r.Context().GetMessages() {
			for _, out := range m.GetToolOutputs() {
				switch {
				case out.GetError():
					refusals = append(refusals, out)
					t.Logf("a tool refused: %s", out.GetOutput())
				case out.GetImage() != nil:
					pictures = append(pictures, out)
					t.Logf("the model received %s, %d bytes of %s", out.GetOutput(), len(out.GetImage().GetData()), out.GetImage().GetMediaType())
				}
			}
		}
		return pictures, refusals
	}
	pictures, refusals := outputs(run)
	pagePictures, _ := outputs(pageRun)
	arrived := func(got *agentv1.ToolOutput, status string) bool {
		return got != nil && strings.HasPrefix(got.GetOutput(), status) && len(got.GetImage().GetData()) > 0
	}
	at := func(got []*agentv1.ToolOutput, i int) *agentv1.ToolOutput {
		if i < len(got) {
			return got[i]
		}
		return nil
	}

	// s.Exec fails the test on a non-zero exit, so holds reads the exit as output.
	holds := func(script string) bool {
		return strings.TrimSpace(s.Exec(id, "sandbox", "if "+script+"; then echo holds; fi")) == "holds"
	}
	connects := func(hostPort string) bool {
		host, port, _ := strings.Cut(hostPort, ":")
		return holds(fmt.Sprintf("timeout 5 bash -c 'exec 3<>/dev/tcp/%s/%s'", host, port))
	}
	unpacked := holds("test -f " + project + "/data/processed/" + paper + "/manifest.json && test -f " + builder +
		` && test "$(id -un)" = sandbox && ! test -w ` + builder)
	// Two rows, then the engine's meta line.
	lines := strings.TrimSpace(s.Exec(id, "sandbox", "wc -l < "+artifact+" 2>&1 || true"))
	reachesTemporal := connects(os.Getenv("SANDBOX_TEMPORAL_ADDRESS"))
	// By IP, so the refusal is the policy's and not DNS's.
	reachesPublic := connects("1.1.1.1:443")

	tests := []struct {
		name  string
		holds bool
	}{
		{"success - the second finish passed the gate", res.Quit == ""},
		{"success - the Result's Extraction is the finish's output", res.Output.GetSummary() == summary},
		{"success - the Result's artifact is the extraction file", slices.Equal(res.Artifacts, []string{artifact})},
		{"success - the first rejection reached the Agent, naming the builder's message",
			len(rejections) == 1 && strings.Contains(rejections[0], "value_not_in_quote") && strings.Contains(rejections[0], "n_total")},
		{"success - the figure read reached the model as an image", len(pictures) == 2 && arrived(at(pictures, 0), "[image image/png ")},
		{"success - page 2 of the PDF, read after the figure, was scaled to the budget left and reached the model as an image", len(pictures) == 2 && arrived(at(pictures, 1), "[page 2 of ")},
		{"success - no read of the first run was refused", len(refusals) == 0},
		{"success - page 2 of the PDF, read alone, reached the model as an image", len(pagePictures) == 1 && arrived(at(pagePictures, 0), "[page 2 of ")},
		{"success - the bundle is unpacked and the engine is the image's, read-only", unpacked},
		{"success - the extraction file is on disk while the Operant sleeps", lines == "3"},
		{"success - the sandbox reaches Temporal", reachesTemporal},
		{"success - this test's Offline policy refuses the sandbox a public address", !reachesPublic},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.holds {
				t.Errorf("does not hold; the rejections were %q, the Result %+v, the extraction file's lines %s", rejections, res, lines)
			}
		})
	}
}
