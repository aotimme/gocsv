package cmd

import (
	"flag"
	"io"
	"strconv"
)

type AutoincrementSubcommand struct {
	name    string
	seed    int
	prepend bool
}

func (sub *AutoincrementSubcommand) Name() string {
	return "autoincrement"
}
func (sub *AutoincrementSubcommand) Aliases() []string {
	return []string{"autoinc"}
}
func (sub *AutoincrementSubcommand) Description() string {
	return "Add a column of incrementing integers to a CSV."
}
func (sub *AutoincrementSubcommand) SetFlags(fs *flag.FlagSet) {
	fs.StringVar(&sub.name, "name", "ID", "Name of autoincrementing column")
	fs.IntVar(&sub.seed, "seed", 1, "Initial value of autoincrementing column")
	fs.BoolVar(&sub.prepend, "prepend", false, "Prepend the autoincrementing column (defaults to append)")
}

func (sub *AutoincrementSubcommand) Run(args []string) {
	inputCsvs := GetInputCsvsOrPanic(args, 1)
	outputCsv := NewOutputCsvFromInputCsv(inputCsvs[0])
	defer outputCsv.FlushOrPanic()
	sub.RunAutoincrement(inputCsvs[0], outputCsv)
}

func (sub *AutoincrementSubcommand) RunAutoincrement(inputCsv *InputCsv, outputCsvWriter OutputCsvWriter) {
	AutoIncrement(inputCsv, outputCsvWriter, sub.name, sub.seed, sub.prepend)
	err := inputCsv.Close()
	if err != nil {
		ExitWithError(err)
	}
}

func AutoIncrement(inputCsv *InputCsv, outputCsvWriter OutputCsvWriter, name string, seed int, prepend bool) {
	// Read and write header.
	header, err := inputCsv.Read()
	if err != nil {
		ExitWithError(err)
	}

	outRow := make([]string, len(header)+1)
	add := adder2(outRow, prepend)

	add(header, name)
	outputCsvWriter.Write(outRow)

	// Write rows with autoincrement.
	for inc := seed; ; inc++ {
		row, err := inputCsv.Read()
		if err != nil {
			if err == io.EOF {
				break
			} else {
				ExitWithError(err)
			}
		}
		add(row, strconv.Itoa(inc))
		outputCsvWriter.Write(outRow)
	}
}
