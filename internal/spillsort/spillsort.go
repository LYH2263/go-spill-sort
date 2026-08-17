package spillsort
import "sort"
func ListRuns(dir string, names []string) []string {
	sort.Strings(names)
	return names
}
