package main

import (
	"sort"
)

// distributeAnts distributes ants across available paths optimally
func distributeAnts(numAnts int, paths []*Path) []int {
	if len(paths) == 0 {
		return nil
	}

	// Sort paths by length
	sort.Slice(paths, func(i, j int) bool {
		return paths[i].Length < paths[j].Length
	})

	distribution := make([]int, len(paths))
	remainingAnts := numAnts

	// First, calculate theoretical minimum turns needed
	minTurns := paths[0].Length - 1
	for {
		antsSent := 0
		for i := range paths {
			// Check if sending an ant through this path would be optimal
			if paths[i].Length-1+distribution[i] < minTurns {
				if antsSent < remainingAnts {
					distribution[i]++
					antsSent++
				}
			}
		}

		if antsSent == 0 || remainingAnts == 0 {
			break
		}
		remainingAnts -= antsSent
	}

	// Distribute remaining ants
	for remainingAnts > 0 {
		for i := range paths {
			if remainingAnts > 0 && (distribution[i] == 0 || paths[i].Length-1+distribution[i] <= minTurns) {
				distribution[i]++
				remainingAnts--
			}
		}
		if remainingAnts > 0 {
			minTurns++
		}
	}

	return distribution
}

// simulateMovement simulates ant movement and returns turns
func simulateMovement(colony *Colony, paths []*Path) []Turn {
	if len(paths) == 0 {
		return nil
	}

	// Distribute ants across paths
	antDistribution := distributeAnts(colony.NumAnts, paths)

	// Initialize ants
	ants := make([]*Ant, colony.NumAnts)
	currentAnt := 0

	// Create ants and assign them to paths
	for pathIdx, count := range antDistribution {
		for i := 0; i < count; i++ {
			ants[currentAnt] = &Ant{
				ID:       currentAnt + 1,
				Position: colony.Start,
				Path:     paths[pathIdx],
				PathIdx:  0,
				Done:     false,
			}
			currentAnt++
		}
	}

	// Simulate movements
	turns := make([]Turn, 0)
	for {
		currentTurn := Turn{Moves: make([]Move, 0)}
		antsFinished := 0

		// Process each ant in reverse order to prioritize ants that started earlier
		for i := len(ants) - 1; i >= 0; i-- {
			ant := ants[i]
			if ant.Done {
				antsFinished++
				continue
			}

			// Try to move ant
			if ant.PathIdx < len(ant.Path.Rooms)-1 {
				nextRoom := ant.Path.Rooms[ant.PathIdx+1]

				// Check if move is possible
				canMove := true
				if nextRoom != colony.End {
					for _, otherAnt := range ants {
						if otherAnt != ant && otherAnt.Position == nextRoom {
							canMove = false
							break
						}
					}
				}

				if canMove {
					// Move ant
					ant.Position = nextRoom
					ant.PathIdx++

					// Record move
					currentTurn.Moves = append(currentTurn.Moves, Move{
						AntID:    ant.ID,
						RoomName: nextRoom.Name,
					})

					// Check if ant reached end
					if nextRoom == colony.End {
						ant.Done = true
						antsFinished++
					}
				}
			}
		}

		// Sort moves by ant ID for consistent output
		sort.Slice(currentTurn.Moves, func(i, j int) bool {
			return currentTurn.Moves[i].AntID < currentTurn.Moves[j].AntID
		})

		// Add turn if any moves were made
		if len(currentTurn.Moves) > 0 {
			turns = append(turns, currentTurn)
		}

		// Check if all ants reached the end
		if antsFinished == len(ants) {
			break
		}
	}

	return turns
}
