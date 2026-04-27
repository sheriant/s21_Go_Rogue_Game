package domain

import (
	"math/rand/v2"
)

func (r *Room) GenerateRoom(g GameSession, i int) {
	//r.width = g.rng.IntN(23) + 4
	r.roomID = i
	if g.rng.IntN(100) < 70 {
		r.width = g.rng.IntN(15) + 4 // 4-18
	} else {
		r.width = g.rng.IntN(14) + 13 // 18-26
	}
	r.height = g.rng.IntN(4) + 4
	gridX := (i % 3) * 27
	gridY := (i / 3) * 8
	r.ULCorner.X = gridX + g.rng.IntN(26-r.width+1)
	r.ULCorner.Y = gridY + g.rng.IntN(7-r.height+1)

	r.nDoor = Point{
		X: r.ULCorner.X + g.rng.IntN(r.width-2) + 1,
		Y: r.ULCorner.Y,
	}
	r.sDoor = Point{
		X: r.ULCorner.X + g.rng.IntN(r.width-2) + 1,
		Y: r.ULCorner.Y + r.height - 1,
	}
	r.wDoor = Point{
		X: r.ULCorner.X,
		Y: r.ULCorner.Y + g.rng.IntN(r.height-2) + 1,
	}
	r.eDoor = Point{
		X: r.ULCorner.X + r.width - 1,
		Y: r.ULCorner.Y + g.rng.IntN(r.height-2) + 1,
	}
}

func getValidCorridors() map[int][]int {
	return map[int][]int{
		0: {1, 3},
		1: {0, 2, 4},
		2: {1, 5},
		3: {0, 4, 6},
		4: {1, 3, 5, 7},
		5: {2, 4, 8},
		6: {3, 7},
		7: {4, 6, 8},
		8: {5, 7},
	}
}

func (c *Corridor) isConnected(room1, room2 int) bool {
	for _, conn := range c.connections[room1] {
		if conn == room2 {
			return true
		}
	}
	return false
}

func addCorridor(c map[int][]int, i int, n int) {
	c[i] = append(c[i], n)
	c[n] = append(c[n], i)
}

func (c *Corridor) setCorridors(g GameSession) {
	c.connections = make(map[int][]int)
	var isConnected [9]bool
	validCorridors := getValidCorridors()

	for room := range validCorridors {
		c.connections[room] = []int{}
	}

	startRoom := g.rng.IntN(9)
	neighbors := validCorridors[startRoom]
	neighbor := neighbors[g.rng.IntN(len(neighbors))]
	addCorridor(c.connections, startRoom, neighbor)
	isConnected[startRoom] = true
	isConnected[neighbor] = true

	order := []int{0, 1, 2, 3, 4, 5, 6, 7, 8}
	g.rng.Shuffle(len(order), func(i, j int) {
		order[i], order[j] = order[j], order[i]
	})

	allConnected := false
	for !allConnected {
		for _, i := range order {
			if !isConnected[i] {
				connectedNeighbors := []int{}
				for _, neighbor := range validCorridors[i] {
					if isConnected[neighbor] {
						connectedNeighbors = append(connectedNeighbors, neighbor)
					}
				}
				if len(connectedNeighbors) > 0 {
					chosen := connectedNeighbors[g.rng.IntN(len(connectedNeighbors))]
					addCorridor(c.connections, i, chosen)
					isConnected[i] = true
				}
			}
		}
		allConnected = true
		for i := range isConnected {
			if !isConnected[i] {
				allConnected = false
				break
			}
		}
	}

	allConnected = false
}

func (c *Corridor) calculateTurnPoint(g GameSession, l Level, i, j, iConnection int) {
	room1 := l.Layout[i]
	room2 := l.Layout[iConnection]
	numDiff := i - iConnection

	var door1, door2 Point
	isStraight := false

	switch numDiff {
	case 1:
		door1 = room1.wDoor
		door2 = room2.eDoor
		isStraight = door1.Y == door2.Y

	case -1:
		door1 = room1.eDoor
		door2 = room2.wDoor
		isStraight = door1.Y == door2.Y

	case 3:
		door1 = room1.nDoor
		door2 = room2.sDoor
		isStraight = door1.X == door2.X

	case -3:
		door1 = room1.sDoor
		door2 = room2.nDoor
		isStraight = door1.X == door2.X
	}
	if isStraight {
		c.turns[i][j] = Point{X: -1, Y: -1}
		return
	}

	xMin := min(door1.X, door2.X) + 1
	yMin := min(door1.Y, door2.Y) + 1
	xMax := max(door1.X, door2.X) - 1
	yMax := max(door1.Y, door2.Y) - 1
	xRange := xMax - xMin
	if xRange < 1 {
		xRange = 1
	}
	yRange := yMax - yMin
	if yRange < 1 {
		yRange = 1
	}

	c.turns[i][j] = Point{
		Y: yMin + g.rng.IntN(yRange),
		X: xMin + g.rng.IntN(xRange),
	}
}

func (c *Corridor) setCorner(g GameSession, l Level) {
	var hasCorners [9]bool
	c.turns = make(map[int][]Point)
	for i := 0; i < 9; i++ {
		c.turns[i] = make([]Point, len(c.connections[i]))
	}
	for i := 0; i < 9; i++ {
		for j, iConnection := range c.connections[i] {
			if hasCorners[iConnection] {
				continue
			}
			c.calculateTurnPoint(g, l, i, j, iConnection)
		}
		hasCorners[i] = true
	}
}

func (l *Level) GenerateLevel(g GameSession) {
	for i := range l.Layout {
		l.Layout[i].GenerateRoom(g, i)
	}

	l.startRoomi = g.rng.IntN(9)
	l.chuteRoomi = l.startRoomi
	for l.chuteRoomi == l.startRoomi {
		l.chuteRoomi = g.rng.IntN(9)
	}
	startRoom := l.Layout[l.startRoomi]
	l.startPos = Point{
		X: startRoom.ULCorner.X + 1 + g.rng.IntN(startRoom.width-2),
		Y: startRoom.ULCorner.Y + 1 + g.rng.IntN(startRoom.height-2),
	}
	chuteRoom := l.Layout[l.chuteRoomi]
	l.chutePos = Point{
		X: chuteRoom.ULCorner.X + 1 + g.rng.IntN(chuteRoom.width-2),
		Y: chuteRoom.ULCorner.Y + 1 + g.rng.IntN(chuteRoom.height-2),
	}

	l.corridors.setCorridors(g)
	l.corridors.setCorner(g, *l)

}

func (g *GameSession) GenerateDungeon() {
	for i := range g.level {
		g.level[i].GenerateLevel(*g)
	}
}

func GenerateSeed(g *GameSession) {
	g.seed1 = rand.Uint64()
	g.seed2 = rand.Uint64()
	g.rng = rand.New(rand.NewPCG(g.seed1, g.seed2))
}
