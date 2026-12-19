package cmd

const describeData = `
A,     B, C,   D,    E,          F,                   G
alpha, 1, 2.0, true, 2006-01-02, 2006-01-02 15:04:05,
`

func ExampleDescribeCsv() {
	ic := newTestInputCsv(describeData)

	DescribeCsv(ic)

	// Output:
	// Dimensions:
	//   Rows: 1
	//   Columns: 7
	// Columns:
	//   1: A
	//     Type: string
	//   2: B
	//     Type: int
	//   3: C
	//     Type: float
	//   4: D
	//     Type: boolean
	//   5: E
	//     Type: date
	//   6: F
	//     Type: datetime
	//   7: G
	//     Type: null
}
