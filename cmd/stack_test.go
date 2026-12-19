package cmd

import (
	"testing"
)

func ExampleStack() {
	csv1 := newTestInputCsv(`
A,B
1,i
`)
	csv2 := newTestInputCsv(`
A,B
2,ii
`)

	StackFiles([]*InputCsv{csv1, csv2}, "", nil)

	// Output:
	// A,B
	// 1,i
	// 2,ii
}

func ExampleStack_groups() {
	csv1 := newTestInputCsv(`
A,B
1,i
`)
	csv2 := newTestInputCsv(`
A,B
2,ii
`)

	StackFiles([]*InputCsv{csv1, csv2}, "Group", []string{"a", "b"})

	// Output:
	// A,B,Group
	// 1,i,a
	// 2,ii,b
}

func TestStack_mismatchedHeaders(t *testing.T) {
	debug := DEBUG
	defer func() { DEBUG = debug }()

	DEBUG = true // ExitWithError, panic the raw error

	csv1 := newTestInputCsv(`
A,B
1,i
`)
	csv2 := newTestInputCsv(`
B,C
2,ii
`)

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic for mismatched headers")
		}
		err, ok := r.(error)
		if !ok || err.Error() != "headers do not match" {
			t.Errorf("got %v; want \"headers do not match\"", r)
		}
	}()

	StackFiles([]*InputCsv{csv1, csv2}, "", nil)
}
