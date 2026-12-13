package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
)

func main() {
	// Read file and skip five header-ish lines from benchmark:
	// goos, goarch, etc...
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	kinds := []string{"sec/op", "B/op", "allocs/op"}
	chunks := bytes.Split(b, []byte(",,"))
	if len(chunks) != len(kinds) {
		log.Fatalf("got %d chunks; want %d", len(chunks), len(kinds))
	}

	buf := new(bytes.Buffer)
	w := tabwriter.NewWriter(buf, 0, 0, 2, ' ', 0)

	for i, chunk := range chunks {
		reader := csv.NewReader(bytes.NewReader(chunk))
		records, err := reader.ReadAll()
		if err != nil {
			log.Fatal(err)
		}

		if records[0][1] == "bench_a_main.txt" {
			records = records[1:]
		}

		header := records[0]
		kind := header[1]
		if kind != kinds[i] {
			log.Fatalf("got kind %v; want %v", kind, kinds[i])
		}

		fmt.Fprintf(w, "\tmain\tissue-101\t\n")
		fmt.Fprintf(w, "Benchmark\t%s\t%s\tΔ\n", kind, kind)

		for _, x := range records[1:] {
			var (
				f1, _ = strconv.ParseFloat(x[1], 64)
				f2, _ = strconv.ParseFloat(x[2], 64)
				delta = f2 - f1

				rowFormat string
			)

			switch kind {
			case "sec/op":
				rowFormat = "%s\t% .2e\t% .2e\t% .2e\n"
			default:
				rowFormat = "%s\t% 5g\t% 5g\t% 5g\n"

			}

			fmt.Fprintf(w, rowFormat, x[0], f1, f2, delta)
		}
	}
	w.Flush()

	s := buf.String()

	// reIntermediateHeader := regexp.MustCompile("(\n +main)")

	s = strings.ReplaceAll(s, "\n                         main", "\n\n                         main")
	fmt.Println(s)
}
