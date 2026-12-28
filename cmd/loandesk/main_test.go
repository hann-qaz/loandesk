package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	var first string
	for _, n := range []int{1, 2, 8} {
		var buf bytes.Buffer
		if err := run(&buf, "../../books.csv", n, 3); err != nil {
			t.Fatal(err)
		}
		if n == 1 {
			first = buf.String()
		}
		if first == "" || buf.String() != first {
			t.Fatal(buf.String())
		}
	}
}
