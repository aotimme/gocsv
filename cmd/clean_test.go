package cmd

import (
	"bufio"
	"strings"
	"testing"

	"github.com/aotimme/gocsv/csv"
)

func TestClean(t *testing.T) {
	testCases := []struct {
		name       string
		sub        CleanSubcommand
		data, want string
	}{
		{
			"defaults",
			CleanSubcommand{},
			"<BOM>A  ¶1  ¶2,ii ¶  ¶4,iv,four¶5,v,five,¶¶¶",
			"<BOM>A,,¶1,,¶2,ii,¶,,¶4,iv,four¶5,v,five¶",
		},
		{
			"strip BOM",
			CleanSubcommand{stripBom: true},
			"<BOM>A,B¶",
			"A,B¶",
		},
		{
			"add BOM",
			CleanSubcommand{addBom: true},
			"A,B¶",
			"<BOM>A,B¶",
		},
		{
			"no-trim",
			CleanSubcommand{noTrim: true},
			"A,B¶1,i¶2,ii¶ ¶ ¶",
			"A,B¶1,i¶2,ii¶,¶,¶",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ic := _newIC(pre(tc.data))

			got := captureOutput(func() {
				tc.sub.Clean(ic)
			})

			got, want := post(got), post(tc.want)

			if got != want {
				t.Errorf("\n got: %q\nwant: %q", got, want)
			}
		})
	}
}

// _newIC is like newTestInputCsv, but doesn't do any
// pre-processing/normaizing.
func _newIC(rawData string) *InputCsv {
	ic := new(InputCsv)
	ic.bufReader = bufio.NewReader(strings.NewReader(rawData))
	ic.reader = csv.NewReader(ic.bufReader)
	return ic
}
