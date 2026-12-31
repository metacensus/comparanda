package extractpaper

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"

	sandboxv1 "github.com/metacensus/library-agents/gen/sandbox/v1"
	sandboxmocks "github.com/metacensus/library-agents/mocks/sandbox/v1"

	comparandav1 "github.com/metacensus/comparanda/operant/gen/comparanda/v1"
)

func TestCheck(t *testing.T) {
	tests := []struct {
		name    string
		charter *comparandav1.ExtractPaperCharter
		wantErr string
	}{
		{name: "error - no paper", charter: edited(func(c *comparandav1.ExtractPaperCharter) { c.PaperId = "" }), wantErr: "paper_id"},
		{
			name: "error - a paper_id that smuggles a shell line through a cleaned bundle",
			charter: edited(func(c *comparandav1.ExtractPaperCharter) {
				c.PaperId = "x;id;y/../suntrupkrueger_2023_37789340"
				c.Bundle = "data/processed/suntrupkrueger_2023_37789340"
			}),
			wantErr: "paper_id",
		},
		{name: "error - a bundle of another paper", charter: edited(func(c *comparandav1.ExtractPaperCharter) { c.Bundle = "data/processed/other" }), wantErr: "bundle"},
		{
			name: "error - a paper the fixture lacks",
			charter: edited(func(c *comparandav1.ExtractPaperCharter) {
				c.PaperId, c.Bundle, c.Pdf = "other", "data/processed/other", "data/raw/pdfs/other.pdf"
			}),
			wantErr: "no data/processed/other",
		},
		{name: "error - a PDF of another paper", charter: edited(func(c *comparandav1.ExtractPaperCharter) { c.Pdf = "data/raw/pdfs/other.pdf" }), wantErr: "pdf"},
		{name: "error - an empty PDF", charter: edited(func(c *comparandav1.ExtractPaperCharter) { c.Pdf = "" }), wantErr: "pdf"},
		{name: "error - a schema leaving the root", charter: edited(func(c *comparandav1.ExtractPaperCharter) { c.Schema = "../schema/v001.yaml" }), wantErr: "not a path"},
		{name: "error - a schema the fixture lacks", charter: edited(func(c *comparandav1.ExtractPaperCharter) { c.Schema = "schema/v002.yaml" }), wantErr: "no schema/v002.yaml"},
		{name: "error - a schema outside schema/", charter: edited(func(c *comparandav1.ExtractPaperCharter) { c.Schema = c.Pdf }), wantErr: "not a file under schema/"},
		{name: "error - the schema directory itself", charter: edited(func(c *comparandav1.ExtractPaperCharter) { c.Schema = "schema" }), wantErr: "not a file under schema/"},
		{name: "success - the fixture's Charter", charter: fixtureCharter()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := check(tt.charter)
			switch {
			case tt.wantErr == "" && err != nil:
				t.Fatalf("check: %v", err)
			case tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)):
				t.Fatalf("check: %v, want it to name %q", err, tt.wantErr)
			}
		})
	}
}

var errUnreachable = errors.New("sandbox unreachable")

func prepareWorkflow(ctx workflow.Context, charter *comparandav1.ExtractPaperCharter) error {
	return prepare(ctx, charter, &sandboxv1.Handle{TaskQueue: "sandbox-sb-1"})
}

func TestPrepare(t *testing.T) {
	tests := []struct {
		name      string
		charter   *comparandav1.ExtractPaperCharter
		setupMock func(files *sandboxmocks.MockFileTransfersActivities, put *sync.Map)
		wantErr   string
	}{
		{
			name:    "error - a Charter the fixture lacks touches no sandbox",
			charter: edited(func(c *comparandav1.ExtractPaperCharter) { c.Schema = "schema/v002.yaml" }),
			wantErr: "BadCharter",
		},
		{
			name:    "error - a PutFile that fails",
			charter: fixtureCharter(),
			setupMock: func(files *sandboxmocks.MockFileTransfersActivities, _ *sync.Map) {
				files.EXPECT().PutFile(mock.Anything, mock.Anything).
					Return(nil, temporal.NewNonRetryableApplicationError(errUnreachable.Error(), "", errUnreachable)).Once()
			},
			wantErr: errUnreachable.Error(),
		},
		{
			name:    "success - every fixture file lands under /workspace on the sandbox's queue",
			charter: fixtureCharter(),
			setupMock: func(files *sandboxmocks.MockFileTransfersActivities, put *sync.Map) {
				files.EXPECT().PutFile(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, in *sandboxv1.PutFileInput) (*sandboxv1.PutFileResult, error) {
					if got := activity.GetInfo(ctx).TaskQueue; got != "sandbox-sb-1" {
						t.Errorf("PutFile on %q", got)
					}
					put.Store(in.GetPath(), in.GetData())
					return &sandboxv1.PutFileResult{}, nil
				})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := (&testsuite.WorkflowTestSuite{}).NewTestWorkflowEnvironment()
			env.RegisterWorkflow(prepareWorkflow)
			files := sandboxmocks.NewMockFileTransfersActivities(t)
			sandboxv1.RegisterFileTransfersActivities(env, files)
			var put sync.Map
			if tt.setupMock != nil {
				tt.setupMock(files, &put)
			}

			env.ExecuteWorkflow(prepareWorkflow, tt.charter)
			err := env.GetWorkflowError()
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("prepare: %v, want it to name %q", err, tt.wantErr)
			}
			if tt.wantErr == "" && err != nil {
				t.Fatalf("prepare: %v", err)
			}
			if tt.wantErr != "" {
				return
			}

			count := 0
			err = fs.WalkDir(fixture, ".", func(name string, d fs.DirEntry, err error) error {
				if err != nil || name == "." || d.IsDir() {
					return err
				}
				count++
				want, _ := fs.ReadFile(fixture, name)
				got, ok := put.Load(path.Join(root, name))
				if !ok || string(got.([]byte)) != string(want) {
					t.Errorf("%s: put %v, want %d bytes", name, ok, len(want))
				}
				return nil
			})
			n := 0
			put.Range(func(_, _ any) bool { n++; return true })
			if err != nil || n != count {
				t.Errorf("put %d of %d fixture files: %v", n, count, err)
			}
			if _, ok := put.Load("/workspace/project/schema/v001.yaml"); !ok {
				t.Error("the project lacks /workspace/project/schema/v001.yaml")
			}
		})
	}
}
