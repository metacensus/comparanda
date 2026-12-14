package extractpaper

import (
	"archive/tar"
	"bytes"
	"encoding/base64"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	execdv1 "github.com/metacensus/library-agents/gen/execd/v1"
	sandboxv1 "github.com/metacensus/library-agents/gen/sandbox/v1"

	fixture "github.com/metacensus/comparanda/operant"
	comparandav1 "github.com/metacensus/comparanda/operant/gen/comparanda/v1"
)

const (
	// unpack clears the project first, so a retry after a partial unpack starts clean.
	unpack      = "rm -rf /workspace/project && base64 -d | tar -x -C /workspace"
	piece       = 256 << 10
	waitSeconds = 600
)

// paperID bounds what the gate's template puts in a shell line.
var paperID = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// prepare copies the fixture's project into the sandbox, which holds no token:
// the bytes are the worker's own. The engine is the image's, at /opt/comparanda.
func prepare(ctx workflow.Context, charter *comparandav1.ExtractPaperCharter, lease *sandboxv1.Lease) error {
	if err := check(charter); err != nil {
		return temporal.NewNonRetryableApplicationError(err.Error(), "BadCharter", nil)
	}
	tarball, err := archive()
	if err != nil {
		return err
	}
	encoded := base64.StdEncoding.EncodeToString(tarball)

	queue := lease.GetTaskQueue()
	run, err := sandboxv1.Run(ctx, &sandboxv1.RunInput{Args: &sandboxv1.RunArgs{Command: unpack, Interactive: true, Background: true}},
		sandboxv1.NewRunActivityOptions().WithTaskQueue(queue))
	if err != nil {
		return err
	}
	state, cursor, output := run.GetState(), run.GetCursor(), []string{run.GetOutput()}
	for len(encoded) > 0 {
		n := min(piece, len(encoded))
		sent, err := sandboxv1.Send(ctx, &sandboxv1.SendInput{Args: &sandboxv1.SendArgs{Process: run.GetProcess(), Input: encoded[:n], Eof: n == len(encoded)}, Since: cursor},
			sandboxv1.NewSendActivityOptions().WithTaskQueue(queue))
		if err != nil {
			return err
		}
		state, cursor, encoded = sent.GetState(), sent.GetCursor(), encoded[n:]
		output = append(output, sent.GetOutput())
	}
	for state.GetStatus() == execdv1.Status_STATUS_RUNNING {
		o, err := sandboxv1.Output(ctx, &sandboxv1.OutputInput{Args: &sandboxv1.OutputArgs{Process: run.GetProcess(), Wait: waitSeconds}, Since: cursor},
			sandboxv1.NewOutputActivityOptions().WithTaskQueue(queue))
		if err != nil {
			return err
		}
		state, cursor = o.GetState(), o.GetCursor()
		output = append(output, o.GetOutput())
	}
	if state.GetStatus() != execdv1.Status_STATUS_EXITED || state.GetExit() != 0 {
		return fmt.Errorf("unpacking the fixture: %s", strings.Join(output, "\n"))
	}
	return nil
}

// check refuses a Charter the fixture does not serve.
func check(charter *comparandav1.ExtractPaperCharter) error {
	if !paperID.MatchString(charter.GetPaperId()) {
		return fmt.Errorf("paper_id %q is not %s", charter.GetPaperId(), paperID)
	}
	if want := path.Join("data/processed", charter.GetPaperId()); charter.GetBundle() != want {
		return fmt.Errorf("bundle %q is not %s", charter.GetBundle(), want)
	}
	for _, p := range []string{charter.GetBundle(), charter.GetPdf(), charter.GetSchema()} {
		if !fs.ValidPath(p) {
			return fmt.Errorf("%q is not a path in the project", p)
		}
		if _, err := fs.Stat(fixture.Fixture, path.Join("project", p)); err != nil {
			return fmt.Errorf("the fixture has no %s", p)
		}
	}
	return nil
}

// archive is the fixture's project/ as one tar, the same bytes every time, files writable.
func archive() ([]byte, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	err := fs.WalkDir(fixture.Fixture, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || name == "." {
			return err
		}
		if d.IsDir() {
			return tw.WriteHeader(&tar.Header{Name: name + "/", Typeflag: tar.TypeDir, Mode: 0o755})
		}
		data, err := fs.ReadFile(fixture.Fixture, name)
		if err != nil {
			return err
		}
		if err := tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(data))}); err != nil {
			return err
		}
		_, err = tw.Write(data)
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
