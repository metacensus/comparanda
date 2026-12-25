//go:build integration

package e2e

import (
	"context"
	"fmt"
	"os"
	"testing"

	"go.temporal.io/sdk/worker"

	"github.com/metacensus/library-agents/e2e/harness"
	operant "github.com/metacensus/library-agents/lib/operant/v1"

	"github.com/metacensus/comparanda/operant/extractpaper"
)

var comparandaImage = os.Getenv("COMPARANDA_IMAGE")

func TestMain(m *testing.M) {
	if comparandaImage == "" {
		fmt.Fprintln(os.Stderr, "COMPARANDA_IMAGE is unset; make test-integration builds and sets it")
		os.Exit(1)
	}
	harness.Main(m, harness.App{
		Operants: func(w worker.WorkflowRegistry) {
			// The harness serves only its scripted provider, so the Operant runs on it.
			op := extractpaper.ExtractPaper
			op.Agent.Provider = "scripted"
			operant.Register(w, op)
		},
		Types: func(context.Context, harness.Env) ([]harness.Type, error) {
			return []harness.Type{{Name: extractpaper.SandboxType, Image: comparandaImage}}, nil
		},
	})
}
