// Package operant ships the ExtractPaper trial's fixture: one open-access paper,
// as a Comparanda project root under testdata/fixture/project.
//
// The letter states no arm's size, and the schema asks every row for n_total: a
// draft that asserts one is rejected with value_not_in_quote.
// testdata/fixture/drafts, never embedded, holds that draft and its repair.
package operant

import (
	"embed"
	"io/fs"
)

// all: keeps the bundle's _provenance/, which embed would otherwise skip.
//
//go:embed all:testdata/fixture/project
var embedded embed.FS

// Fixture holds project/, the tree ExtractPaper copies into the sandbox. fs.Sub
// fails only on an invalid path, and this one is constant.
var Fixture, _ = fs.Sub(embedded, "testdata/fixture")
