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

func TestJoin_concat(t *testing.T) {
	foo := []string{"1", "2"}
	bar := []string{"3", "4"}

	testCases := []struct {
		a, b []string
		want []string
	}{
		{foo, bar, []string{"1", "2", "3", "4"}},
		{bar, foo, []string{"3", "4", "1", "2"}},
	}

	for _, tc := range testCases {
		outRow := make([]string, len(tc.a)+len(tc.b))
		concat(outRow, tc.a, tc.b)

		if !slices.Equal(outRow, tc.want) {
			t.Errorf("a=%v b=%v, got %v; want %v", tc.a, tc.b, outRow, tc.want)
		}
	}
}
