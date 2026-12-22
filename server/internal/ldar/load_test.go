package ldar

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func TestMergeByCode(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{0, 1, 3, 4, 7, 100} {
		var all []pointRow
		runs := make([][]pointRow, n%5+1)
		for i := range 50 * n {
			p := pointRow{code: fmt.Sprintf("%03d-%02d", r.IntN(200), r.IntN(10)), id: fmt.Sprint(i)}
			all = append(all, p)
			k := r.IntN(len(runs))
			runs[k] = append(runs[k], p)
		}
		byCode := func(a, b pointRow) int { return strings.Compare(a.code, b.code) }
		for _, run := range runs {
			slices.SortFunc(run, byCode)
		}
		got := mergeByCode(runs)
		if len(got) != len(all) || !slices.IsSortedFunc(got, byCode) {
			t.Fatalf("n=%d: %d rows, sorted %v", n, len(got), slices.IsSortedFunc(got, byCode))
		}
	}
}

func TestInterner(t *testing.T) {
	in := interner{}
	b := []byte("valve")
	a := in.get(b)
	b[0] = 'X' // the caller's buffer is reused: the interned string must not change
	if a != "valve" || in.get([]byte("valve")) != "valve" || len(in) != 1 {
		t.Fatalf("got %q, %d entries", a, len(in))
	}
}
