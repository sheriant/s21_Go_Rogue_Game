package presentation

import (
	"github.com/gdamore/tcell/v2"

	"Rogue/domain"
)

func ParseInputGame(world *domain.Game, screen tcell.Screen) int {
	ev := screen.PollEvent()
	switch ev := ev.(type) {
	case *tcell.EventKey:

		switch ev.Key() {
		case tcell.KeyCtrlC, tcell.KeyEscape:
			return RenderInGameMenu(screen)
		}
		switch ev.Rune() {
		case 'w', 'a', 's', 'd':
			world.MovePlayer(ev.Rune())
			if world.Level == 21 {
				return 1
			}
		case 'h':
			OpenWeaponMenu(world, screen)
		case 'j':
			OpenFoodMenu(world, screen)
		case 'k':
			OpenElixirMenu(world, screen)
		case 'e':
			OpenScrollMenu(world, screen)
		}
	}
	return 0
}

func ParseInputMenu(screen tcell.Screen, isHelp bool) int {
	ev := screen.PollEvent()
	switch ev := ev.(type) {
	case *tcell.EventKey:
		if (ev.Rune() == 'n' || ev.Rune() == 'N') && !isHelp {
			return 1
		}
		if (ev.Rune() == 'c' || ev.Rune() == 'C') && !isHelp {
			return 2
		}
		if (ev.Rune() == 'l' || ev.Rune() == 'L') && !isHelp {
			return 3
		}
		if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC || ev.Rune() == 'q' || ev.Rune() == 'Q' {
			if isHelp {
				return 4
			} else {
				return 5
			}
		}
		if ev.Key() == tcell.KeyRune && !isHelp {
			return int(ev.Rune() - '0')
		}
	}
	return 0
}
