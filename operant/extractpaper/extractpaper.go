// Package extractpaper holds the ExtractPaper Operant: one Agent extracts a
// paper's evidence into a Comparanda project, and the engine's own build gates it.
package extractpaper

import (
	_ "embed"

	agent "github.com/metacensus/library-agents/lib/agent/v1"
	operant "github.com/metacensus/library-agents/lib/operant/v1"

	comparandav1 "github.com/metacensus/comparanda/operant/gen/comparanda/v1"
)

// SandboxType is the sandbox type ExtractPaper runs on, its image built from
// sandbox.Dockerfile.
const SandboxType = "comparanda"

//go:embed prompt.md
var fixed string

const build = "cd /opt/comparanda && uv run --script scripts/extraction/run_extraction_build.py" +
	" --project /workspace/project --paper-id {{.PaperId}} --bundle /workspace/project/{{.Bundle}}" +
	" --schema /workspace/project/{{.Schema}} --finalize" +
	" --script /workspace/project/extractions/.staging/{{.PaperId}}/scripts/build.py"

var ExtractPaper = operant.Operant[*comparandav1.ExtractPaperCharter, *comparandav1.Extraction]{
	Name: "ExtractPaper",
	Agent: agent.Def{
		Provider: "anthropic",
		Model:    "claude-sonnet-5-5",
		Sandbox:  SandboxType,
		Tools:    []agent.Toolset{agent.Command, agent.Filesystem},
		Prompt: agent.Prompt{
			Fixed: fixed,
			Charter: "Extract paper {{.PaperId}}, in the project at /workspace/project.\n" +
				"Bundle: {{.Bundle}}\nPDF: {{.Pdf}}\nSchema: {{.Schema}}\n" +
				"Extraction file: /workspace/project/extractions/{{.PaperId}}.jsonl\n" +
				"Gate:\n" + build,
		},
	},
	Prepare: prepare,
	Conclude: []operant.Stage[*comparandav1.ExtractPaperCharter, *comparandav1.Extraction]{{
		Gates: []operant.Gate[*comparandav1.ExtractPaperCharter, *comparandav1.Extraction]{operant.Command[*comparandav1.ExtractPaperCharter, *comparandav1.Extraction]("extraction build", build)},
	}},
}
