package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func process(waypoints string, cmd string) {
	fmt.Println("commandd: ", cmd)
	// fmt.Println("inputtt: ", waypoints)
	// track := string(input[1])
	fmt.Println("trackk: ", len(cmd))

	cmd = reorder(cmd)
	fmt.Println("NEW CMD: ", cmd)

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

func reorder(cmd string) string {
	// roygbv
	fmt.Println("cmd")
	counts := make(map[string]int)

	for _, c := range cmd {
		counts[string(c)]++
	}

	fmt.Println("counts:: ", counts)

	wp := []string{"r", "v", "b", "g", "y", "o"} // from farest to nearest
	var sb strings.Builder
	for _, w := range wp {
		sb.WriteString(strings.Repeat(w, counts[string(w)]))
	}

	fmt.Println("rrrrrr: ", sb.String())

	return sb.String()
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
	process(string(wp), string(command))
	// process(string(wp), string("roygbvroygbvroygbv"))
}
