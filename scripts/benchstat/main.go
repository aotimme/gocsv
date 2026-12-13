package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	// Read file and skip five header-ish lines from benchmark:
	// goos, goarch, etc...
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	kinds := []string{"B/op", "allocs/op"}
	chunks := bytes.Split(b, []byte(",,"))[1:]
	if len(chunks) != len(kinds) {
		log.Fatalf("got %d chunks; want %d", len(chunks), len(kinds))
	}

	sb := strings.Builder{}
	sb.WriteString("<table>")

	buf := &bytes.Buffer{}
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

		fmt.Fprintf(
			buf,
			`
			 <thead>
			 <tr>
			 <th></th>
			 <th>main</th>
			 <th>branch</th>
			 <th></th>
			 </tr>
			 </thead>
			 <thead>
			 <tr>
		     <th>Benchmark</th>
			 <th>%s</th>
		     <th>%s</th>
		     <th>Δ </th>
		     </tr>
			 </thead>`,
			kind, kind,
		)

		buf.WriteString("<tbody>")
		for _, x := range records[1:] {
			var (
				f1, _ = strconv.ParseFloat(x[1], 64)
				f2, _ = strconv.ParseFloat(x[2], 64)
				delta = f2 - f1

				rowFormat = `<tr>
							<td>              %s       </td>
							<td align="right">%g</td>
							<td align="right">%g</td>
							<td align="right">%g</td>
							</tr>`
			)

			if kind == "sec/op" {
				rowFormat = strings.ReplaceAll(rowFormat, "%g", "%.7f")
			}

			fmt.Fprintf(buf, rowFormat, x[0], f1, f2, delta)
		}
		buf.WriteString("</tbody>")

		sb.WriteString(buf.String())

		buf.Reset()
	}

	sb.WriteString("</table>")

	fmt.Println(sb.String())
}
