package main

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// recorder keeps the name of each workflow registered through it.
type recorder struct {
	worker.WorkflowRegistry
	names []string
}

func (r *recorder) RegisterWorkflowWithOptions(w interface{}, options workflow.RegisterOptions) {
	r.names = append(r.names, options.Name)
	r.WorkflowRegistry.RegisterWorkflowWithOptions(w, options)
}

// Register panics on a refused definition or a repeated name; panicking here beats panicking at startup.
func TestRegister(t *testing.T) {
	r := &recorder{WorkflowRegistry: (&testsuite.WorkflowTestSuite{}).NewTestWorkflowEnvironment()}
	register(r)
	require.Equal(t, []string{"ExtractPaper"}, r.names)
}
