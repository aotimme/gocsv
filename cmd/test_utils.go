package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/aotimme/gocsv/csv"
)

// newTestInputCsv creates an InputCsv around a string of
// CSV data by trimming leading and trailing spaces from data,
// and trimming leading spaces for each field.  Allows for
// aligned CSV, like:
//
//	A,  B,    C,  D
//	ix, nine,  9, foo
//	x,  ten,  10, bar
func newTestInputCsv(data string) *InputCsv {
	ic := new(InputCsv)
	ic.bufReader = bufio.NewReader(strings.NewReader(strings.TrimSpace(data)))
	ic.reader = csv.NewReader(ic.bufReader)
	ic.reader.TrimLeadingSpace = true // normalize any aligned columns
	return ic
}

type testOutputCsv struct {
	rows [][]string
}

func (toc *testOutputCsv) Write(row []string) error {
	newRow := make([]string, len(row))
	copy(newRow, row)
	toc.rows = append(toc.rows, newRow)
	return nil
}

func assertRowsEqual(expectedRows, actualRows [][]string) error {
	if len(expectedRows) != len(actualRows) {
		return fmt.Errorf("expected %d rows but got %d", len(expectedRows), len(actualRows))
	}
	for i, row := range expectedRows {
		if len(row) != len(actualRows[i]) {
			return fmt.Errorf("expected row %d to have %d entries but got %d", i, len(row), len(actualRows[i]))
		}
		for j, cell := range row {
			if cell != actualRows[i][j] {
				return fmt.Errorf("expected %s in cell (%d, %d) but got %s", cell, i, j, actualRows[i][j])
			}
		}
	}
	return nil
}

// pre converts notional CSV, like "<BOM>A,B ¶1,i ¶2,ii ¶",
// to full CSV:
//
//	\ufeffA,B
//	1,i
//	2,ii
//
// Note: post(pre(s)) may not equal s.
func pre(s string) string {
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "¶", "\n")
	s = strings.ReplaceAll(s, "<BOM>", BOM_STRING)
	return s
}

// post converts full CSV, like:
//
//	\ufeffA,B
//	1,i
//	2,ii
//
// to notional CSV, "<BOM>A,B¶1,i¶2,ii¶".
//
// Note: post(pre(s)) may not equal s.
func post(s string) string {
	s = strings.ReplaceAll(s, "\n", "¶")
	s = strings.ReplaceAll(s, BOM_STRING, "<BOM>")
	return s
}

// captureOutput allows us to capture the output of a
// subcommand for testing, like:
//
//	ic := newTestInputCsv(data)
//	sub := CleanSubcommand{addBom: true}
//	captureOutput(func() {
//		sub.Clean(ic)
//	})
//
// Source - https://stackoverflow.com/a/77151975
// Posted by Jeff Learman, modified by community. See post 'Timeline' for change history
// Retrieved 2026-12-09, License - CC BY-SA 4.0
func captureOutput(f func()) string {
	orig := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	f()
	os.Stdout = orig
	w.Close()
	out, _ := io.ReadAll(r)
	return string(out)
}
