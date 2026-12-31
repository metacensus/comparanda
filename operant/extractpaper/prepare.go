package extractpaper

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	sandboxv1 "github.com/metacensus/library-agents/gen/sandbox/v1"
	"github.com/metacensus/library-agents/lib/sandbox/v1/handle"

	comparandav1 "github.com/metacensus/comparanda/operant/gen/comparanda/v1"
)

const root = "/workspace"

// all: keeps the bundle's _provenance/, which embed would otherwise skip.
//
//go:embed all:testdata/fixture/project
var embedded embed.FS

// fixture is project/ under testdata/fixture, the tree ExtractPaper copies into
// the sandbox; drafts/ is not embedded.
var fixture, _ = fs.Sub(embedded, "testdata/fixture")

// paperID bounds what the gate's template puts in a shell line.
var paperID = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// prepare puts the fixture's project into the sandbox, which holds no token: the bytes are the worker's own.
func prepare(ctx workflow.Context, charter *comparandav1.ExtractPaperCharter, sandbox *sandboxv1.Handle) error {
	if err := check(charter); err != nil {
		return temporal.NewNonRetryableApplicationError(err.Error(), "BadCharter", nil)
	}
	// One file at a time, as handle.Put asks; Put makes the parents, and a retry overwrites.
	return fs.WalkDir(fixture, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || name == "." || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fixture, name)
		if err != nil {
			return err
		}
		return handle.Put(ctx, sandbox, path.Join(root, name), data)
	})
}

func check(charter *comparandav1.ExtractPaperCharter) error {
	if !paperID.MatchString(charter.GetPaperId()) {
		return fmt.Errorf("paper_id %q is not %s", charter.GetPaperId(), paperID)
	}
	if want := path.Join("data/processed", charter.GetPaperId()); charter.GetBundle() != want {
		return fmt.Errorf("bundle %q is not %s", charter.GetBundle(), want)
	}
	if want := path.Join("data/raw/pdfs", charter.GetPaperId()+".pdf"); charter.GetPdf() != want {
		return fmt.Errorf("pdf %q is not %s", charter.GetPdf(), want)
	}
	if !fs.ValidPath(charter.GetSchema()) {
		return fmt.Errorf("schema %q is not a path in the project", charter.GetSchema())
	}
	for _, p := range []string{charter.GetBundle(), charter.GetPdf(), charter.GetSchema()} {
		if _, err := fs.Stat(fixture, path.Join("project", p)); err != nil {
			return fmt.Errorf("the fixture has no %s", p)
		}
	}
	if info, err := fs.Stat(fixture, path.Join("project", charter.GetSchema())); err != nil || !strings.HasPrefix(charter.GetSchema(), "schema/") || !info.Mode().IsRegular() {
		return fmt.Errorf("schema %q is not a file under schema/", charter.GetSchema())
	}
	return nil
}
