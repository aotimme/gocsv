package cmd

import (
	"slices"
	"testing"
)

const (
	left = `
A, B
1, i
2, ii
3, iii`

	right = `
B,   C
ii,  two
iii, three
iv,  four`
)

func ExampleInnerJoin() {
	left, right := newTestInputCsv(left), newTestInputCsv(right)
	oc := NewOutputCsv()
	defer oc.FlushOrPanic()

	InnerJoin(left, right, oc, "B", "B")

	// Output:
	// A,B,B,C
	// 2,ii,ii,two
	// 3,iii,iii,three
}

func ExampleOuterJoin() {
	left, right := newTestInputCsv(left), newTestInputCsv(right)
	oc := NewOutputCsv()
	defer oc.FlushOrPanic()

	OuterJoin(left, right, oc, "B", "B")

	// Output:
	// A,B,B,C
	// 1,i,,
	// 2,ii,ii,two
	// 3,iii,iii,three
	// ,,iv,four
}

func ExampleLeftJoin() {
	left, right := newTestInputCsv(left), newTestInputCsv(right)
	oc := NewOutputCsv()
	defer oc.FlushOrPanic()

	LeftJoin(left, right, oc, "B", "B")

	// Output:
	// A,B,B,C
	// 1,i,,
	// 2,ii,ii,two
	// 3,iii,iii,three
}

func ExampleRightJoin() {
	left, right := newTestInputCsv(left), newTestInputCsv(right)
	oc := NewOutputCsv()
	defer oc.FlushOrPanic()

	RightJoin(left, right, oc, "B", "B")

	// Output:
	// A,B,B,C
	// 2,ii,ii,two
	// 3,iii,iii,three
	// ,,iv,four
}

func TestJoin_concatter(t *testing.T) {
	headerA := []string{"A", "B"}
	headerB := []string{"C", "D"}

	outRow := make([]string, len(headerA)+len(headerB))
	concat := concatter(outRow)

	concat(headerA, headerB)

	want := append(headerA, headerB...)
	if !slices.Equal(outRow, want) {
		t.Errorf("\theader:\tgot %v; want %v", outRow, want)
	}

	rowA := []string{"1", "2"}
	rowB := []string{"3", "4"}

	concat(rowA, rowB)

	want = append(rowA, rowB...)
	if !slices.Equal(outRow, want) {
		t.Errorf("\trow:\tgot %v; want %v", outRow, want)
	}
}
