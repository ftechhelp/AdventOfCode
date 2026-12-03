package main

import (
	"cmp"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {

	data, err := os.ReadFile("input.txt")

	if err != nil {
		log.Fatal(err)
	}

	input_ids := strings.Split(string(data), "\n")
	common_ids := make(map[string]int)

	for _, id := range input_ids {
		common_ids[id] += 1
	}

	ids := slices.Collect(maps.Keys(common_ids))

	slices.SortFunc(ids, func(a, b string) int {
		return cmp.Compare(common_ids[a], common_ids[b]) // just had to switch a and b for this part
	})

	id1, _ := strconv.Atoi(ids[0])
	id2, _ := strconv.Atoi(ids[1])
	id3, _ := strconv.Atoi(ids[2])

	answer := id1 * id2 * id3

	println(answer)

}
