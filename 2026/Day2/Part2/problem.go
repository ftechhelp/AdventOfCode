package main

import (
	"log"
	"os"
)

func rearrange(instructions string) string {

	rs := ""
	vs := ""
	bs := ""
	gs := ""
	ys := ""
	os := ""

	for _, instruction := range instructions {
		switch string(instruction) {
		case "r":
			rs += string(instruction)
		case "v":
			vs += string(instruction)
		case "b":
			bs += string(instruction)
		case "g":
			gs += string(instruction)
		case "y":
			ys += string(instruction)
		case "o":
			os += string(instruction)
		}
	}

	return rs + vs + bs + gs + ys + os

}

func main() {

	data, err := os.ReadFile("input.txt")

	if err != nil {
		log.Fatal(err)
	}

	instructions := string(data)
	instructions = rearrange(instructions)

	waypoint_pattern := "roygbv"
	waypoint_index := 0
	steps_to_next_checkpoint := 0
	total_walked := 0
	initial_position := true

	for _, next_waypoint := range instructions {

		for {

			//handle initial position
			if initial_position == true {
				waypoint_index += 1

				if waypoint_index > 5 {
					waypoint_index = 0
				}

				initial_position = false
			}

			steps_to_next_checkpoint++ // walk 1
			current_waypoint := string(waypoint_pattern[waypoint_index])

			// found checkpoint
			if current_waypoint == string(next_waypoint) {
				total_walked += steps_to_next_checkpoint
				steps_to_next_checkpoint = 0
				initial_position = true
				println("Reached checkpoint ", current_waypoint, " now at ", total_walked, " steps")
				break
			} else {
				waypoint_index += 1

				if waypoint_index > 5 {
					waypoint_index = 0
				}
			}

		}

	}

	println(total_walked)

}
