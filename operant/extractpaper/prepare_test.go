package extractpaper

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"

	execdv1 "github.com/metacensus/library-agents/gen/execd/v1"
	sandboxv1 "github.com/metacensus/library-agents/gen/sandbox/v1"
	sandboxmocks "github.com/metacensus/library-agents/mocks/sandbox/v1"

	fixture "github.com/metacensus/comparanda/operant"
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

func TestArchive(t *testing.T) {
	first, err := archive()
	if err != nil {
		t.Fatal(err)
	}
	second, _ := archive()
	if !bytes.Equal(first, second) {
		t.Error("two archives differ")
	}
	entries := map[string]string{}
	modes := map[string]int64{}
	tr := tar.NewReader(bytes.NewReader(first))
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(tr)
		entries[strings.TrimSuffix(h.Name, "/")], modes[strings.TrimSuffix(h.Name, "/")] = string(data), h.Mode
	}

	count := 0
	err = fs.WalkDir(fixture.Fixture, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || name == "." {
			return err
		}
		count++
		want, mode := "", int64(0o755)
		if !d.IsDir() {
			data, _ := fs.ReadFile(fixture.Fixture, name)
			want, mode = string(data), 0o644
		}
		if got, ok := entries[name]; !ok || got != want || modes[name] != mode {
			t.Errorf("%s: archived %v, %o; want %d bytes, %o", name, ok, modes[name], len(want), mode)
		}
		return nil
	})
	if err != nil || count != len(entries) {
		t.Errorf("walked %d of %d archived entries: %v", count, len(entries), err)
	}
	if _, ok := entries["project/schema/v001.yaml"]; !ok {
		t.Error("the archive lacks project/schema/v001.yaml")
	}
}

var errUnreachable = errors.New("sandbox unreachable")

func prepareWorkflow(ctx workflow.Context, charter *comparandav1.ExtractPaperCharter) error {
	return prepare(ctx, charter, &sandboxv1.Lease{TaskQueue: "sandbox-sb-1"})
}

func TestPrepare(t *testing.T) {
	exited := func(exit int32, output string) *sandboxv1.OutputResult {
		return &sandboxv1.OutputResult{State: &execdv1.State{Status: execdv1.Status_STATUS_EXITED, Exit: exit}, Output: output}
	}
	tests := []struct {
		name    string
		charter *comparandav1.ExtractPaperCharter
		// setupMock expects the sandbox's calls, and records what Send was given.
		setupMock func(env *testsuite.TestWorkflowEnvironment, commands *sandboxmocks.MockCommandsActivities, sent *[]*sandboxv1.SendArgs)
		wantSent  bool
		wantErr   string
	}{
		{
			name:    "error - a Charter the fixture lacks touches no sandbox",
			charter: edited(func(c *comparandav1.ExtractPaperCharter) { c.Schema = "schema/v002.yaml" }),
			wantErr: "BadCharter",
		},
		{
			name:    "error - a Run that fails",
			charter: fixtureCharter(),
			setupMock: func(_ *testsuite.TestWorkflowEnvironment, commands *sandboxmocks.MockCommandsActivities, _ *[]*sandboxv1.SendArgs) {
				commands.EXPECT().Run(mock.Anything, mock.Anything).
					Return(nil, temporal.NewNonRetryableApplicationError(errUnreachable.Error(), "", errUnreachable)).Once()
			},
			wantErr: errUnreachable.Error(),
		},
		{
			name:    "error - an unpack that exits non-zero",
			charter: fixtureCharter(),
			setupMock: func(_ *testsuite.TestWorkflowEnvironment, commands *sandboxmocks.MockCommandsActivities, sent *[]*sandboxv1.SendArgs) {
				commands.EXPECT().Run(mock.Anything, mock.Anything).Return(&sandboxv1.RunResult{Process: "p1", State: &execdv1.State{Status: execdv1.Status_STATUS_RUNNING}}, nil).Once()
				commands.EXPECT().Send(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, in *sandboxv1.SendInput) (*sandboxv1.OutputResult, error) {
					*sent = append(*sent, in.GetArgs())
					return exited(2, "tar: short read"), nil
				})
			},
			wantSent: true,
			wantErr:  "tar: short read",
		},
		{
			name:    "success - Sends join to the archive and the last closes stdin",
			charter: fixtureCharter(),
			setupMock: func(_ *testsuite.TestWorkflowEnvironment, commands *sandboxmocks.MockCommandsActivities, sent *[]*sandboxv1.SendArgs) {
				commands.EXPECT().Run(mock.Anything, mock.MatchedBy(func(in *sandboxv1.RunInput) bool {
					return in.GetArgs().GetCommand() == unpack && in.GetArgs().GetInteractive() && in.GetArgs().GetBackground()
				})).RunAndReturn(func(ctx context.Context, in *sandboxv1.RunInput) (*sandboxv1.RunResult, error) {
					if got := activity.GetInfo(ctx).TaskQueue; got != "sandbox-sb-1" {
						t.Errorf("Run on %q", got)
					}
					if env := in.GetArgs().GetEnv(); len(env) != 0 {
						t.Errorf("Run carries env %v, and the sandbox holds no token", env)
					}
					return &sandboxv1.RunResult{Process: "p1", State: &execdv1.State{Status: execdv1.Status_STATUS_RUNNING}}, nil
				}).Once()
				commands.EXPECT().Send(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, in *sandboxv1.SendInput) (*sandboxv1.OutputResult, error) {
					*sent = append(*sent, in.GetArgs())
					return &sandboxv1.OutputResult{State: &execdv1.State{Status: execdv1.Status_STATUS_RUNNING}, Cursor: int64(len(*sent))}, nil
				})
				commands.EXPECT().Output(mock.Anything, mock.MatchedBy(func(in *sandboxv1.OutputInput) bool {
					return in.GetArgs().GetProcess() == "p1" && in.GetSince() > 1
				})).Return(exited(0, ""), nil).Once()
			},
			wantSent: true,
		},
		{
			name:    "error - an unpack past its deadline is stopped, and fails for good",
			charter: fixtureCharter(),
			setupMock: func(env *testsuite.TestWorkflowEnvironment, commands *sandboxmocks.MockCommandsActivities, sent *[]*sandboxv1.SendArgs) {
				commands.EXPECT().Run(mock.Anything, mock.Anything).Return(&sandboxv1.RunResult{Process: "p1", State: &execdv1.State{Status: execdv1.Status_STATUS_RUNNING}}, nil).Once()
				commands.EXPECT().Send(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, in *sandboxv1.SendInput) (*sandboxv1.OutputResult, error) {
					*sent = append(*sent, in.GetArgs())
					return &sandboxv1.OutputResult{State: &execdv1.State{Status: execdv1.Status_STATUS_RUNNING}}, nil
				})
				// The one wait runs out at the deadline.
				env.OnActivity(sandboxv1.OutputActivityName, mock.Anything, mock.Anything).
					Return(&sandboxv1.OutputResult{State: &execdv1.State{Status: execdv1.Status_STATUS_RUNNING}}, nil).After(unpackDeadline).Once()
				commands.EXPECT().Stop(mock.Anything, mock.MatchedBy(func(in *sandboxv1.StopArgs) bool { return in.GetProcess() == "p1" })).
					Return(&sandboxv1.StopResult{}, nil).Once()
			},
			wantSent: true,
			wantErr:  "timed out after 10m (type: UnpackTimeout, retryable: false)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := (&testsuite.WorkflowTestSuite{}).NewTestWorkflowEnvironment()
			env.RegisterWorkflow(prepareWorkflow)
			commands := sandboxmocks.NewMockCommandsActivities(t)
			sandboxv1.RegisterCommandsActivities(env, commands)
			var sent []*sandboxv1.SendArgs
			if tt.setupMock != nil {
				tt.setupMock(env, commands, &sent)
			}

			env.ExecuteWorkflow(prepareWorkflow, tt.charter)
			err := env.GetWorkflowError()
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("prepare: %v, want it to name %q", err, tt.wantErr)
			}
			if tt.wantErr == "" && err != nil {
				t.Fatalf("prepare: %v", err)
			}

			if !tt.wantSent {
				return
			}
			var input strings.Builder
			for i, args := range sent {
				input.WriteString(args.GetInput())
				if args.GetEof() != (i == len(sent)-1) && tt.wantErr == "" {
					t.Errorf("send %d of %d: eof %v", i+1, len(sent), args.GetEof())
				}
			}
			tarball, _ := archive()
			if tt.wantErr == "" && input.String() != base64.StdEncoding.EncodeToString(tarball) {
				t.Errorf("sent %d bytes, not the archive", input.Len())
			}
		})
	}
}
