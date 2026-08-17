package spillsort
import ("path/filepath"; "sort"; "strconv"; "strings")
func ListRuns(dir string, names []string) []string {
	sort.Slice(names, func(i, j int) bool {
		ni, _ := strconv.Atoi(strings.TrimPrefix(filepath.Base(names[i]), "run"))
		nj, _ := strconv.Atoi(strings.TrimPrefix(filepath.Base(names[j]), "run"))
		return ni < nj
	})
	return names
}
