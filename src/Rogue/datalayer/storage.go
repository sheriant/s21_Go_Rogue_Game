package datalayer

import (
	"encoding/json"
	"errors"
	"os"
	"sort"
	"time"

	"Rogue/domain"
)

const (
	saveFilePath        = "savegame.json"
	leaderboardFilePath = "leaderboard.json"
)

var ErrNoSave = errors.New("save file not found")

type SaveFile struct {
	SavedAt  time.Time           `json:"saved_at"`
	Snapshot domain.GameSnapshot `json:"snapshot"`
}

type Attempt struct {
	FinishedAt      time.Time `json:"finished_at"`
	ReachedLevel    int       `json:"reached_level"`
	Gold            int       `json:"gold"`
	Treasure        int       `json:"treasure"`
	Kills           int       `json:"kills"`
	ConsumedFood    int       `json:"consumed_food"`
	ConsumedElixirs int       `json:"consumed_elixirs"`
	ConsumedScrolls int       `json:"consumed_scrolls"`
	HitsDealt       int       `json:"hits_dealt"`
	HitsReceived    int       `json:"hits_received"`
	TilesTraveled   int       `json:"tiles_traveled"`
}

func SaveGame(game *domain.Game) error {
	payload := SaveFile{
		SavedAt:  time.Now(),
		Snapshot: domain.Snapshot(game),
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(saveFilePath, data, 0o644)
}

func LoadGame() (*domain.Game, error) {
	data, err := os.ReadFile(saveFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNoSave
		}
		return nil, err
	}
	var payload SaveFile
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	return domain.NewGameFromSnapshot(payload.Snapshot), nil
}

func RecordAttempt(game *domain.Game) error {
	attempts, err := LoadAttempts()
	if err != nil {
		return err
	}
	attempts = append(attempts, Attempt{
		FinishedAt:      time.Now(),
		ReachedLevel:    game.Level + 1,
		Gold:            game.Player.Inventory.Gold,
		Treasure:        game.Stats.Treasure,
		Kills:           game.Stats.Kills,
		ConsumedFood:    game.Stats.ConsumedFood,
		ConsumedElixirs: game.Stats.ConsumedElixirs,
		ConsumedScrolls: game.Stats.ConsumedScrolls,
		HitsDealt:       game.Stats.HitsDealt,
		HitsReceived:    game.Stats.HitsRecieved,
		TilesTraveled:   game.Stats.TilesTraveled,
	})
	sort.SliceStable(attempts, func(i, j int) bool {
		if attempts[i].Gold != attempts[j].Gold {
			return attempts[i].Gold > attempts[j].Gold
		}
		return attempts[i].ReachedLevel > attempts[j].ReachedLevel
	})
	data, err := json.MarshalIndent(attempts, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(leaderboardFilePath, data, 0o644)
}

func DeleteSave() error {
	return os.Remove(saveFilePath)
}

func LoadAttempts() ([]Attempt, error) {
	data, err := os.ReadFile(leaderboardFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Attempt{}, nil
		}
		return nil, err
	}
	var attempts []Attempt
	if len(data) == 0 {
		return []Attempt{}, nil
	}
	if err := json.Unmarshal(data, &attempts); err != nil {
		return nil, err
	}
	return attempts, nil
}
