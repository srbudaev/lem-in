package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// Check command line arguments
	if len(os.Args) != 2 {
		fmt.Println("ERROR: invalid number of arguments")
		os.Exit(1)
	}

	// Parse input file
	colony, err := parseInput(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Println("Successfully parsed input:")
	// Print input
	for _, line := range colony.RawInput {
		fmt.Println(line)
	}
	fmt.Println()

	fmt.Printf("Found %d rooms:\n", len(colony.Rooms))
	for name, room := range colony.Rooms {
		fmt.Printf("Room %s: (%d,%d) Start: %v End: %v Connections: ", name, room.X, room.Y, room.IsStart, room.IsEnd)
		for _, conn := range room.Connections {
			fmt.Printf("%s ", conn.Name)
		}
		fmt.Println()
	}
	fmt.Println()

	// Find paths
	paths := findPaths(colony)
	if len(paths) == 0 {
		fmt.Println("ERROR: no valid path found")
		os.Exit(1)
	}

	fmt.Printf("Found %d paths:\n", len(paths))
	for i, path := range paths {
		fmt.Printf("Path %d (length %d): ", i+1, path.Length)
		for _, room := range path.Rooms {
			fmt.Printf("%s ", room.Name)
		}
		fmt.Println()
	}
	fmt.Println()

	// Simulate ant movement
	turns := simulateMovement(colony, paths)
	if len(turns) == 0 {
		fmt.Println("ERROR: simulation failed")
		os.Exit(1)
	}

	fmt.Printf("Simulation completed in %d turns:\n", len(turns))
	// Print moves
	for i, turn := range turns {
		moves := make([]string, len(turn.Moves))
		for j, move := range turn.Moves {
			moves[j] = fmt.Sprintf("L%d-%s", move.AntID, move.RoomName)
		}
		fmt.Printf("Turn %d: %s\n", i+1, strings.Join(moves, " "))
	}
}
