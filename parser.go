package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// parseInput reads and validates the input file
func parseInput(filename string) (*Colony, error) {
	fmt.Printf("Opening file: %s\n", filename)
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	colony := &Colony{
		Rooms:    make(map[string]*Room),
		RawInput: make([]string, 0),
	}

	scanner := bufio.NewScanner(file)
	var phase int // 0: ants, 1: rooms, 2: links
	var nextCommand string

	// Read number of ants
	if !scanner.Scan() {
		return nil, fmt.Errorf("ERROR: invalid data format")
	}
	line := scanner.Text()
	fmt.Printf("Reading number of ants: %s\n", line)
	colony.RawInput = append(colony.RawInput, line)

	numAnts, err := strconv.Atoi(line)
	if err != nil || numAnts <= 0 {
		return nil, fmt.Errorf("ERROR: invalid number of ants")
	}
	colony.NumAnts = numAnts
	phase = 1

	// Read rooms and links
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Printf("Reading line: %s\n", line)
		colony.RawInput = append(colony.RawInput, line)

		// Skip empty lines
		if len(strings.TrimSpace(line)) == 0 {
			fmt.Println("Skipping empty line")
			continue
		}

		// Handle comments and commands
		if strings.HasPrefix(line, "#") {
			if line == "##start" || line == "##end" {
				fmt.Printf("Found command: %s\n", line)
				nextCommand = line
			} else {
				fmt.Printf("Skipping comment: %s\n", line)
			}
			continue
		}

		// Parse room or link
		if !strings.Contains(line, "-") {
			if phase == 2 {
				return nil, fmt.Errorf("ERROR: invalid data format")
			}
			fmt.Printf("Parsing room: %s (command: %s)\n", line, nextCommand)
			if err := parseRoom(line, colony, nextCommand); err != nil {
				return nil, err
			}
			nextCommand = ""
		} else {
			phase = 2
			fmt.Printf("Parsing link: %s\n", line)
			if err := parseLink(line, colony); err != nil {
				return nil, err
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("ERROR: error reading file: %v", err)
	}

	// Validate colony
	fmt.Println("Validating colony...")
	if err := validateColony(colony); err != nil {
		return nil, err
	}

	fmt.Printf("Successfully parsed colony with %d ants and %d rooms\n", colony.NumAnts, len(colony.Rooms))
	return colony, nil
}

// parseRoom parses a room line and adds it to the colony
func parseRoom(line string, colony *Colony, command string) error {
	parts := strings.Fields(line)
	if len(parts) != 3 {
		return fmt.Errorf("ERROR: invalid room format")
	}

	name := parts[0]
	if strings.HasPrefix(name, "L") || strings.HasPrefix(name, "#") {
		return fmt.Errorf("ERROR: invalid room name")
	}

	x, err := strconv.Atoi(parts[1])
	if err != nil {
		return fmt.Errorf("ERROR: invalid room coordinate")
	}

	y, err := strconv.Atoi(parts[2])
	if err != nil {
		return fmt.Errorf("ERROR: invalid room coordinate")
	}

	room := &Room{
		Name:        name,
		X:           x,
		Y:           y,
		Connections: make([]*Room, 0),
	}

	switch command {
	case "##start":
		if colony.Start != nil {
			return fmt.Errorf("ERROR: multiple start rooms")
		}
		room.IsStart = true
		colony.Start = room
	case "##end":
		if colony.End != nil {
			return fmt.Errorf("ERROR: multiple end rooms")
		}
		room.IsEnd = true
		colony.End = room
	}

	if _, exists := colony.Rooms[name]; exists {
		return fmt.Errorf("ERROR: duplicate room name")
	}

	colony.Rooms[name] = room
	return nil
}

// parseLink parses a link line and adds it to the colony
func parseLink(line string, colony *Colony) error {
	parts := strings.Split(line, "-")
	if len(parts) != 2 {
		return fmt.Errorf("ERROR: invalid link format")
	}

	room1 := colony.Rooms[strings.TrimSpace(parts[0])]
	room2 := colony.Rooms[strings.TrimSpace(parts[1])]

	if room1 == nil || room2 == nil {
		return fmt.Errorf("ERROR: invalid room in link")
	}

	// Check for duplicate links
	for _, conn := range room1.Connections {
		if conn == room2 {
			return nil
		}
	}

	// Add bidirectional connection
	room1.Connections = append(room1.Connections, room2)
	room2.Connections = append(room2.Connections, room1)

	return nil
}

// validateColony checks if the colony is valid
func validateColony(colony *Colony) error {
	if colony.Start == nil {
		return fmt.Errorf("ERROR: missing start room")
	}
	if colony.End == nil {
		return fmt.Errorf("ERROR: missing end room")
	}
	if len(colony.Rooms) < 2 {
		return fmt.Errorf("ERROR: not enough rooms")
	}

	// Check if end is reachable from start
	visited := make(map[*Room]bool)
	queue := []*Room{colony.Start}
	visited[colony.Start] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current == colony.End {
			return nil // Path found
		}

		for _, next := range current.Connections {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	return fmt.Errorf("ERROR: end room not reachable from start")
}
