package suite

import (
	"strings"
	"testing"
)

const claimTable = `# name: Keweenawan flood basalt
# system: rb-sr
# label  x  sigma_x  y  sigma_y
BS-1  0.210  0.00080  0.706492  0.000050
BS-2  0.550  0.00120  0.711678  0.000050
BS-3  0.980  0.00150  0.718418  0.000050
BS-4  1.440  0.00200  0.726103  0.000050
BS-5  1.970  0.00250  0.733671  0.000050
BS-6  2.530  0.00300  0.742414  0.000050
`

// TestAnalysesHandedOutBelongToTheCaller covers the rows of a suite. Deciding
// whether an analysis belongs on the isochron is the whole job: a suite is
// fitted, the worst analysis is set aside, it is fitted again, and the two
// answers are compared against the table they came from. Every one of those steps
// filters or annotates the list of rows, and none of them may reach the suite,
// because the suite is what the comparison is made against.
func TestAnalysesHandedOutBelongToTheCaller(t *testing.T) {
	held, err := ParseString("table", claimTable)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	const want = "BS-1,BS-2,BS-3,BS-4,BS-5,BS-6"
	if got := strings.Join(held.Labels(), ","); got != want {
		t.Fatalf("the suite reads %q", got)
	}

	// Setting the suspect analysis aside is done by filtering in place, which is
	// the usual way to drop one element from a list.
	rows := held.Analyses()
	kept := rows[:0]
	for _, row := range rows {
		if row.Label == "BS-4" {
			continue
		}
		kept = append(kept, row)
	}
	if len(kept) != 5 {
		t.Fatalf("the filter kept %d rows, want 5", len(kept))
	}
	if got := strings.Join(held.Labels(), ","); got != want {
		t.Fatalf("filtering a copy of the rows rewrote the suite: %q, want %q", got, want)
	}
	if held.Count() != 6 || len(held.Fitted()) != 6 {
		t.Fatalf("the suite now holds %d rows and fits %d of them", held.Count(), len(held.Fitted()))
	}
	table := held.Table()
	for _, label := range strings.Split(want, ",") {
		if got := strings.Count(table, label); got != 1 {
			t.Fatalf("%s appears %d times in the table:\n%s", label, got, table)
		}
	}

	// Writing into what was handed out does not reach the suite either.
	mine := held.Analyses()
	mine[0].Label = "REWRITTEN"
	mine[0].X = 99
	mine[0].Excluded = true
	if got := strings.Join(held.Labels(), ","); got != want {
		t.Fatalf("writing into the rows changed the suite: %q", got)
	}
	if first := held.Analyses()[0]; first.X != 0.210 || first.Excluded {
		t.Fatalf("the first row is now %+v", first)
	}
	if len(held.Fitted()) != 6 {
		t.Fatalf("%d rows are fitted", len(held.Fitted()))
	}

	// Two readers do not share one slice.
	one, two := held.Analyses(), held.Analyses()
	one[2].Y = 0
	if two[2].Y == 0 {
		t.Fatalf("two readers share one slice")
	}

	// Reading the suite in plot order does not reorder the suite.
	sorted := held.Sorted()
	sorted[0].Label = "REWRITTEN"
	if got := strings.Join(held.Labels(), ","); got != want {
		t.Fatalf("reading the suite in plot order changed it: %q", got)
	}

	// Excluding a row through the suite is what really changes it, and it changes
	// only what it should.
	if err := held.Exclude("BS-4"); err != nil {
		t.Fatalf("Exclude: %v", err)
	}
	if len(held.Fitted()) != 5 || held.Count() != 6 {
		t.Fatalf("after excluding one row the suite fits %d of %d", len(held.Fitted()), held.Count())
	}
	if got := strings.Join(held.Labels(), ","); got != want {
		t.Fatalf("excluding a row changed the table order: %q", got)
	}
}
