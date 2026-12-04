package main

import (
	"log"
	"os"
	"strings"
)

func find_squares_on_row(grid [][]string, row int, column int) int {

	squares_on_row := 0

	if column+1 >= len(grid[row]) {
		return 0
	}

	//find all trees on row
	for i := column + 1; i < len(grid[row]); i++ {

		//we hit another fucking tree on the row, so check if it's a fucking square
		if grid[row][i] == "#" {

			println("Found another tree to the right at ", row, i)

			distance := i - column

			println("Tree is ", distance, " away to the right from init tree")

			//is there a bottom tree that far from inti tree?
			if row+distance < len(grid) && grid[row+distance][column] == "#" {

				println("There is a bottom tree at ", row+distance, column)

				//shit there is, so check the same distance to the right from this point
				if grid[row+distance][column+distance] == "#" {

					println("And to the right of the bottom tree there is another at ", row+distance, column+distance)

					//congratz, its a fucking square
					squares_on_row += 1

				}

			}

		}

	}

	return squares_on_row

}

func traverse(grid [][]string) int {

	squares := 0

	for row := 0; row < len(grid); row++ {

		for column := 0; column < len(grid[row]); column++ {

			if grid[row][column] == "#" {

				println("Init tree at ", row, column)

				squares += find_squares_on_row(grid, row, column)

			}

		}

	}

	return squares

}

func main() {

	data, err := os.ReadFile("input.txt")

	if err != nil {
		log.Fatal(err)
	}

	rows := strings.Split(strings.TrimSpace(string(data)), "\n")

	grid := make([][]string, len(rows))
	for row, line := range rows {
		grid[row] = strings.Split(line, "")
	}

	println("squares: ", traverse(grid))

}
