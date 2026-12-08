package main

import (
	"fmt"
	"log"
	"os"
)

func process(waypoints string, cmd string) {
	fmt.Println("commandd: ", cmd)
	// fmt.Println("inputtt: ", waypoints)
	// track := string(input[1])
	fmt.Println("trackk: ", len(cmd))
	tracker := 0
	cursor := 0

	for cursor < len(cmd) {
		for i := 1; i < len(waypoints); i++ {
			if cursor == len(cmd) {
				break
			}
			fmt.Println("cur: ", string(cmd[cursor]), string(waypoints[i]), tracker, cursor)
			if string(waypoints[i]) == string(cmd[cursor]) {
				cursor++
			}
			tracker++
		}
	}
	fmt.Println("trackerz: ", tracker)
}

func main() {
	wp, err := os.ReadFile("waypoints.txt")
	if err != nil {
		log.Fatal(err)
	}
	// command := "obbvb"
	command, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	// fmt.Println(input)
	process(string(wp), string(command))
}
