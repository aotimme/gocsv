package cmd

import (
	"slices"
	"testing"
)

func TestMedian(t *testing.T) {
	testCases := []struct {
		values []int64
		want   float64
	}{
		{[]int64{0}, 0},
		{[]int64{0, 1}, 0.5},
		{[]int64{0, 1, 2}, 1},
		{[]int64{0, 1, 2, 3}, 1.5},

		{[]int64{-1, 0, 1}, 0}, // negative

		{[]int64{1, 0, -1}, 0}, // unsorted
	}

	t.Run("int", func(t *testing.T) {
		for _, tc := range testCases {
			stats := NewIntColumnsStats(tc.values)
			stats.CalculateMedian()
			if stats.median != tc.want {
				t.Errorf("for %v, got %v; want %v", tc.values, stats.median, tc.want)
			}
		}
	})

	t.Run("float", func(t *testing.T) {
		for _, tc := range testCases {
			values := make([]float64, len(tc.values))
			for i := range tc.values {
				values[i] = float64(tc.values[i])
			}

			stats := NewFloatColumnsStats(values)
			stats.CalculateMedian()
			if stats.median != tc.want {
				t.Errorf("for %v, got %v; want %v", values, stats.median, tc.want)
			}
		}
	})
}

func TestSampleRowIndices(t *testing.T) {
	// a 5-row CSV
	var imc = InMemoryCsv{rows: [][]string{{}, {}, {}, {}, {}}}

	t.Run("seeding", func(t *testing.T) {
		var (
			got_1  = imc.SampleRowIndices(5, false, 1)
			want_1 = []int{0, 4, 2, 3, 1}

			got_2  = imc.SampleRowIndices(5, false, 2)
			want_2 = []int{3, 0, 1, 2, 4}
		)

		if !slices.Equal(got_1, want_1) {
			t.Errorf("for seed=1, got %v; want %v", got_1, want_1)
		}
		if !slices.Equal(got_2, want_2) {
			t.Errorf("for seed=2, got %v; want %v", got_2, want_2)
		}
	})

	t.Run("without_replacement", func(t *testing.T) {
		got := imc.SampleRowIndices(5, false, 1)
		want := []int{0, 4, 2, 3, 1}
		if !slices.Equal(got, want) {
			t.Errorf("got %v; want %v", got, want)
		}
	})

	t.Run("with_replacement", func(t *testing.T) {
		got := imc.SampleRowIndices(10, true, 1)
		want := []int{1, 2, 2, 4, 1, 3, 0, 0, 1, 0}
		if !slices.Equal(got, want) {
			t.Errorf("got %v; want %v", got, want)
		}
	})
}

func TestValueCountsOrder(t *testing.T) {
	// 5 is the most frequent value, the others are listed by value.
	ics := NewIntColumnsStats([]int64{10, 5, 9, -1, 5, 8, 7})
	ics.CalculateValueCounts()
	wantInts := []IntValueCount{{5, 2}, {-1, 1}, {7, 1}, {8, 1}, {9, 1}, {10, 1}}
	if !slices.Equal(ics.valueCounts, wantInts) {
		t.Errorf("got %v; want %v", ics.valueCounts, wantInts)
	}

	fcs := NewFloatColumnsStats([]float64{1.5, 0.5, 9.5, 1.5, 0.5, 2.5})
	fcs.CalculateValueCounts()
	wantFloats := []FloatValueCount{{0.5, 2}, {1.5, 2}, {2.5, 1}, {9.5, 1}}
	if !slices.Equal(fcs.valueCounts, wantFloats) {
		t.Errorf("got %v; want %v", fcs.valueCounts, wantFloats)
	}

	scs := NewStringColumnsStats([]string{"d", "b", "c", "a", "b"})
	scs.CalculateValueCounts()
	wantStrings := []StringValueCount{{"b", 2}, {"a", 1}, {"c", 1}, {"d", 1}}
	if !slices.Equal(scs.valueCounts, wantStrings) {
		t.Errorf("got %v; want %v", scs.valueCounts, wantStrings)
	}
}
