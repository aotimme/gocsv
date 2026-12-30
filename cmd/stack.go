package cmd

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

type StackSubcommand struct {
	groupName    string
	groupsString string
	useFilenames bool
}

func (sub *StackSubcommand) Name() string {
	return "stack"
}
func (sub *StackSubcommand) Aliases() []string {
	return []string{}
}
func (sub *StackSubcommand) Description() string {
	return "Stack multiple CSVs into one CSV."
}
func (sub *StackSubcommand) SetFlags(fs *flag.FlagSet) {
	fs.StringVar(&sub.groupName, "group-name", "", "Name of the column for grouping")
	fs.StringVar(&sub.groupsString, "groups", "", "Group to display for each file")
	fs.BoolVar(&sub.useFilenames, "filenames", false, "Use the filename for groups")
}

func (sub *StackSubcommand) Run(args []string) {
	filenames := args

	hasSpecifiedGroups := sub.groupsString != ""
	if hasSpecifiedGroups && sub.useFilenames {
		ExitWithError(errors.New("cannot specify both --filename and --groups"))
	}

	shouldAppendGroup := hasSpecifiedGroups || sub.useFilenames

	var groups []string
	if hasSpecifiedGroups {
		groups = GetArrayFromCsvString(sub.groupsString)
	} else if sub.useFilenames {
		groups = filenames
	}

	if shouldAppendGroup && len(filenames) != len(groups) {
		ExitWithError(errors.New("number of files and groups are not equal"))
	}

	var groupColumnName string
	if sub.groupName != "" {
		groupColumnName = sub.groupName
	} else if sub.useFilenames {
		groupColumnName = "File"
	} else if shouldAppendGroup {
		groupColumnName = "Group"
	} else {
		groupColumnName = ""
	}

	inputCsvs := GetInputCsvsOrPanic(filenames, -1)
	StackFiles(inputCsvs, groupColumnName, groups)
}

func checkStackHeader(want, got []string) error {
	for i := range min(len(want), len(got)) {
		if got[i] != want[i] {
			return fmt.Errorf("column %d is %q, expected %q", i+1, got[i], want[i])
		}
	}
	if len(got) < len(want) {
		return fmt.Errorf("missing column %d (%q)", len(got)+1, want[len(got)])
	}
	if len(got) > len(want) {
		return fmt.Errorf("unexpected column %d (%q)", len(want)+1, got[len(want)])
	}
	return nil
}

func StackFiles(inputCsvs []*InputCsv, groupName string, groups []string) {
	shouldAppendGroup := groupName != ""
	outputCsv := NewOutputCsvFromInputCsvs(inputCsvs)
	defer outputCsv.FlushOrPanic()

	// Check that the headers match
	headers := make([][]string, len(inputCsvs))
	for i, inputCsv := range inputCsvs {
		header, err := inputCsv.Read()
		if err != nil {
			ExitWithError(err)
		}
		headers[i] = header
	}
	firstHeader := headers[0]
	for i := 1; i < len(headers); i++ {
		if err := checkStackHeader(firstHeader, headers[i]); err != nil {
			ExitWithError(fmt.Errorf("headers do not match in %q: %w", inputCsvs[i].Filename(), err))
		}
	}
	if shouldAppendGroup {
		firstHeader = append(firstHeader, groupName)
	}
	outputCsv.Write(firstHeader)

	// Go through the files
	for i, inputCsv := range inputCsvs {
		for {
			row, err := inputCsv.Read()
			if err != nil {
				if err == io.EOF {
					break
				} else {
					ExitWithError(err)
				}
			}
			if shouldAppendGroup {
				row = append(row, groups[i])
			}
			outputCsv.Write(row)
		}
	}
}
