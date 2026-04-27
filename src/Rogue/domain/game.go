package domain

func (g *Game) AddEntity(e Entity) {
	if existing := g.Grid[e.GetX()][e.GetY()]; existing != nil {
		if existing.IsBlocking() {
			return
		}

		e.SetUnderlay(existing)
	}

	if enemy, ok := e.(*Enemy); ok {
		g.Enemies = append(g.Enemies, enemy)
	}

	g.Grid[e.GetX()][e.GetY()] = e
}

func (g *Game) RemoveEntity(e Entity) {
	x, y := e.GetX(), e.GetY()
	if underlay := e.GetUnderlay(); underlay != nil {
		g.Grid[x][y] = underlay
	} else {
		g.Grid[x][y] = &Floor{posX: x, posY: y}
	}

	if enemy, ok := e.(*Enemy); ok {
		for i, e := range g.Enemies {
			if e == enemy {
				g.Enemies = append(g.Enemies[:i], g.Enemies[i+1:]...)
				break
			}
		}
	}
}

func (g *Game) MovePlayer(ch rune) {
	if g.Player.IsAsleep() {
		g.Player.SleepTurns--
		return
	}

	oldX, oldY := g.Player.Pos.X, g.Player.Pos.Y
	newX, newY := oldX, oldY
	switch ch {
	case 'w':
		newY--
	case 'd':
		newX++
	case 's':
		newY++
	case 'a':
		newX--
	}
	if g.Grid[newX][newY] == nil {
		return
	}
	if !g.Grid[newX][newY].IsBlocking() {
		g.Grid[newX][newY].Interact(&g.Player)
		g.Grid[oldX][oldY] = g.Player.standingOn
		g.Player.SetX(newX)
		g.Player.SetY(newY)
		g.Player.SetUnderlay(g.Grid[newX][newY])
		g.Grid[newX][newY] = &g.Player

		g.CalculateFOV()
		if floor, ok := g.Player.GetUnderlay().(*Floor); ok {
			g.LightRoom(floor.RoomID)
		}

		g.Stats.TilesTraveled++
	} else {
		g.Grid[newX][newY].Interact(&g.Player)
	}
	g.Player.TickEffects()
}

func (g *Game) CalculateFOV() {
	for x := 0; x < 80; x++ {
		for y := 0; y < 24; y++ {
			g.Visible[x][y] = false
		}
	}

	px, py := g.Player.GetX(), g.Player.GetY()
	g.Visible[px][py] = true
	g.Explored[px][py] = true
	radius := 24
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			nx, ny := px+x, py+y

			if nx < 0 || nx >= 80 || ny < 0 || ny >= 24 {
				continue
			}

			if x*x+y*y <= radius*radius {
				if g.bresenhamLine(px, nx, py, ny) {
					g.Visible[nx][ny] = true
					g.Explored[nx][ny] = true
				}
			}
		}
	}
}

func (g *Game) bresenhamLine(x1, x2, y1, y2 int) bool {
	dx := absInt(x2 - x1)
	sx := -1
	if x1 < x2 {
		sx = 1
	}
	dy := absInt(y2 - y1)
	sy := -1
	if y1 < y2 {
		sy = 1
	}
	err := dx - dy

	x, y := x1, y1
	for {
		if x != x1 || y != y1 {
			if g.Grid[x][y] == nil {
				return false
			} else {
				switch g.Grid[x][y].(type) {
				case *Wall, *CorridorTile, *Door:
					g.Explored[x][y] = true
					g.Visible[x][y] = true
					return false
				}
			}
		}

		if x == x2 && y == y2 {
			break
		}

		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x += sx
		}
		if e2 < dx {
			err += dx
			y += sy
		}
	}
	return true
}

func (g *Game) LightRoom(id int) {
	room := g.dungeon.level[g.Level].Layout[id]
	for y := room.ULCorner.Y; y < room.ULCorner.Y+room.height; y++ {
		for x := room.ULCorner.X; x < room.ULCorner.X+room.width; x++ {
			if g.Grid[x][y] != nil {
				g.Explored[x][y] = true
				g.Visible[x][y] = true
			}
		}
	}
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
