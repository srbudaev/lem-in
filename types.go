package main

// Room represents a room in the ant colony
type Room struct {
	Name        string
	X, Y        int
	IsStart     bool
	IsEnd       bool
	Connections []*Room
}

// Colony represents the entire ant colony structure
type Colony struct {
	Rooms    map[string]*Room
	Start    *Room
	End      *Room
	NumAnts  int
	RawInput []string
}

// Path represents a sequence of rooms forming a path
type Path struct {
	Rooms  []*Room
	Length int
}

// Ant represents an ant and its current position
type Ant struct {
	ID       int
	Position *Room
	Path     *Path
	PathIdx  int
	Done     bool
}

// Move represents a single ant movement
type Move struct {
	AntID    int
	RoomName string
}

// Turn represents all moves made in one turn
type Turn struct {
	Moves []Move
}
