package domain

func NewGame() *Game {
	game := &Game{
		Width:  80,
		Height: 24,
		Level:  0,
	}

	game.Grid = [80][24]Entity{}

	GenerateSeed(&game.dungeon)
	game.dungeon.GenerateDungeon()

	currentLevel := game.dungeon.level[game.Level]

	DrawCorridor(game, currentLevel)
	PlaceTrapChute(game, currentLevel)
	for _, room := range currentLevel.Layout {
		DrawRoom(game, room)
	}

	game.Player = Character{
		Pos:        currentLevel.startPos,
		MaxHp:      100,
		HP:         100,
		Strength:   10,
		Dex:        10,
		standingOn: game.Grid[currentLevel.chutePos.X][currentLevel.startPos.Y],
		game:       game,
	}
	game.AddEntity(&game.Player)
	game.CalculateFOV()
	if floor, ok := game.Player.GetUnderlay().(*Floor); ok {
		game.LightRoom(floor.RoomID)
	}

	return game
}

func (g *Game) LevelUp() {
	if g.Level < 20 {
		g.Level++
		g.Stats.Level = g.Level
		g.Grid = [80][24]Entity{}
	}
	for x := 0; x < 80; x++ {
		for y := 0; y < 24; y++ {
			g.Visible[x][y] = false
			g.Explored[x][y] = false
		}
	}

	currentLevel := g.dungeon.level[g.Level]

	DrawCorridor(g, currentLevel)
	PlaceTrapChute(g, currentLevel)
	for _, room := range currentLevel.Layout {
		DrawRoom(g, room)
	}

	g.Player.Pos = currentLevel.startPos
	g.Player.standingOn = g.Grid[currentLevel.chutePos.X][currentLevel.startPos.Y]
	g.AddEntity(&g.Player)
	g.CalculateFOV()
	if floor, ok := g.Player.GetUnderlay().(*Floor); ok {
		g.LightRoom(floor.RoomID)
	}
}

func PlaceTrapChute(g *Game, level Level) {
	chutePos := level.chutePos

	trapChute := &TrapChute{
		posX: chutePos.X,
		posY: chutePos.Y,
	}

	underlay := g.Grid[chutePos.X][chutePos.Y]

	trapChute.SetUnderlay(underlay)

	g.AddEntity(trapChute)
}

func PlaceItem(g *Game, x, y int) {
	roll := g.dungeon.rng.IntN(100)
	var item *Item
	switch {
	case roll < 30:
		item = GetRandomPotionByRarity(g.dungeon.rng)
	case roll < 60:
		item = GetRandomFoodByRarity(g.dungeon.rng)
	case roll < 80:
		item = GetRandomScrollByRarity(g.dungeon.rng)
	case roll < 100:
		item = GetRandomWeaponByRarity(g.dungeon.rng)
	}
	item.posX = x
	item.posY = y
	g.AddEntity(item)
}

func PlaceEnemy(g *Game, x, y int) {
	var monster *Enemy
	monster = GetRandomEnemy(g.dungeon.rng, g.Level)
	if monster.Type == "mimic" {
		monster.MimicItemName = GetRandomMimicRune(g.dungeon.rng)
	}
	monster.posX = x
	monster.posY = y
	g.AddEntity(monster)
}

func DrawRoom(g *Game, r Room) {
	maxItems := 4 - g.Level/6
	curItems := 0
	maxEnemies := 1 + g.Level/6
	curEnemies := 0
	for y := r.ULCorner.Y; y < r.ULCorner.Y+r.height; y++ {
		for x := r.ULCorner.X; x < r.ULCorner.X+r.width; x++ {
			if g.Grid[x][y] == nil {
				if y == r.ULCorner.Y || y == r.ULCorner.Y+r.height-1 {
					g.AddEntity(&Wall{posX: x, posY: y, isVertical: false})
				} else if x == r.ULCorner.X || x == r.ULCorner.X+r.width-1 {
					g.AddEntity(&Wall{posX: x, posY: y, isVertical: true})
				} else {
					g.AddEntity(&Floor{posX: x, posY: y, RoomID: r.roomID})
					if r.roomID != g.dungeon.level[g.Level].startRoomi {
						if curItems < maxItems && g.dungeon.rng.IntN(100) < 5 {
							PlaceItem(g, x, y)
							curItems++
						}

						if curEnemies < maxEnemies && g.dungeon.rng.IntN(100) < 5 {
							PlaceEnemy(g, x, y)
							curEnemies++
						}
					}
				}
			}
		}
	}
}

func DrawCorridor(g *Game, f Level) {
	for i, room1 := range f.Layout {
		for j, neighbors := range f.corridors.connections[i] {
			numDiff := i - neighbors
			room2 := f.Layout[neighbors]
			var door1, door2 Point
			isHorizontal := false

			switch numDiff {
			case 1:
				door1 = room1.wDoor
				door2 = room2.eDoor
				isHorizontal = true
			case -1:
				door1 = room1.eDoor
				door2 = room2.wDoor
				isHorizontal = true
			case 3:
				door1 = room1.nDoor
				door2 = room2.sDoor
			case -3:
				door1 = room1.sDoor
				door2 = room2.nDoor
			}

			turnPoint := f.corridors.turns[i][j]

			if turnPoint.X == 0 && turnPoint.Y == 0 {
				continue
			}

			if turnPoint.X == -1 && turnPoint.Y == -1 {
				drawLineEntities(g, door1, door2, true)
			} else {
				drawLineEntities(g, door1, turnPoint, isHorizontal)
				drawLineEntities(g, turnPoint, door2, !isHorizontal)
			}

			g.AddEntity(&Door{
				posX:   door1.X,
				posY:   door1.Y,
				isOpen: false,
			})
			g.AddEntity(&Door{
				posX:   door2.X,
				posY:   door2.Y,
				isOpen: false,
			})
		}
	}
}

func drawLineEntities(g *Game, from, to Point, isHorizontal bool) {
	dx := to.X - from.X
	dy := to.Y - from.Y
	stepX := 1
	if dx < 0 {
		stepX = -1
	}
	stepY := 1
	if dy < 0 {
		stepY = -1
	}

	x, y := from.X, from.Y

	if isHorizontal {
		for x != to.X {
			x += stepX
			if g.Grid[x][y] == nil {
				g.AddEntity(&CorridorTile{posX: x, posY: y})
			}
		}
		for y != to.Y {
			y += stepY
			if g.Grid[x][y] == nil {
				g.AddEntity(&CorridorTile{posX: x, posY: y})
			}
		}
	} else {
		for y != to.Y {
			y += stepY
			if g.Grid[x][y] == nil {
				g.AddEntity(&CorridorTile{posX: x, posY: y})
			}
		}
		for x != to.X {
			x += stepX
			if g.Grid[x][y] == nil {
				g.AddEntity(&CorridorTile{posX: x, posY: y})
			}
		}
	}
}
