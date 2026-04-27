package main

import (
	"fmt"
	"log"

	"github.com/gdamore/tcell/v2"

	"Rogue/datalayer"
	"Rogue/domain"
	"Rogue/presentation"
)

func main() {
	var world *domain.Game

	screen, err := tcell.NewScreen()
	if err != nil {
		log.Fatal(err)
	}
	if err := screen.Init(); err != nil {
		log.Fatal(err)
	}
	defer screen.Fini()

	quit := false
	isHelp := false
	showGameOver := false
	for !quit {
		if !isHelp {
			presentation.RenderTitle(screen)
		} else {
			presentation.RenderHelp(screen)
		}
		runGame := 1
		switch presentation.ParseInputMenu(screen, isHelp) {
		case 1:
			if world != nil {
				if err := datalayer.RecordAttempt(world); err != nil {
					log.Printf("cannot store attempt: %v", err)
				}
			}
			world = domain.NewGame()
			if err := datalayer.SaveGame(world); err != nil {
				log.Printf("cannot save new game: %v", err)
			}
			runGame = 0
		case 2:
			loaded, err := datalayer.LoadGame()
			if err != nil {
				if err == datalayer.ErrNoSave {
					presentation.RenderLeaderboard(screen, []string{"No saved session found"})
				} else {
					presentation.RenderLeaderboard(screen, []string{fmt.Sprintf("Failed to load save: %v", err)})
				}
				break
			}
			world = loaded
			runGame = 0
		case 3:
			attempts, err := datalayer.LoadAttempts()
			if err != nil {
				presentation.RenderLeaderboard(screen, []string{fmt.Sprintf("Failed to load leaderboard: %v", err)})
				break
			}
			lines := make([]string, 0, len(attempts))
			for i, a := range attempts {
				lines = append(lines, fmt.Sprintf("%d) G:%d Lv:%d Tm:%d Kl:%d Mov:%d HitD:%d HitR:%d F:%d Elx:%d Scr:%d | %s",
					i+1, a.Gold, a.ReachedLevel, a.Treasure, a.Kills, a.TilesTraveled,
					a.HitsDealt, a.HitsReceived, a.ConsumedFood, a.ConsumedElixirs, a.ConsumedScrolls,
					a.FinishedAt.Format("2006-01-02 15:04:05")))
			}
			presentation.RenderLeaderboard(screen, lines)
		case 4:
			isHelp = !isHelp
		case 5:
			quit = true
		}
		for runGame == 0 {
			presentation.RenderGame(world, screen)
			showGameOver = false
			runGame = presentation.ParseInputGame(world, screen)
			if runGame == 1 {
				if err := datalayer.RecordAttempt(world); err != nil {
					log.Printf("cannot store attempt: %v", err)
				}
				if err := datalayer.DeleteSave(); err != nil {
					log.Printf("cannot delete save: %v", err)
				}
				showGameOver = true
				break
			}
			if runGame == 2 {
				if err := datalayer.SaveGame(world); err != nil {
					log.Printf("cannot store attempt: %v", err)
				}
				break
			}
			if runGame == 0 {
				runGame = world.EnemiesTurn()
			}
			if runGame == 1 {
				if err := datalayer.RecordAttempt(world); err != nil {
					log.Printf("cannot store attempt: %v", err)
				}
				if err := datalayer.DeleteSave(); err != nil {
					log.Printf("cannot delete save: %v", err)
				}
				showGameOver = true
				break
			}
			if err := datalayer.SaveGame(world); err != nil {
				log.Printf("cannot save game state: %v", err)
			}
		}
		if world != nil && showGameOver {
			presentation.RenderGameEnd(world, screen)
			world = nil
		}
	}

}
