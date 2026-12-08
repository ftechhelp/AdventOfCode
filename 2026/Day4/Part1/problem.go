package main

import (
	"log"
	"os"
	"strings"
)

type UniqueColors struct {
	Colors []rune
	Number int
}

func find_shortest_pattern(barcode string, barcode_length int, min_pattern_length int) int {

	for patternLength := min_pattern_length; patternLength < barcode_length; patternLength++ {

		possible_pattern := barcode[:patternLength]
		repeat_count := (barcode_length / patternLength) + 1
		repeated_pattern := strings.Repeat(possible_pattern, repeat_count)

		if strings.HasPrefix(repeated_pattern, barcode) {

			//println(barcode, ": ", len(possible_pattern))
			return len(possible_pattern)

		}

	}

	return len(barcode)

}

func unique_letters_count(barcode string) UniqueColors {

	unique := make(map[rune]struct{})
	var un UniqueColors

	for _, color := range barcode {

		if color != '?' {

			unique[color] = struct{}{}

		}

	}

	for color := range unique {

		un.Colors = append(un.Colors, color)

	}

	un.Number = len(unique)

	return un

}

func build_barcode(uc UniqueColors, results *[]string, current []rune, index int) {

	//we are at the end of the barcode, save it
	if index == len(current) {

		*results = append(*results, string(current))
		return
	}

	//if it's ?, then add every unique color at that spot and pass it on
	if current[index] == '?' {

		for _, color := range uc.Colors {

			current[index] = color
			build_barcode(uc, results, current, index+1)

		}
		//reset
		current[index] = '?'
	} else {
		//move to the next spot
		build_barcode(uc, results, current, index+1)
	}

}

func bruteforce(barcode string) int {

	uc := unique_letters_count(barcode)
	min_pattern_length := uc.Number

	var all_barcode_combinations []string
	build_barcode(uc, &all_barcode_combinations, []rune(barcode), 0)

	//now find the barcode with the shortest repeatable pattern
	shortest_pattern := 0
	for _, barcode_combination := range all_barcode_combinations {

		pattern_length := find_shortest_pattern(barcode_combination, len(barcode_combination), min_pattern_length)

		if shortest_pattern == 0 || pattern_length < shortest_pattern {

			shortest_pattern = pattern_length

		}

	}

	return shortest_pattern

}

func main() {

	data, err := os.ReadFile("example.txt")

	if err != nil {
		log.Fatal(err)
	}

	instructions := 0

	for barcode := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {

		barcode_length := len(barcode)
		question_marks := strings.Count(barcode, "?")
		colors := barcode_length - question_marks

		//if one color or all ? then shortest pattern is 1
		if colors == 0 || colors == 1 {

			instructions += 1
			//println(barcode, ": 1")
			continue
		}

		//if all colors then find shortest pattern
		if colors == barcode_length {

			instructions += find_shortest_pattern(barcode, barcode_length, 1)

		} else { //if some colors and some ?, then try every combination until you find the shortest pattern
			instructions += bruteforce(barcode)
		}

		//println(barcode)
		//println("Length of barcode: ", barcode_length)
		//println("?: ", question_marks)
		//println("colors: ", colors)
		//println("---------------------------")

	}

	println("Total number of instructions required to produce every barcode: ", instructions)
}
