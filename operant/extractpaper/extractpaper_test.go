package extractpaper

import (
	"fmt"
	"strings"
	"testing"

	"go.temporal.io/sdk/testsuite"
	"google.golang.org/protobuf/proto"

	operant "github.com/metacensus/library-agents/lib/operant/v1"

	comparandav1 "github.com/metacensus/comparanda/operant/gen/comparanda/v1"
)

func fixtureCharter() *comparandav1.ExtractPaperCharter {
	const id = "suntrupkrueger_2023_37789340"
	return &comparandav1.ExtractPaperCharter{
		PaperId: id,
		Bundle:  "data/processed/" + id,
		Pdf:     "data/raw/pdfs/" + id + ".pdf",
		Schema:  "schema/v001.yaml",
	}
}

func edited(edit func(*comparandav1.ExtractPaperCharter)) *comparandav1.ExtractPaperCharter {
	c := proto.Clone(fixtureCharter()).(*comparandav1.ExtractPaperCharter)
	edit(c)
	return c
}

// Register panics on a definition its workflow cannot run: one Validate refuses,
// a gate that does not parse, or a template naming a field the Charter lacks.
func TestExtractPaper_Register(t *testing.T) {
	operant.Register((&testsuite.WorkflowTestSuite{}).NewTestWorkflowEnvironment(), ExtractPaper)
}

// The brief names the artifact finish must carry, and the gate's command.
func ExampleExtractPaper() {
	brief, err := ExtractPaper.Agent.Prompt.Render(fixtureCharter())
	lines := strings.Split(brief, "\n")
	fmt.Println(lines[len(lines)-3])
	fmt.Println(lines[len(lines)-1], err)
	// Output:
	// Extraction file: /workspace/project/extractions/suntrupkrueger_2023_37789340.jsonl
	// cd /opt/comparanda && uv run --script scripts/extraction/run_extraction_build.py --project /workspace/project --paper-id suntrupkrueger_2023_37789340 --bundle /workspace/project/data/processed/suntrupkrueger_2023_37789340 --schema /workspace/project/schema/v001.yaml --finalize --script /workspace/project/extractions/.staging/suntrupkrueger_2023_37789340/scripts/build.py <nil>
}
