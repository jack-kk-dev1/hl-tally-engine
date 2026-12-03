// Package buildinfo exposes build metadata for the tally engine.
//
// The Version constant lives in a file that "go generate" writes next to this
// one (zz_generated_buildinfo.go). That file is not committed.
package buildinfo

//go:generate go run ../../tools/genbuildinfo
