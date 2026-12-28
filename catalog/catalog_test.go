package catalog

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
)

var snapshot = []Book{{42, "A", 0}, {7, "B", 30}, {0, "C", 0}, {18, "D", 5}, {23, "E", 0}, {51, "F", 0}}

func TestCounts(t *testing.T) {
	cases := []struct {
		name  string
		books []Book
		want  int
	}{
		{"empty", nil, 0}, {"free", snapshot[4:], 2}, {"busy", []Book{snapshot[1], snapshot[3]}, 0}, {"zero", snapshot[2:3], 1}, {"lecture", snapshot, 4},
	}
	for _, c := range cases {
		for _, n := range []int{1, 2, 8} {
			t.Run(fmt.Sprintf("%s/%d", c.name, n), func(t *testing.T) {
				r := Collect(Run(c.books, n, nil))
				if err := r.Verify(c.books); err != nil {
					t.Fatal(err)
				}
				if r.Available != c.want || Sequential(c.books) != c.want || WithMutex(c.books, n) != c.want {
					t.Fatal(r)
				}
			})
		}
	}
}
func TestVerify(t *testing.T) {
	for _, r := range []Report{{2, 1, map[int]int{42: 1, 9: 1}}, {2, 1, map[int]int{42: 2, 7: 1}}, {2, 0, map[int]int{42: 1, 7: 1}}} {
		if r.Verify(snapshot[:2]) == nil {
			t.Fatal(r)
		}
	}
}
func TestCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		ch := Run(snapshot, 2, done)
		synctest.Wait()
		close(done)
		synctest.Wait()
		select {
		case _, ok := <-ch:
			if ok {
				t.Fatal("unexpected result")
			}
		default:
			t.Fatal("still open")
		}
	})
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		ch := Run(snapshot, 2, done)
		if _, ok := <-ch; !ok {
			t.Fatal("no result")
		}
		close(done)
		for range ch {
		}
	})
}
func TestRegistry(t *testing.T) {
	r := NewRegistry(snapshot)
	check := func(err, want error) {
		t.Helper()
		if !errors.Is(err, want) {
			t.Fatalf("got %v, want %v", err, want)
		}
	}
	check(r.Borrow(99, "a"), ErrNotFound)
	check(r.Return(99, "a"), ErrNotFound)
	check(r.Borrow(7, "a"), ErrOnLoan)
	if h, ok := r.Holder(7); !ok || h != EarlierLoan {
		t.Fatal(h)
	}
	check(r.Return(0, "a"), ErrNotBorrowed)
	check(r.Borrow(0, "a"), nil)
	check(r.Return(0, "b"), ErrNotBorrowed)
	check(r.Return(0, "a"), nil)
	check(r.Return(0, "a"), ErrNotBorrowed)
}
func TestCompetition(t *testing.T) {
	r := NewRegistry(snapshot)
	var wg sync.WaitGroup
	wins := make(chan int, 100)
	for i := range 100 {
		wg.Go(func() {
			if r.Borrow(42, fmt.Sprint(i)) == nil {
				wins <- i
			}
		})
	}
	wg.Wait()
	if len(wins) != 1 {
		t.Fatal(len(wins))
	}
}
func TestSimulation(t *testing.T) {
	for _, n := range []int{1, 3, 8} {
		r := NewRegistry(snapshot)
		names := make([]string, n)
		for i := range names {
			names[i] = fmt.Sprint(i)
		}
		out := Simulate(r, names, []int{42, 7, 0, 18, 23, 51})
		s := Summarize(out)
		if s.Borrowed != 4 || s.Rejected != 6*n-4 || r.Available() != 0 {
			t.Fatal(s)
		}
		seen := make(map[int]bool)
		for _, o := range out {
			if o.Err != nil {
				continue
			}
			h, ok := r.Holder(o.BookID)
			if seen[o.BookID] || !ok || h != o.Member {
				t.Fatal(o)
			}
			seen[o.BookID] = true
		}
	}
}
func TestCSV(t *testing.T) {
	header := "id,title,loan_days\n"
	books, err := LoadCSV(strings.NewReader(header + "0,Go,3\n"))
	if err != nil || len(books) != 1 || books[0] != (Book{0, "Go", 3}) {
		t.Fatal(books, err)
	}
	for _, input := range []string{"", "bad,title,loan_days\n"} {
		_, err := LoadCSV(strings.NewReader(input))
		if err == nil || !strings.Contains(err.Error(), "line 1:") {
			t.Fatal(err)
		}
	}
	for _, row := range []string{"-1,A,0", "x,A,0", "1.5,A,0", "1,,0", "1,A,-1", "1,A,x", "1,A", "1,A,0,4", "7,B,0"} {
		_, err := LoadCSV(strings.NewReader(header + "7,A,0\n" + row))
		if err == nil || !strings.Contains(err.Error(), "line 3:") {
			t.Fatal(row, err)
		}
	}
}
