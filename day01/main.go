package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		log.Fatal(e)
	}
}

func main() {
	wd, err := os.Getwd()
	// provide the input next to module
	f, err := os.ReadFile(filepath.Join(wd, "day01/input.txt"))
	check(err)

	raw := string(f)
	ids := strings.Split(strings.TrimSpace(raw), "\n")

	type Count struct {
		id    string
		count int
	}
	var counts []Count

	for _, id := range ids {
		if len(counts) == 0 {
			counts = append(counts, Count{id: id, count: 1})
		}

		fIndex := slices.IndexFunc(counts, func(c Count) bool { return c.id == id })

		if fIndex == -1 {
			counts = append(counts, Count{id: id, count: 1})
		} else {
			counts[fIndex].count = counts[fIndex].count + 1
		}
	}

	slices.SortFunc(counts, func(a, b Count) int {
		return cmp.Compare(a.count, b.count)
	})

	last3 := counts[len(counts)-3:]
	target3 := make([]string, len(last3))
	product := 1

	for i, ic := range last3 {
		target3[i] = ic.id
		n, err := strconv.Atoi(ic.id)
		check(err)
		product = product * n
	}

	fmt.Print(product)
}
