package catalog

import "sync"

type Outcome struct {
	Member string
	BookID int
	Err    error
}
type Summary struct {
	Borrowed, Rejected int
	PerMember          map[string]int
}

func Simulate(reg *Registry, members []string, ids []int) []Outcome {
	ch := make(chan Outcome)
	var wg sync.WaitGroup
	for k, name := range members {
		wg.Go(func() {
			for i := range ids {
				id := ids[(k+i)%len(ids)]
				ch <- Outcome{name, id, reg.Borrow(id, name)}
			}
		})
	}
	go func() { wg.Wait(); close(ch) }()
	var outcomes []Outcome
	for o := range ch {
		outcomes = append(outcomes, o)
	}
	return outcomes
}
func Summarize(outcomes []Outcome) Summary {
	s := Summary{PerMember: make(map[string]int)}
	for _, o := range outcomes {
		if o.Err == nil {
			s.Borrowed++
			s.PerMember[o.Member]++
		} else {
			s.Rejected++
		}
	}
	return s
}
