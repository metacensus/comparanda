//go:build integration

package e2e

import (
	"context"
	"os"
	"testing"

	"go.temporal.io/sdk/worker"

	"github.com/metacensus/library-agents/e2e/harness"
	operant "github.com/metacensus/library-agents/lib/operant/v1"

	"github.com/metacensus/comparanda/operant/extractpaper"
)

// make test-integration builds the comparanda image and sets COMPARANDA_IMAGE.
func TestMain(m *testing.M) {
	harness.Main(m, harness.App{
		Operants: func(w worker.WorkflowRegistry) { operant.Register(w, extractpaper.ExtractPaper) },
		Types: func(context.Context, harness.Env) ([]harness.Type, error) {
			return []harness.Type{{Name: extractpaper.SandboxType, Image: os.Getenv("COMPARANDA_IMAGE")}}, nil
		},
	})
}
