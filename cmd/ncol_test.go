package cmd

// ExampleGetNcol shows tha GetNcol does not force all rows
// to be same length.
func ExampleGetNcol() {
	ic := newTestInputCsv(`
A,
1,i
2,ii,two
`)

	GetNcol(ic)

	// Output:
	// 3
}
