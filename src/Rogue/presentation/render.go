package presentation

import (
	"github.com/gdamore/tcell/v2"

	"Rogue/domain"
)

func ConvertToTCell(c domain.Color) tcell.Style {
	switch c {
	case domain.ColorWhite:
		return tcell.StyleDefault.Foreground(tcell.ColorWhite)
	case domain.ColorOrange:
		return tcell.StyleDefault.Foreground(tcell.ColorOrange)
	case domain.ColorYellow:
		return tcell.StyleDefault.Foreground(tcell.ColorYellow)
	case domain.ColorBrown:
		return tcell.StyleDefault.Foreground(tcell.ColorBrown)
	case domain.ColorGreen:
		return tcell.StyleDefault.Foreground(tcell.ColorGreen)
	case domain.ColorLightCyan:
		return tcell.StyleDefault.Foreground(tcell.ColorLightCyan)
	case domain.ColorDarkMagenta:
		return tcell.StyleDefault.Foreground(tcell.ColorDarkMagenta)
	case domain.ColorGray:
		return tcell.StyleDefault.Foreground(tcell.ColorGray)
	default:
		return tcell.StyleDefault
	}
}

func RenderGame(g *domain.Game, screen tcell.Screen) {
	screen.Clear()
	for x := 0; x < 80; x++ {
		for y := 0; y < 24; y++ {
			var ch rune = ' '
			var style tcell.Style = tcell.StyleDefault
			entity := g.Grid[x][y]
			if entity != nil {
				if g.Visible[x][y] {
					ch = entity.GetRune()
					style = ConvertToTCell(entity.GetColor())
				} else if g.Explored[x][y] {
					switch entity.(type) {
					case *domain.Wall, *domain.CorridorTile, *domain.Door:
						ch = entity.GetRune()
						style = ConvertToTCell(domain.ColorGray)
					}
				}
				screen.SetContent(x, y, ch, nil, style)
			}
		}
	}
	PrintPlayerInfo(tcell.StyleDefault, screen, g)
	screen.Show()
}

func RenderInGameMenu(screen tcell.Screen) int {
	clearRegion(screen, 30, 8, 20, 7)
	drawBox(screen, 30, 8, 20, 7, tcell.StyleDefault)
	PutString(31, 9, "1) Continue", tcell.StyleDefault, screen)
	PutString(31, 11, "2) Save & Quit", tcell.StyleDefault, screen)
	PutString(31, 13, "3) Abandon & Quit", tcell.StyleDefault, screen)
	screen.Show()

	for {
		ev := screen.PollEvent()
		switch ev := ev.(type) {
		case *tcell.EventKey:
			switch ev.Key() {
			case tcell.KeyEscape:
				return 0
			}
			switch ev.Rune() {
			case '1':
				return 0
			case '2':
				return 2
			case '3':
				return 1
			}
		}
	}
}

func RenderTitle(screen tcell.Screen) {
	screen.Clear()
	PutString(32, 6, "1) New Game", tcell.StyleDefault, screen)
	PutString(32, 8, "2) Continue Game", tcell.StyleDefault, screen)
	PutString(32, 10, "3) Leaderboard", tcell.StyleDefault, screen)
	PutString(32, 12, "4) Help", tcell.StyleDefault, screen)
	PutString(32, 14, "5) Quit", tcell.StyleDefault, screen)
	screen.Show()
}
func RenderHelp(screen tcell.Screen) {
	screen.Clear()
	PutString(1, 1, "Controls:", tcell.StyleDefault, screen)
	PutString(1, 2, "w - Move up", tcell.StyleDefault, screen)
	PutString(1, 3, "a - Move left", tcell.StyleDefault, screen)
	PutString(1, 4, "s - Move down", tcell.StyleDefault, screen)
	PutString(1, 5, "d - Move right", tcell.StyleDefault, screen)

	PutString(1, 7, "h - Open weapons", tcell.StyleDefault, screen)
	PutString(1, 8, "j - Open food", tcell.StyleDefault, screen)
	PutString(1, 9, "k - Open elixirs", tcell.StyleDefault, screen)
	PutString(1, 10, "e - Open scrolls", tcell.StyleDefault, screen)
	PutString(1, 11, "In inventory, press 1-9 to use consumeables", tcell.StyleDefault, screen)
	PutString(1, 12, "Press 0 to unequip weapon", tcell.StyleDefault, screen)

	PutString(50, 1, "Entities:", tcell.StyleDefault, screen)
	PutString(50, 2, "@ - Player", ConvertToTCell(domain.ColorWhite), screen)
	PutString(50, 3, "|/- - Wall", ConvertToTCell(domain.ColorOrange), screen)
	PutString(50, 4, "+ - Door", ConvertToTCell(domain.ColorYellow), screen)
	PutString(50, 5, ". - Floor", ConvertToTCell(domain.ColorBrown), screen)
	PutString(50, 6, "# - Corridor", ConvertToTCell(domain.ColorYellow), screen)
	PutString(50, 7, "= - Trap/Chute", ConvertToTCell(domain.ColorYellow), screen)
	PutString(50, 8, ") - Weapon", ConvertToTCell(domain.ColorWhite), screen)
	PutString(50, 9, "% - Food", ConvertToTCell(domain.ColorGreen), screen)
	PutString(50, 10, "? - Scroll", ConvertToTCell(domain.ColorLightCyan), screen)
	PutString(50, 11, "! - Elixir", ConvertToTCell(domain.ColorDarkMagenta), screen)
	PutString(50, 12, "$ - Treasure", ConvertToTCell(domain.ColorYellow), screen)
	screen.Show()
}

func RenderLeaderboard(screen tcell.Screen, lines []string) {
	screen.Clear()

	if len(lines) == 0 {
		PutString(1, 3, "No attempts yet", tcell.StyleDefault, screen)
	} else {
		PutString(1, 1, "Leaderboard (best attempts)", tcell.StyleDefault, screen)
		for i, line := range lines {
			PutString(1, 3+i, line, tcell.StyleDefault, screen)
		}
	}
	screen.Show()
	screen.PollEvent()
}

func RenderGameEnd(g *domain.Game, screen tcell.Screen) {
	screen.Clear()
	if g.Level == 21 {
		PutString(30, 4, "DUNGEON CONQUERED", tcell.StyleDefault, screen)
	} else {
		PutString(34, 4, "GAME OVER", tcell.StyleDefault, screen)
	}
	statsStartY := 7
	PutString(25, statsStartY, "========== STATS ==========", tcell.StyleDefault, screen)
	PutString(27, statsStartY+1, "      Level: ", tcell.StyleDefault, screen)
	PutNumber(41, statsStartY+1, g.Stats.Level+1, tcell.StyleDefault, screen)
	PutString(27, statsStartY+2, "   Treasure: ", tcell.StyleDefault, screen)
	PutNumber(41, statsStartY+2, g.Stats.Treasure, tcell.StyleDefault, screen)
	PutString(27, statsStartY+3, "      Kills: ", tcell.StyleDefault, screen)
	PutNumber(41, statsStartY+3, g.Stats.Kills, tcell.StyleDefault, screen)
	PutString(27, statsStartY+4, "Tiles Moved: ", tcell.StyleDefault, screen)
	PutNumber(41, statsStartY+4, g.Stats.TilesTraveled, tcell.StyleDefault, screen)
	PutString(27, statsStartY+5, " Hits Dealt: ", tcell.StyleDefault, screen)
	PutNumber(41, statsStartY+5, g.Stats.HitsDealt, tcell.StyleDefault, screen)
	PutString(27, statsStartY+6, " Hits Taken: ", tcell.StyleDefault, screen)
	PutNumber(41, statsStartY+6, g.Stats.HitsRecieved, tcell.StyleDefault, screen)
	PutString(27, statsStartY+7, "       Food: ", tcell.StyleDefault, screen)
	PutNumber(41, statsStartY+7, g.Stats.ConsumedFood, tcell.StyleDefault, screen)
	PutString(27, statsStartY+8, "    Elixirs: ", tcell.StyleDefault, screen)
	PutNumber(41, statsStartY+8, g.Stats.ConsumedElixirs, tcell.StyleDefault, screen)
	PutString(27, statsStartY+9, "    Scrolls: ", tcell.StyleDefault, screen)
	PutNumber(41, statsStartY+9, g.Stats.ConsumedScrolls, tcell.StyleDefault, screen)
	PutString(25, statsStartY+10, "============================", tcell.StyleDefault, screen)
	PutString(25, statsStartY+11, "Press any key to exit...", tcell.StyleDefault, screen)
	screen.Show()

	for ev := screen.PollEvent(); ; {
		switch ev.(type) {
		case *tcell.EventKey:
			return
		}
	}
}

func PutString(x, y int, str string, style tcell.Style, screen tcell.Screen) {
	for i, r := range str {
		screen.SetContent(x+i, y, r, nil, style)
	}
}

func PutNumber(x, y int, num int, style tcell.Style, screen tcell.Screen) {
	offsetX := 2
	for num/10 != 0 {
		digit := num % 10
		screen.SetContent(x+offsetX, y, rune('0'+digit), nil, style)
		offsetX--
		num = num / 10
	}
	screen.SetContent(x+offsetX, y, rune('0'+num), nil, style)
}

func PrintPlayerInfo(style tcell.Style, screen tcell.Screen, g *domain.Game) {

	player := &g.Player

	x := 0
	PutString(x, 23, "Level:", style, screen)
	PutNumber(x+5, 23, g.Level+1, style, screen)

	x += 10
	PutString(x, 23, "Gold:", style, screen)
	PutNumber(x+7, 23, player.Inventory.Gold, style, screen)

	x += 12
	PutString(x, 23, "HP: ", style, screen)
	PutNumber(x+4, 23, player.HP, style, screen)
	PutString(x+7, 23, "/", style, screen)
	PutNumber(x+8, 23, player.MaxHp, style, screen)

	x += 13
	PutString(x, 23, "Str: ", style, screen)
	PutNumber(x+5, 23, player.Strength, style, screen)

	x += 10
	PutString(x, 23, "Dex: ", style, screen)
	PutNumber(x+5, 23, player.Dex, style, screen)
}
