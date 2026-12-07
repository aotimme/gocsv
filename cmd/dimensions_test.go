package cmd

import (
	"bufio"
	"strings"

	"github.com/aotimme/gocsv/csv"
)

const data = `A,B
1,i
2,ii
3,iii
`

func ExampleGetDimensions_asText() {
	ic := new(InputCsv)
	ic.bufReader = bufio.NewReader(strings.NewReader(data))
	ic.reader = csv.NewReader(ic.bufReader)

	GetDimensions(ic, false)
	// Output:
	// Dimensions:
	//   Rows: 3
	//   Columns: 2
}

func ExampleGetDimensions_asCsv() {
	ic := new(InputCsv)
	ic.bufReader = bufio.NewReader(strings.NewReader(data))
	ic.reader = csv.NewReader(ic.bufReader)

	GetDimensions(ic, true)
	// Output:
	// Dimension,Size
	// Rows,3
	// Columns,2
}
