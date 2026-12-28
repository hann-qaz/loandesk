package main

import (
	"flag"
	"fmt"
	"github.com/hann-qaz/loandesk/catalog"
	"io"
	"os"
)

func main() {
	file := flag.String("file", "books.csv", "catalog path")
	workers := flag.Int("workers", 4, "worker count")
	members := flag.Int("members", 3, "member count")
	flag.Parse()
	if err := run(os.Stdout, *file, *workers, *members); err != nil {
		fmt.Fprintln(os.Stderr, "loandesk:", err)
		os.Exit(1)
	}
}
func run(w io.Writer, path string, workers, members int) error {
	if workers < 1 {
		return fmt.Errorf("-workers must be at least 1, got %d", workers)
	}
	if members < 1 {
		return fmt.Errorf("-members must be at least 1, got %d", members)
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	books, err := catalog.LoadCSV(file)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	seq := catalog.Sequential(books)
	report := catalog.Collect(catalog.Run(books, workers, nil))
	if err := report.Verify(books); err != nil {
		return err
	}
	count := catalog.WithMutex(books, workers)
	if count != seq {
		return fmt.Errorf("counts disagree")
	}
	fmt.Fprintf(w, "Loaded %d books from %s\n", len(books), path)
	fmt.Fprintln(w, "Records", report.Records)
	fmt.Fprintln(w, "Sequential", seq)
	fmt.Fprintln(w, "Channel", report.Available)
	fmt.Fprintln(w, "Mutex", count)
	fmt.Fprintln(w, "Every ID seen once: true")
	done := make(chan struct{})
	results := catalog.Run(books, workers, done)
	<-results
	close(done)
	for range results {
	}
	fmt.Fprintln(w, "Cancelled run stopped")
	names := make([]string, members)
	for i := range names {
		names[i] = fmt.Sprintf("member%d", i+1)
	}
	var ids []int
	for _, b := range books {
		ids = append(ids, b.ID)
	}
	reg := catalog.NewRegistry(books)
	out := catalog.Simulate(reg, names, ids)
	s := catalog.Summarize(out)
	fmt.Fprintf(w, "Members %d tried %d books each\n", members, reg.Total())
	fmt.Fprintf(w, "Borrowed %d, rejected %d\n", s.Borrowed, s.Rejected)
	fmt.Fprintln(w, "Available after simulation", reg.Available())
	for _, o := range out {
		if o.Err == nil {
			if err := reg.Return(o.BookID, o.Member); err != nil {
				return err
			}
		}
	}
	_, err = fmt.Fprintln(w, "Available after returns", reg.Available())
	return err
}
