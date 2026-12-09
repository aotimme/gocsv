package cmd

func ExampleGetNrow() {
	ic := newTestInputCsv(`
A,B
1,i
2,ii
`)

	GetNrow(ic)

	// Output:
	// 2
}
