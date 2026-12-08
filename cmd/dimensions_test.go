package cmd

const data = `
A,B
1,i
2,ii
3,iii
`

func ExampleGetDimensions_asText() {
	ic := newTestInputCsv(data)

	GetDimensions(ic, false)
	// Output:
	// Dimensions:
	//   Rows: 3
	//   Columns: 2
}

func ExampleGetDimensions_asCsv() {
	ic := newTestInputCsv(data)

	GetDimensions(ic, true)
	// Output:
	// Dimension,Size
	// Rows,3
	// Columns,2
}
