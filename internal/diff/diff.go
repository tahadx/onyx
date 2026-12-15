// Package diff finds the cells that changed between an off-screen buffer and
// the previous frame, so the renderer only writes dirty cells to the
// terminal. The algorithm is generic: it needs nothing but equality.
package diff

// Cells returns the indices into cur whose values differ from prev, in
// order. cur and prev must have the same length. The result is computed up
// front so callers can mutate prev while replaying the differences.
func Cells[T comparable](cur, prev []T) []int {
	var out []int
	for i := range cur {
		if cur[i] != prev[i] {
			out = append(out, i)
		}
	}
	return out
}
