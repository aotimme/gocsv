package cmd

import (
	"bufio"
	"encoding/csv"
	"io"
	"strings"
	"testing"
	"text/template"

	"github.com/Masterminds/sprig/v3"
	internalCsv "github.com/aotimme/gocsv/csv"
)

const benchData = `
A,B,C,D,E
1,2,3,4,5
a,b,c,d,e
1,2,3,4,5
a,b,c,d,e
1,2,3,4,5
a,b,c,d,e
1,2,3,4,5
a,b,c,d,e
1,2,3,4,5
a,b,c,d,e
`

func benchSetup(b *testing.B) (*InputCsv, *OutputCsv) {
	b.StopTimer()
	defer b.StartTimer()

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

// func BenchmarkJoin(b *testing.B) {
// 	b.Run("left", func(b *testing.B) {
// 		for b.Loop() {
// 			ic1, oc := benchSetup(b)
// 			ic2, _ := benchSetup(b)
// 			LeftJoin(ic1, ic2, oc, "A", "A")
// 		}
// 	})
// 	b.Run("right", func(b *testing.B) {
// 		for b.Loop() {
// 			ic1, oc := benchSetup(b)
// 			ic2, _ := benchSetup(b)
// 			RightJoin(ic1, ic2, oc, "A", "A")
// 		}
// 	})
// 	b.Run("outer", func(b *testing.B) {
// 		for b.Loop() {
// 			ic1, oc := benchSetup(b)
// 			ic2, _ := benchSetup(b)
// 			OuterJoin(ic1, ic2, oc, "A", "A")
// 		}
// 	})
// 	b.Run("inner", func(b *testing.B) {
// 		for b.Loop() {
// 			ic1, oc := benchSetup(b)
// 			ic2, _ := benchSetup(b)
// 			InnerJoin(ic1, ic2, oc, "A", "A")
// 		}
// 	})
// }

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
