package cmd

const dimensionsData = `
A,B
1,i
2,ii
3,iii
`

func ExampleGetDimensions_asText() {
	ic := newTestInputCsv(dimensionsData)

	GetDimensions(ic, false)
	// Output:
	// Dimensions:
	//   Rows: 3
	//   Columns: 2
}

func ExampleGetDimensions_asCsv() {
	ic := newTestInputCsv(dimensionsData)

	GetDimensions(ic, true)
	// Output:
	// Dimension,Size
	// Rows,3
	// Columns,2
}
