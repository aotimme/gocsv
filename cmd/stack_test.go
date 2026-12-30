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

	for _, tt := range []struct {
		name, header, want string
	}{
		{"renamed", "A,X,Y", `column 2 is "X", expected "B"`},
		{"missing", "A,B", `missing column 3 ("C")`},
		{"extra", "A,B,C,D", `unexpected column 4 ("D")`},
		{"renamed and shorter", "X,B", `column 1 is "X", expected "A"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			first := newTestInputCsv("A,B,C")
			second := newTestInputCsv("A,B,C")
			third := newTestInputCsv(tt.header)
			third.filename = "east/data.csv"

			defer func() {
				r := recover()
				want := `headers do not match in "east/data.csv": ` + tt.want
				if err, ok := r.(error); !ok || err.Error() != want {
					t.Errorf("got %v; want %q", r, want)
				}
			}()

			StackFiles([]*InputCsv{first, second, third}, "", nil)
		})
	}
}
