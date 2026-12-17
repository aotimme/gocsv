// go test ./cmd -bench=. -benchmem [-pauseSetupTimer -benchtime=1000x]
package cmd

import (
	"bufio"
	"encoding/csv"
	"flag"
	"io"
	"strings"
	"testing"
	"text/template"

	"github.com/Masterminds/sprig/v3"
	internalCsv "github.com/aotimme/gocsv/csv"
)

var pauseSetupTimerFlag = flag.Bool("pauseSetupTimer", false, `
	Pause the benchmark's timer during reader/writer setup
	for truer results, but increase the run time (~10x slower).

	Makes for slower benchmarks but reports fewer allocations
	and less memory: creating the reader and writer adds
	allocations and consumes memory.

	Consider using a small-ish benchtime (e.g., -benchtime=1000x)
	to run more quickly but still get true results for allocations
	and memory.
	`)

const benchData = `
A
0
1
2
3
4
5
6
7
8
9
`

func benchSetup(b *testing.B) (*InputCsv, *OutputCsv) {
	if *pauseSetupTimerFlag {
		b.StopTimer()
		defer b.StartTimer()
	}

	ic := new(InputCsv)
	ic.bufReader = bufio.NewReader(
		strings.NewReader(
			strings.TrimSpace(benchData)))
	ic.reader = internalCsv.NewReader(ic.bufReader)

	oc := new(OutputCsv)
	oc.csvWriter = csv.NewWriter(io.Discard)

	return ic, oc
}

func BenchmarkAdd(b *testing.B) {
	tmpl, _ := template.New("template").
		Funcs(sprig.FuncMap()).
		Parse("Row {{.index}}: {{.Number}} ({{.String}})")

	b.Run("prepend", func(b *testing.B) {
		for b.Loop() {
			ic, oc := benchSetup(b)
			AddColumn(ic, oc, tmpl, "foo", true)
		}
	})
	b.Run("append", func(b *testing.B) {
		for b.Loop() {
			ic, oc := benchSetup(b)
			AddColumn(ic, oc, tmpl, "foo", false)
		}
	})
}

func BenchmarkAutoInc(b *testing.B) {
	b.Run("prepend", func(b *testing.B) {
		for b.Loop() {
			ic, oc := benchSetup(b)
			AutoIncrement(ic, oc, "foo", 0, true)
		}
	})
	b.Run("append", func(b *testing.B) {
		for b.Loop() {
			ic, oc := benchSetup(b)
			AutoIncrement(ic, oc, "foo", 0, false)
		}
	})
}

func BenchmarkJoin(b *testing.B) {
	b.Run("left", func(b *testing.B) {
		for b.Loop() {
			ic1, oc := benchSetup(b)
			ic2, _ := benchSetup(b)
			LeftJoin(ic1, ic2, oc, "A", "A")
		}
	})
	b.Run("right", func(b *testing.B) {
		for b.Loop() {
			ic1, oc := benchSetup(b)
			ic2, _ := benchSetup(b)
			RightJoin(ic1, ic2, oc, "A", "A")
		}
	})
	b.Run("outer", func(b *testing.B) {
		for b.Loop() {
			ic1, oc := benchSetup(b)
			ic2, _ := benchSetup(b)
			OuterJoin(ic1, ic2, oc, "A", "A")
		}
	})
	b.Run("inner", func(b *testing.B) {
		for b.Loop() {
			ic1, oc := benchSetup(b)
			ic2, _ := benchSetup(b)
			InnerJoin(ic1, ic2, oc, "A", "A")
		}
	})
}

func BenchmarkUnique(b *testing.B) {
	b.Run("sorted count", func(b *testing.B) {
		for b.Loop() {
			ic, oc := benchSetup(b)
			UniqueifySortedWithCount(ic, oc, []string{"A"})
		}
	})
	b.Run("unsorted count", func(b *testing.B) {
		for b.Loop() {
			ic, oc := benchSetup(b)
			UniqueifyUnsortedWithCount(ic, oc, []string{"A"})
		}
	})
}
