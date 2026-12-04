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

	//loop through row and every row below it
	for r := row; r < len(grid); r++ {

		//find all trees on row
		for i := column + 1; i < len(grid[r]); i++ {

			//we hit another fucking tree on the row, so check if it's a fucking square
			if grid[r][i] == "#" {

				down := r - row
				right := i - column
				bottom_row := row + right
				bottom_col := column - down
				bottom_right_row := r + right
				bottom_right_col := i - down

				//stay on grid
				if bottom_right_row >= len(grid) || bottom_col < 0 {
					continue
				}

				if grid[bottom_row][bottom_col] == "#" && grid[bottom_right_row][bottom_right_col] == "#" {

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
