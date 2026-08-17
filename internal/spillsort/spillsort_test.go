package spillsort_test
import ("testing"; "github.com/LYH2263/go-spill-sort/internal/spillsort")
func TestRunNumericOrder(t *testing.T) {
	names := []string{"run10", "run2", "run1"}
	got := spillsort.ListRuns("", names)
	if got[0] != "run1" || got[1] != "run2" || got[2] != "run10" { t.Fatalf("%v", got) }
}
