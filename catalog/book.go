package catalog

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

func (b Book) Available() bool { return b.LoanDays == 0 }
func Sequential(books []Book) int {
	n := 0
	for _, b := range books {
		if b.Available() {
			n++
		}
	}
	return n
}
func LoadCSV(r io.Reader) ([]Book, error) {
	c := csv.NewReader(r)
	c.FieldsPerRecord = 3
	header, err := c.Read()
	if err != nil || strings.Join(header, ",") != "id,title,loan_days" {
		return nil, fmt.Errorf("line 1: invalid header")
	}
	if line, _ := c.FieldPos(0); line != 1 {
		return nil, fmt.Errorf("line 1: missing header")
	}
	var books []Book
	seen := make(map[int]int)
	for {
		row, err := c.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			if e, ok := err.(*csv.ParseError); ok {
				return nil, fmt.Errorf("line %d: %w", e.Line, e.Err)
			}
			return nil, fmt.Errorf("line %d: %w", len(books)+2, err)
		}
		line, _ := c.FieldPos(0)
		id, err := strconv.Atoi(row[0])
		if err != nil || id < 0 {
			return nil, fmt.Errorf("line %d: invalid id", line)
		}
		if first, ok := seen[id]; ok {
			return nil, fmt.Errorf("line %d: duplicate id %d (first seen on line %d)", line, id, first)
		}
		if strings.TrimSpace(row[1]) == "" {
			return nil, fmt.Errorf("line %d: empty title", line)
		}
		days, err := strconv.Atoi(row[2])
		if err != nil || days < 0 {
			return nil, fmt.Errorf("line %d: invalid loan_days", line)
		}
		seen[id] = line
		books = append(books, Book{id, row[1], days})
	}
	return books, nil
}
