package extractpaper

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/proto"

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

func ExampleExtractPaper() {
	brief, err := ExtractPaper.Agent.Prompt.Render(fixtureCharter())
	lines := strings.Split(brief, "\n")
	fmt.Println(lines[len(lines)-3])
	fmt.Println(lines[len(lines)-1], err)
	// Output:
	// Extraction file: /workspace/project/extractions/suntrupkrueger_2023_37789340.jsonl
	// cd /opt/comparanda && uv run --script scripts/extraction/run_extraction_build.py --project /workspace/project --paper-id suntrupkrueger_2023_37789340 --bundle /workspace/project/data/processed/suntrupkrueger_2023_37789340 --schema /workspace/project/schema/v001.yaml --finalize --script /workspace/project/extractions/.staging/suntrupkrueger_2023_37789340/scripts/build.py <nil>
}
