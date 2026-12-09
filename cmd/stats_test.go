package cmd

const statsData = `
A,     B, C,   D,    E,          F,                   G
alpha, 1, 2.0, true, 2006-01-02, 2006-01-02 15:04:05,
`

func ExampleStats() {
	ic := newTestInputCsv(statsData)

	Stats(ic)

	// Output:
	// 1. A
	//   Type: string
	//   Number NULL: 0
	//   Unique values: 1
	//   Max length: 5
	//   1 most frequent values:
	//       alpha: 1
	// 2. B
	//   Type: int
	//   Number NULL: 0
	//   Min: 1
	//   Max: 1
	//   Sum: 1
	//   Mean: 1.000000
	//   Median: 1.000000
	//   Standard Deviation: NaN
	//   Unique values: 1
	//   1 most frequent values:
	//       1: 1
	// 3. C
	//   Type: float
	//   Number NULL: 0
	//   Min: 2.000000
	//   Max: 2.000000
	//   Sum: 2.000000
	//   Mean: 2.000000
	//   Median: 2.000000
	//   Standard Deviation: NaN
	//   Unique values: 1
	//   1 most frequent values:
	//       2.000000: 1
	// 4. D
	//   Type: boolean
	//   Number NULL: 0
	//   Number TRUE: 1
	//   Number FALSE: 0
	// 5. E
	//   Type: date
	//   Number NULL: 0
	//   Min: 2006-01-02
	//   Max: 2006-01-02
	//   Unique values: 1
	//   1 most frequent values:
	//       2006-01-02: 1
	// 6. F
	//   Type: datetime
	//   Number NULL: 0
	//   Min: 2006-01-02T15:04:05Z
	//   Max: 2006-01-02T15:04:05Z
	//   Unique values: 1
	//   1 most frequent values:
	//       2006-01-02T15:04:05Z: 1
	// 7. G
	//   Type: null
	//   Number NULL: 1
	// Number of rows: 1
}
