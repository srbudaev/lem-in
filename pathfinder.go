package main

import (
	"sort"
)

// findPaths finds multiple non-overlapping paths from start to end
func findPaths(colony *Colony) []*Path {
	// Find all possible paths first
	allPaths := findAllPaths(colony)

	// Sort paths by length
	sort.Slice(allPaths, func(i, j int) bool {
		return allPaths[i].Length < allPaths[j].Length
	})

	// Try each path combination
	bestPaths := make([]*Path, 0)
	minTotalLength := -1

	var tryPaths func(int, []*Path, map[*Room]bool)
	tryPaths = func(index int, currentPaths []*Path, used map[*Room]bool) {
		if index >= len(allPaths) {
			if len(currentPaths) > len(bestPaths) ||
				(len(currentPaths) == len(bestPaths) && getTotalLength(currentPaths) < minTotalLength) {
				bestPaths = make([]*Path, len(currentPaths))
				copy(bestPaths, currentPaths)
				minTotalLength = getTotalLength(currentPaths)
			}
			return
		}

		// Skip this path
		tryPaths(index+1, currentPaths, used)

		// Try to add this path
		path := allPaths[index]
		canAdd := true
		for _, room := range path.Rooms[1 : len(path.Rooms)-1] {
			if used[room] {
				canAdd = false
				break
			}
		}

		if canAdd {
			// Mark rooms as used
			newUsed := make(map[*Room]bool)
			for k, v := range used {
				newUsed[k] = v
			}
			for _, room := range path.Rooms[1 : len(path.Rooms)-1] {
				newUsed[room] = true
			}

			newPaths := append([]*Path{}, currentPaths...)
			newPaths = append(newPaths, path)
			tryPaths(index+1, newPaths, newUsed)
		}
	}

	tryPaths(0, []*Path{}, make(map[*Room]bool))
	return bestPaths
}

// findAllPaths finds all possible paths from start to end
func findAllPaths(colony *Colony) []*Path {
	result := make([]*Path, 0)
	visited := make(map[*Room]bool)

	var dfs func(*Room, []*Room)
	dfs = func(current *Room, path []*Room) {
		if current == colony.End {
			newPath := &Path{
				Rooms:  make([]*Room, len(path)),
				Length: len(path) - 1,
			}
			copy(newPath.Rooms, path)
			result = append(result, newPath)
			return
		}

		visited[current] = true
		for _, next := range current.Connections {
			if !visited[next] {
				dfs(next, append(append([]*Room{}, path...), next))
			}
		}
		visited[current] = false
	}

	// Start DFS from start room
	dfs(colony.Start, []*Room{colony.Start})

	return result
}

func getTotalLength(paths []*Path) int {
	total := 0
	for _, path := range paths {
		total += path.Length
	}
	return total
}
