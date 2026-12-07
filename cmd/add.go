package cmd

import (
	"bytes"
	"flag"
	"io"
	"slices"
	"strconv"
	"text/template"

	"github.com/Masterminds/sprig/v3"
)

type AddSubcommand struct {
	name     string
	template string
	prepend  bool
}

func (sub *AddSubcommand) Name() string {
	return "add"
}
func (sub *AddSubcommand) Aliases() []string {
	// Adding "template" and "tmpl" for backwards compatibility
	return []string{"template", "tmpl"}
}
func (sub *AddSubcommand) Description() string {
	return "Add a column to a CSV."
}
func (sub *AddSubcommand) SetFlags(fs *flag.FlagSet) {
	fs.StringVar(&sub.name, "name", "", "Name of new column")
	fs.StringVar(&sub.name, "n", "", "Name of new column (shorthand)")
	fs.StringVar(&sub.template, "template", "", "Template for the new column")
	fs.StringVar(&sub.template, "t", "", "Template for the new column (shorthand)")
	fs.BoolVar(&sub.prepend, "prepend", false, "Prepend the new column (defaults to append)")
}

func (sub *AddSubcommand) Run(args []string) {
	inputCsvs := GetInputCsvsOrPanic(args, 1)
	outputCsv := NewOutputCsvFromInputCsv(inputCsvs[0])
	defer outputCsv.FlushOrPanic()
	sub.RunAdd(inputCsvs[0], outputCsv)
}

func (sub *AddSubcommand) RunAdd(inputCsv *InputCsv, outputCsvWriter OutputCsvWriter) {
	tmpl, err := template.New("template").Funcs(sprig.FuncMap()).Parse(sub.template)
	if err != nil {
		ExitWithError(err)
	}
	AddColumn(inputCsv, outputCsvWriter, tmpl, sub.name, sub.prepend)
	err = inputCsv.Close()
	if err != nil {
		ExitWithError(err)
	}
}

func AddColumn(inputCsv *InputCsv, outputCsvWriter OutputCsvWriter, tmpl *template.Template, name string, prepend bool) {
	add := func(row []string, s string) []string {
		switch prepend {
		case true:
			row = slices.Insert(row, 0, s)
		default:
			row = append(row, s)
		}
		return row
	}

	// Read and write header.
	header, err := inputCsv.Read()
	if err != nil {
		ExitWithError(err)
	}
	outputCsvWriter.Write(add(header, name))

	// Create the holding map for the template data.
	templateData := make(map[string]string)

	// Write rows with template.
	for index := 1; ; index++ {
		templateData["index"] = strconv.Itoa(index)

		row, err := inputCsv.Read()
		if err != nil {
			if err == io.EOF {
				break
			} else {
				ExitWithError(err)
			}
		}

		for i, elem := range row {
			templateData[header[i]] = elem
		}

		var rendered bytes.Buffer
		err = tmpl.Execute(&rendered, templateData)
		if err != nil {
			ExitWithError(err)
		}

		newElem := rendered.String()
		outputCsvWriter.Write(add(row, newElem))
	}
}
