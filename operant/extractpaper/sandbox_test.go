package extractpaper

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// base is the library's base image at a release tag, by digest; scripts/library-version.sh
// holds the tag to go.mod's library-agents version.
var base = regexp.MustCompile(`^FROM docker\.io/metacensus/sandbox-base:(v\d+\.\d+\.\d+)@sha256:[0-9a-f]{64}$`)

func TestSandboxDockerfile_HoldsWhatTheLibraryChartAssumes(t *testing.T) {
	raw, err := os.ReadFile("sandbox.Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	froms := regexp.MustCompile(`(?m)^FROM .*$`).FindAllString(string(raw), -1)
	tests := []struct {
		name  string
		holds bool
		want  string
	}{
		{"success - its one FROM is the library's base image at a release, by digest", len(froms) == 1 && base.MatchString(froms[0]), base.String()},
		{"success - it ends as the user that runs the commands", strings.HasSuffix(string(raw), "\nUSER sandbox\n"), "USER sandbox last"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.holds {
				t.Errorf("sandbox.Dockerfile lacks %s; its FROM lines are %q", tt.want, froms)
			}
		})
	}
}
