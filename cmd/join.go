package cmd

import (
	"flag"
	"fmt"
	"io"
	"os"
)

type JoinSubcommand struct {
	columnsString string
	left          bool
	right         bool
	outer         bool
}

func (sub *JoinSubcommand) Name() string {
	return "join"
}
func (sub *JoinSubcommand) Aliases() []string {
	return []string{}
}
func (sub *JoinSubcommand) Description() string {
	return "Join two CSVs based on equality of elements in a column."
}
func (sub *JoinSubcommand) SetFlags(fs *flag.FlagSet) {
	fs.StringVar(&sub.columnsString, "columns", "", "Columns to join on")
	fs.StringVar(&sub.columnsString, "c", "", "Columns to join on (shorthand)")
	fs.BoolVar(&sub.left, "left", false, "Left join")
	fs.BoolVar(&sub.right, "right", false, "Right join")
	fs.BoolVar(&sub.outer, "outer", false, "Full outer join")
}

func (sub *JoinSubcommand) Run(args []string) {
	if sub.columnsString == "" {
		fmt.Fprintln(os.Stderr, "Missing required argument --columns")
		os.Exit(1)
	}
	numJoins := 0
	if sub.left {
		numJoins++
	}
	if sub.right {
		numJoins++
	}
	if sub.outer {
		numJoins++
	}
	if numJoins > 1 {
		fmt.Fprintln(os.Stderr, "Must only specify zero or one of --left, --right, or --outer")
		os.Exit(1)
	}
	columns := GetArrayFromCsvString(sub.columnsString)
	if len(columns) < 1 || len(columns) > 2 {
		fmt.Fprintln(os.Stderr, "Invalid argument for --columns")
		os.Exit(1)
	}
	if len(columns) == 1 {
		columns = append(columns, columns[0])
	}

	inputCsvs := GetInputCsvsOrPanic(args, 2)
	outputCsv := NewOutputCsvFromInputCsvs(inputCsvs)
	defer outputCsv.FlushOrPanic()

	if sub.left {
		LeftJoin(inputCsvs[0], inputCsvs[1], outputCsv, columns[0], columns[1])
	} else if sub.right {
		RightJoin(inputCsvs[0], inputCsvs[1], outputCsv, columns[0], columns[1])
	} else if sub.outer {
		OuterJoin(inputCsvs[0], inputCsvs[1], outputCsv, columns[0], columns[1])
	} else {
		InnerJoin(inputCsvs[0], inputCsvs[1], outputCsv, columns[0], columns[1])
	}
}

func InnerJoin(leftInputCsv, rightInputCsv *InputCsv, outputCsv OutputCsvWriter, leftColname, rightColname string) {
	leftHeader, err := leftInputCsv.Read()
	if err != nil {
		ExitWithError(err)
	}
	leftColIndex := GetIndexForColumnOrPanic(leftHeader, leftColname)

	rightCsv := NewInMemoryCsvFromInputCsv(rightInputCsv)
	rightColIndex := GetIndexForColumnOrPanic(rightCsv.header, rightColname)
	rightCsv.Index(rightColIndex)

	outRow := make([]string, len(leftHeader)+len(rightCsv.header))
	concat := concatter(outRow)

	// Write header.
	concat(leftHeader, rightCsv.header)
	outputCsv.Write(outRow)

	// Write inner-joined rows.
	for {
		row, err := leftInputCsv.Read()
		if err != nil {
			if err == io.EOF {
				break
			} else {
				ExitWithError(err)
			}
		}
		rightRows := rightCsv.GetRowsMatchingIndexedColumn(row[leftColIndex])
		if len(rightRows) > 0 {
			for _, rightRow := range rightRows {
				concat(row, rightRow)
				outputCsv.Write(outRow)
			}
		}
	}
}

func LeftJoin(leftInputCsv, rightInputCsv *InputCsv, outputCsv OutputCsvWriter, leftColname, rightColname string) {
	leftHeader, err := leftInputCsv.Read()
	if err != nil {
		ExitWithError(err)
	}
	leftColIndex := GetIndexForColumnOrPanic(leftHeader, leftColname)

	rightCsv := NewInMemoryCsvFromInputCsv(rightInputCsv)
	rightColIndex := GetIndexForColumnOrPanic(rightCsv.header, rightColname)
	rightCsv.Index(rightColIndex)

	emptyRightRow := make([]string, len(rightCsv.header))

	outRow := make([]string, len(leftHeader)+len(rightCsv.header))
	concat := concatter(outRow)

	// Write header.
	concat(leftHeader, rightCsv.header)
	outputCsv.Write(outRow)

	// Write left-joined rows.
	for {
		row, err := leftInputCsv.Read()
		if err != nil {
			if err == io.EOF {
				break
			} else {
				ExitWithError(err)
			}
		}
		rightRows := rightCsv.GetRowsMatchingIndexedColumn(row[leftColIndex])
		if len(rightRows) > 0 {
			for _, rightRow := range rightRows {
				concat(row, rightRow)
				outputCsv.Write(outRow)
			}
		} else {
			concat(row, emptyRightRow)
			outputCsv.Write(outRow)
		}
	}
}

func RightJoin(leftInputCsv, rightInputCsv *InputCsv, outputCsv OutputCsvWriter, leftColname, rightColname string) {
	rightHeader, err := rightInputCsv.Read()
	if err != nil {
		ExitWithError(err)
	}
	rightColIndex := GetIndexForColumnOrPanic(rightHeader, rightColname)

	leftCsv := NewInMemoryCsvFromInputCsv(leftInputCsv)
	leftColIndex := GetIndexForColumnOrPanic(leftCsv.header, leftColname)
	leftCsv.Index(leftColIndex)

	emptyLeftRow := make([]string, len(leftCsv.header))

	outRow := make([]string, len(leftCsv.header)+len(rightHeader))
	concat := concatter(outRow)

	// Write header.
	concat(leftCsv.header, rightHeader)
	outputCsv.Write(outRow)

	// Write right-joined rows.
	for {
		row, err := rightInputCsv.Read()
		if err != nil {
			if err == io.EOF {
				break
			} else {
				ExitWithError(err)
			}
		}
		leftRows := leftCsv.GetRowsMatchingIndexedColumn(row[rightColIndex])
		if len(leftRows) > 0 {
			for _, leftRow := range leftRows {
				concat(leftRow, row)
				outputCsv.Write(outRow)
			}
		} else {
			concat(emptyLeftRow, row)
			outputCsv.Write(outRow)
		}
	}
}

func OuterJoin(leftInputCsv, rightInputCsv *InputCsv, outputCsv OutputCsvWriter, leftColname, rightColname string) {
	// Basically do a left join and then append any rows from the right table
	// that weren't already included.

	leftHeader, err := leftInputCsv.Read()
	if err != nil {
		ExitWithError(err)
	}
	leftColIndex := GetIndexForColumnOrPanic(leftHeader, leftColname)

	rightCsv := NewInMemoryCsvFromInputCsv(rightInputCsv)
	rightColIndex := GetIndexForColumnOrPanic(rightCsv.header, rightColname)
	rightCsv.Index(rightColIndex)

	emptyLeftRow := make([]string, len(leftHeader))
	emptyRightRow := make([]string, len(rightCsv.header))

	// whether the row in the right column has been included already.
	rightIncludeStatus := make([]bool, len(rightCsv.rows))

	outRow := make([]string, len(leftHeader)+len(rightCsv.header))
	concat := concatter(outRow)

	// Write header.
	concat(leftHeader, rightCsv.header)
	outputCsv.Write(outRow)

	// Write left-joined rows.
	for {
		row, err := leftInputCsv.Read()
		if err != nil {
			if err == io.EOF {
				break
			} else {
				ExitWithError(err)
			}
		}
		rightRowIndices := rightCsv.GetRowIndicesMatchingIndexedColumn(row[leftColIndex])
		if len(rightRowIndices) > 0 {
			for _, rightRowIndex := range rightRowIndices {
				rightIncludeStatus[rightRowIndex] = true
				concat(row, rightCsv.rows[rightRowIndex])
				outputCsv.Write(outRow)
			}
		} else {
			concat(row, emptyRightRow)
			outputCsv.Write(outRow)
		}
	}

	// Write remaining right rows.
	for i, row := range rightCsv.rows {
		if rightIncludeStatus[i] {
			continue
		}
		concat(emptyLeftRow, row)
		outputCsv.Write(outRow)
	}
}

// concatter returns a func that concatenates
// input rows a and b into outRow.
func concatter(outRow []string) func(a, b []string) {
	return func(a, b []string) {
		copy(outRow, a)
		copy(outRow[len(a):], b)
	}
}
