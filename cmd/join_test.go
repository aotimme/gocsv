package cmd

const (
	left = `
A, B
1, i
2, ii
3, iii`

	right = `
B,   C
ii,  two
iii, three
iv,  four`
)

func ExampleInnerJoin() {
	left, right := newTestInputCsv(left), newTestInputCsv(right)
	InnerJoin(left, right, "B", "B")

	// Output:
	// A,B,B,C
	// 2,ii,ii,two
	// 3,iii,iii,three
}

func ExampleOuterJoin() {
	left, right := newTestInputCsv(left), newTestInputCsv(right)
	OuterJoin(left, right, "B", "B")

	// Output:
	// A,B,B,C
	// 1,i,,
	// 2,ii,ii,two
	// 3,iii,iii,three
	// ,,iv,four
}

func ExampleLeftJoin() {
	left, right := newTestInputCsv(left), newTestInputCsv(right)
	LeftJoin(left, right, "B", "B")

	// Output:
	// A,B,B,C
	// 1,i,,
	// 2,ii,ii,two
	// 3,iii,iii,three
}

func ExampleRightJoin() {
	left, right := newTestInputCsv(left), newTestInputCsv(right)
	RightJoin(left, right, "B", "B")

	// Output:
	// A,B,B,C
	// 2,ii,ii,two
	// 3,iii,iii,three
	// ,,iv,four
}
