package cmd

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

type SqlSubcommand struct {
	queryString string
	filePath    string
}

func (sub *SqlSubcommand) Name() string {
	return "sql"
}
func (sub *SqlSubcommand) Aliases() []string {
	return []string{}
}
func (sub *SqlSubcommand) Description() string {
	return "Run SQL queries on CSVs."
}
func (sub *SqlSubcommand) SetFlags(fs *flag.FlagSet) {
	fs.StringVar(&sub.queryString, "query", "", "SQL query")
	fs.StringVar(&sub.queryString, "q", "", "SQL query (shorthand)")
	fs.StringVar(&sub.filePath, "file", "", "path to a SQL script")
	fs.StringVar(&sub.filePath, "f", "", "path to a SQL script (shorthand)")
}

func (sub *SqlSubcommand) Run(args []string) {
	if sub.queryString != "" && sub.filePath != "" {
		ExitWithError(fmt.Errorf("got query string and file path; use only one of -q or -f"))
	}
	inputCsvs := GetInputCsvsOrPanic(args, -1)
	outputCsv := NewOutputCsvFromInputCsvs(inputCsvs)
	defer outputCsv.FlushOrPanic()
	sub.RunSql(inputCsvs, outputCsv)
}

func (sub *SqlSubcommand) RunSql(inputCsvs []*InputCsv, outputCsvWriter OutputCsvWriter) {
	if sub.filePath != "" {
		b, err := os.ReadFile(sub.filePath)
		if err != nil {
			ExitWithError(fmt.Errorf("could not read SQL file with -f: %v", err))
		}
		sub.queryString = string(b)
	}

	query := sub.queryString

	// 1. Create the SQLite DB
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		ExitWithError(err)
	}
	defer db.Close()

	// 2. Create and populate the tables in the SQL DB
	for _, inputCsv := range inputCsvs {
		PopulateSqlTable(db, inputCsv)
	}
	// 3. Run the query
	rows, err := db.Query(query)
	if err != nil {
		ExitWithError(err)
	}
	defer rows.Close()

	// 4. Write the results
	columns, err := rows.Columns()
	if err != nil {
		ExitWithError(err)
	}
	outputCsvWriter.Write(columns)

	// See: https://stackoverflow.com/a/14500756
	readRow := make([]any, len(columns))
	writeRow := make([]sql.NullString, len(columns))
	for i := range writeRow {
		readRow[i] = &writeRow[i]
	}
	csvRow := make([]string, len(columns))

	for rows.Next() {
		err := rows.Scan(readRow...)
		if err != nil {
			ExitWithError(err)
		}
		for i, elem := range writeRow {
			if elem.Valid {
				csvRow[i] = elem.String
			} else {
				csvRow[i] = ""
			}
		}
		outputCsvWriter.Write(csvRow)
	}
}

func PopulateSqlTable(db *sql.DB, inputCsv *InputCsv) {
	tableName := inputCsv.Name()
	imc := NewInMemoryCsvFromInputCsv(inputCsv)
	allVariables := make([]any, 2*len(imc.header)+1)
	var createStatement strings.Builder
	createStatement.WriteString("CREATE TABLE %s(")
	escapedTableName := escapeSqlName(tableName)
	allVariables[0] = escapedTableName

	escapedHeaders := make([]string, len(imc.header))
	for i, headerName := range imc.header {
		escapedHeaders[i] = escapeSqlName(headerName)
		allVariables[2*i+1] = escapedHeaders[i]
		columnType := imc.InferType(i)
		allVariables[2*i+2] = ColumnTypeToSqliteType(columnType)
		if i > 0 {
			createStatement.WriteString(", ")
		}
		createStatement.WriteString("%s %s NULL")
	}
	createStatement.WriteString(");")
	// Unfortunately using `db.Prepare` with `?` variables wouldn't work
	preparedStatement := fmt.Sprintf(createStatement.String(), allVariables...)
	_, err := db.Exec(preparedStatement)
	if err != nil {
		ExitWithError(err)
	}

	tableColumns := fmt.Sprintf("%s(%s)", escapedTableName, strings.Join(escapedHeaders, ", "))
	valuesQuestions := make([]string, len(imc.header))
	for i := range valuesQuestions {
		valuesQuestions[i] = "?"
	}
	tableValues := fmt.Sprintf("values(%s)", strings.Join(valuesQuestions, ", "))
	insertStatement := fmt.Sprintf("INSERT INTO %s %s", tableColumns, tableValues)
	preparedInsert, err := db.Prepare(insertStatement)
	if err != nil {
		ExitWithError(err)
	}
	valuesRow := make([]any, len(imc.header))
	for _, row := range imc.rows {
		for i, elem := range row {
			if IsNullType(elem) {
				valuesRow[i] = nil
			} else {
				valuesRow[i] = elem
			}
		}
		_, err = preparedInsert.Exec(valuesRow...)
		if err != nil {
			ExitWithError(err)
		}
	}
}

func escapeSqlName(name string) string {
	return fmt.Sprintf("\"%s\"", strings.ReplaceAll(name, "\"", "\"\""))
}
