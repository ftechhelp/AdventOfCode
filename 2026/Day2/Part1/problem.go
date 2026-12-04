package main

import (
	"log"
	"os"
)

func main() {

	data, err := os.ReadFile("input.txt")

	if err != nil {
		log.Fatal(err)
	}

	instructions := string(data)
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
