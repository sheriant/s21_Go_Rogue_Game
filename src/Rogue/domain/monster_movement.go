package domain

import "container/list"

func (e *Enemy) isWalkable(g *Game, x, y int) bool {
	if x < 0 || x >= 80 || y < 0 || y >= 24 {
		return false
	}
	if g.Grid[x][y] == nil {
		return false
	}

	if _, ok := g.Grid[x][y].(*Door); ok {
		return false
	}

	if _, ok := g.Grid[x][y].(*CorridorTile); ok {
		return false
	}

	return !g.Grid[x][y].IsBlocking()
}

type pathNode struct {
	x, y int
	path []Point
}

func (g *Game) findShortestPath(e *Enemy, startX, startY, targetX, targetY int) []Point {
	if startX == targetX && startY == targetY {
		return []Point{}
	}

	visited := make([][]bool, 80)
	for i := range visited {
		visited[i] = make([]bool, 24)
	}

	queue := list.New()
	queue.PushBack(&pathNode{x: startX, y: startY, path: []Point{}})
	visited[startX][startY] = true

	cardinalDirs := []struct{ dx, dy int }{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

	for queue.Len() > 0 {
		front := queue.Front()
		queue.Remove(front)
		node := front.Value.(*pathNode)

		for _, dir := range cardinalDirs {
			newX, newY := node.x+dir.dx, node.y+dir.dy

			if newX >= 0 && newX < 80 && newY >= 0 && newY < 24 && !visited[newX][newY] {
				isTarget := (newX == targetX && newY == targetY)

				if isTarget || e.isWalkable(g, newX, newY) {
					if isTarget {
						return append(node.path, Point{X: dir.dx, Y: dir.dy})
					}

					visited[newX][newY] = true
					newPath := make([]Point, len(node.path))
					copy(newPath, node.path)
					newPath = append(newPath, Point{X: dir.dx, Y: dir.dy})
					queue.PushBack(&pathNode{x: newX, y: newY, path: newPath})
				}
			}
		}
	}

	return nil
}

func (e *Enemy) findPathToPlayer(g *Game, playerX, playerY int) (int, int) {
	path := g.findShortestPath(e, e.posX, e.posY, playerX, playerY)
	if len(path) > 0 {
		return path[0].X, path[0].Y
	}
	return e.randomMove(g)
}

func (e *Enemy) randomMove(g *Game) (int, int) {
	dirs := []struct{ x, y int }{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
	g.dungeon.rng.Shuffle(len(dirs), func(i, j int) { dirs[i], dirs[j] = dirs[j], dirs[i] })

	for _, dir := range dirs {
		newX, newY := e.posX+dir.x, e.posY+dir.y
		if e.isWalkable(g, newX, newY) {
			return dir.x, dir.y
		}
	}
	return 0, 0
}

func (e *Enemy) standardMove(g *Game, playerX, playerY int, isPathAvailable bool) (int, int) {
	if isPathAvailable && e.IsHostileToPlayer(playerX, playerY) {
		return e.findPathToPlayer(g, playerX, playerY)
	}
	return e.randomMove(g)
}

func (e *Enemy) ghostMove(g *Game, playerX, playerY int, isPathAvailable bool) (int, int) {
	if e.TeleportCooldown <= 0 && !e.IsHostileToPlayer(playerX, playerY) && g.dungeon.rng.IntN(8) == 0 {
		e.TeleportCooldown = 3

		var currentRoom *Room

		if floor, ok := e.StandingOn.(*Floor); ok {
			currentRoom = &g.dungeon.level[g.Level].Layout[floor.RoomID]
		}

		if currentRoom != nil {
			attempts := 0
			for attempts < 50 {
				newX := currentRoom.ULCorner.X + g.dungeon.rng.IntN(currentRoom.width)
				newY := currentRoom.ULCorner.Y + g.dungeon.rng.IntN(currentRoom.height)

				// Must be walkable and not on player
				if e.isWalkable(g, newX, newY) && (newX != playerX || newY != playerY) {
					g.Grid[e.posX][e.posY] = e.StandingOn
					g.Grid[newX][newY] = e
					e.posX, e.posY = newX, newY
					return 0, 0
				}
				attempts++
			}
		}
	}

	if e.TeleportCooldown > 0 {
		e.TeleportCooldown--
	}

	return e.standardMove(g, playerX, playerY, isPathAvailable)
}

func (e *Enemy) ogreMove(g *Game, playerX, playerY int, isPathAvailable bool) (int, int) {
	if e.RestFlag {
		e.RestFlag = false
		return 0, 0
	}

	if isPathAvailable && e.IsHostileToPlayer(playerX, playerY) {
		path := g.findShortestPath(e, e.posX, e.posY, playerX, playerY)
		if len(path) == 0 {
			return e.randomMove(g)
		}

		if len(path) >= 2 {
			step1 := path[0]
			step2 := path[1]
			if e.isWalkable(g, e.posX+step1.X, e.posY+step1.Y) &&
				e.isWalkable(g, e.posX+step1.X+step2.X, e.posY+step1.Y+step2.Y) {
				return step1.X + step2.X, step1.Y + step2.Y
			}
		}

		if len(path) == 1 {
			return path[0].X, path[0].Y
		}

		return e.randomMove(g)
	}

	return e.randomMove(g)
}

func (e *Enemy) mimicMove(g *Game, playerX, playerY int, isPathAvailable bool) (int, int) {
	if e.MimicFlag {
		return 0, 0
	}
	return e.standardMove(g, playerX, playerY, isPathAvailable)
}

func (e *Enemy) snakemageMove(g *Game) (int, int) {
	if e.IsHostileToPlayer(g.Player.GetX(), g.Player.GetY()) {
		return e.findPathToPlayer(g, g.Player.GetX(), g.Player.GetY())
	}

	diagonalDirs := []struct{ x, y int }{
		{-1, -1}, {1, -1}, {-1, 1}, {1, 1},
	}

	if g.dungeon.rng.IntN(5) == 0 {
		currentIdx := 0
		for i, dir := range diagonalDirs {
			if dir.x == e.CurrentDirX && dir.y == e.CurrentDirY {
				currentIdx = i
				break
			}
		}
		currentIdx = (currentIdx + 1) % len(diagonalDirs)
		e.CurrentDirX, e.CurrentDirY = diagonalDirs[currentIdx].x, diagonalDirs[currentIdx].y
	}

	newX, newY := e.posX+e.CurrentDirX, e.posY+e.CurrentDirY

	if !e.isWalkable(g, newX, newY) {
		currentIdx := 0
		for i, dir := range diagonalDirs {
			if dir.x == e.CurrentDirX && dir.y == e.CurrentDirY {
				currentIdx = i
				break
			}
		}
		currentIdx = (currentIdx + 1) % len(diagonalDirs)
		e.CurrentDirX, e.CurrentDirY = diagonalDirs[currentIdx].x, diagonalDirs[currentIdx].y
		newX, newY = e.posX+e.CurrentDirX, e.posY+e.CurrentDirY
	}

	return e.CurrentDirX, e.CurrentDirY
}

func (e *Enemy) GetNextMove(g *Game, playerX, playerY int, isPathAvailable bool) (int, int) {
	switch e.Type {
	case "ghost":
		return e.ghostMove(g, playerX, playerY, isPathAvailable)
	case "ogre":
		return e.ogreMove(g, playerX, playerY, isPathAvailable)
	case "snakemage":
		return e.snakemageMove(g)
	case "mimic":
		return e.mimicMove(g, playerX, playerY, isPathAvailable)
	case "zombie", "vampire":
		return e.standardMove(g, playerX, playerY, isPathAvailable)
	default:
		return e.standardMove(g, playerX, playerY, isPathAvailable)
	}
}

func (e *Enemy) baseUpdateTurn() {
	if e.Visibility == 1 && e.InvisibleTimer > 0 {
		e.InvisibleTimer--
		if e.InvisibleTimer == 0 {
			e.Visibility = 0
		}
	}
}

func (e *Enemy) ghostUpdateTurn(g *Game) {
	if !e.InCombatFlag && e.Visibility == 0 && !e.IsHostileToPlayer(g.Player.GetX(), g.Player.GetY()) && g.dungeon.rng.IntN(10) == 0 {
		e.Visibility = 1
		e.InvisibleTimer = 5
	}
}

func (e *Enemy) mimicUpdateTurn(playerX, playerY int) {
	dist := abs(e.posX-playerX) + abs(e.posY-playerY)
	if dist <= 1 && e.MimicFlag {
		e.MimicFlag = false
		e.Hostility = 8
	}
}

func (e *Enemy) UpdateTurn(g *Game, playerX, playerY int) {
	e.InCombatFlag = e.IsHostileToPlayer(playerX, playerY)

	e.baseUpdateTurn()

	switch e.Type {
	case "ghost":
		e.ghostUpdateTurn(g)
	case "mimic":
		e.mimicUpdateTurn(playerX, playerY)
	}
}

func (g *Game) MoveEnemy(e *Enemy) {
	dx, dy := e.GetNextMove(g, g.Player.GetX(), g.Player.GetY(), true)
	if dx == 0 && dy == 0 {
		return
	}

	newX := e.posX + dx
	newY := e.posY + dy

	if newX < 0 || newX >= 80 || newY < 0 || newY >= 24 {
		return
	}

	isPlayerTarget := (newX == g.Player.GetX() && newY == g.Player.GetY())

	if !isPlayerTarget && !e.isWalkable(g, newX, newY) {
		dx, dy = e.randomMove(g)
		if dx == 0 && dy == 0 {
			return
		}
		newX = e.posX + dx
		newY = e.posY + dy

		if newX < 0 || newX >= 80 || newY < 0 || newY >= 24 {
			return
		}

		if !e.isWalkable(g, newX, newY) {
			return
		}
	}

	target := g.Grid[newX][newY]

	if target == nil {
		return
	}

	if !target.IsBlocking() {
		oldX, oldY := e.posX, e.posY
		g.Grid[oldX][oldY] = e.StandingOn
		e.SetX(newX)
		e.SetY(newY)
		e.StandingOn = target
		g.Grid[newX][newY] = e
	} else {
		target.Interact(e)
	}
}

func (g *Game) EnemiesTurn() int {
	for _, enemy := range g.Enemies {
		if !enemy.IsAlive() {
			continue
		}
		enemy.UpdateTurn(g, g.Player.GetX(), g.Player.GetY())
		g.MoveEnemy(enemy)
	}
	if g.Player.HP == 0 {
		return 1
	}
	return 0
}
