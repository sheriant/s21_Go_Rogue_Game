package domain

import "math/rand/v2"

type Enemy struct {
	Type       string
	HP         int
	Strength   int
	Dexterity  int
	Hostility  int
	posX, posY int
	StandingOn Entity

	Visibility       int
	InvisibleTimer   int
	CurrentDirX      int
	CurrentDirY      int
	TeleportCooldown int
	FirstHitMissed   bool
	RestFlag         bool
	MimicFlag        bool
	MimicItemName    string
	InCombatFlag     bool
	moveCount        int
}

var EnemyTemplates = map[string]*Enemy{
	"zombie": {
		Type:       "zombie",
		HP:         45,
		Strength:   8,
		Dexterity:  4,
		Hostility:  6,
		Visibility: 0,
	},
	"vampire": {
		Type:           "vampire",
		HP:             35,
		Strength:       7,
		Dexterity:      14,
		Hostility:      8,
		Visibility:     0,
		FirstHitMissed: false,
	},
	"ghost": {
		Type:             "ghost",
		HP:               15,
		Strength:         4,
		Dexterity:        12,
		Hostility:        3,
		Visibility:       0,
		InvisibleTimer:   0,
		TeleportCooldown: 0,
	},
	"ogre": {
		Type:       "ogre",
		HP:         60,
		Strength:   18,
		Dexterity:  3,
		Hostility:  5,
		Visibility: 0,
		RestFlag:   false,
	},
	"snakemage": {
		Type:        "snakemage",
		HP:          25,
		Strength:    6,
		Dexterity:   16,
		Hostility:   10,
		Visibility:  0,
		CurrentDirX: 1,
		CurrentDirY: -1,
	},
	"mimic": {
		Type:          "mimic",
		HP:            40,
		Strength:      5,
		Dexterity:     12,
		Hostility:     0,
		Visibility:    0,
		MimicFlag:     true,
		MimicItemName: "chest",
	},
}

func (e *Enemy) GetX() int  { return e.posX }
func (e *Enemy) GetY() int  { return e.posY }
func (e *Enemy) SetX(x int) { e.posX = x }
func (e *Enemy) SetY(y int) { e.posY = y }

func (e *Enemy) GetRune() rune {
	switch e.Type {
	case "zombie":
		return 'z'
	case "vampire":
		return 'v'
	case "ghost":
		if e.Visibility == 1 {
			return e.StandingOn.GetRune()
		}
		return 'g'
	case "ogre":
		return 'O'
	case "snakemage":
		return 's'
	case "mimic":
		if e.MimicFlag {
			switch e.MimicItemName {
			case "weapon":
				return ')'
			case "food":
				return '%'
			case "scroll":
				return '?'
			case "elixir":
				return '!'
			default:
				return '%'
			}
		}
		return 'm'
	default:
		return 'e'
	}
}

func (e *Enemy) GetColor() Color {
	if e.Type == "ghost" && e.Visibility == 1 {
		if e.StandingOn != nil {
			return e.StandingOn.GetColor()
		}
	}

	switch e.Type {
	case "zombie":
		return ColorGreen
	case "vampire":
		return ColorOrange
	case "ghost":
		return ColorWhite
	case "ogre":
		return ColorYellow
	case "snakemage":
		return ColorWhite
	case "mimic":
		if e.MimicFlag {
			switch e.MimicItemName {
			case "chest":
				return ColorYellow
			case "weapon":
				return ColorWhite
			case "food":
				return ColorGreen
			case "scroll":
				return ColorLightCyan
			case "elixir":
				return ColorDarkMagenta
			default:
				return ColorYellow
			}
		}
		return ColorWhite
	default:
		return ColorDefault
	}
}

func (e *Enemy) IsBlocking() bool       { return true }
func (e *Enemy) GetUnderlay() Entity    { return e.StandingOn }
func (e *Enemy) SetUnderlay(ent Entity) { e.StandingOn = ent }
func (e *Enemy) Interact(target Entity) {
	if player, ok := target.(*Character); ok {
		if e.Type == "mimic" && e.MimicFlag {
			e.MimicFlag = false
			e.Hostility = 8
			return
		}

		if Attack(player, e, player.game.dungeon.rng) {
			e.OnSuccessfulHit(player)
			player.game.Stats.HitsDealt++
		}

		if e.HP <= 0 {
			player.game.RemoveEntity(e)

			gold := GetRandomTreasureByValue(player.game.dungeon.rng, e.Type)
			gold.posX = e.posX
			gold.posY = e.posY
			player.game.AddEntity(&gold)

			player.game.Stats.Kills++
		}
	}
}

func (e *Enemy) GetHP() int        { return e.HP }
func (e *Enemy) SetHP(hp int)      { e.HP = hp }
func (e *Enemy) GetStrength() int  { return e.Strength }
func (e *Enemy) GetDexterity() int { return e.Dexterity }
func (e *Enemy) GetDex() int       { return e.Dexterity }

func (e *Enemy) OnFirstHit() bool {
	if e.Type == "vampire" && !e.FirstHitMissed {
		e.FirstHitMissed = true
		return true
	}
	return false
}

func (e *Enemy) OnSuccessfulHit(target *Character) {
	switch e.Type {
	case "vampire":
		target.ReduceMaxHp(5)
	case "ogre":
		e.RestFlag = true
	case "mimic":
		if e.MimicFlag {
			e.MimicFlag = false
			e.Hostility = 8
		}
	case "snakemage":
		if target.game.dungeon.rng.Float64() < 0.4 {
			target.SleepTurns = 1
		}
	}
}
func (e *Enemy) GetHostility() int  { return e.Hostility }
func (e *Enemy) IsAlive() bool      { return e.HP > 0 }
func (e *Enemy) GetSubtype() string { return e.Type }

func (e *Enemy) IsMimicking() bool               { return e.MimicFlag }
func (e *Enemy) GetMimicItem() string            { return e.MimicItemName }
func (e *Enemy) NeedsRest() bool                 { return e.RestFlag }
func (e *Enemy) GetCurrentDirection() (int, int) { return e.CurrentDirX, e.CurrentDirY }
func (e *Enemy) SetCurrentDirection(x, y int)    { e.CurrentDirX, e.CurrentDirY = x, y }
func (e *Enemy) GetVisibility() int              { return e.Visibility }

func (e *Enemy) IsHostileToPlayer(playerX, playerY int) bool {
	dist := abs(e.posX-playerX) + abs(e.posY-playerY)
	return dist <= e.Hostility
}

func (e *Enemy) TakeDamage(amount int) int {
	e.HP -= amount
	if e.HP < 0 {
		e.HP = 0
	}
	return e.HP
}

func cloneTemplate(enemyType string) *Enemy {
	copy := *EnemyTemplates[enemyType]
	return &copy
}

func GetRandomEnemy(rng *rand.Rand, level int) *Enemy {
	var tier int
	switch {
	case level >= 20:
		tier = 4
	case level >= 15:
		tier = 3
	case level >= 10:
		tier = 2
	case level >= 5:
		tier = 1
	}

	tierPercentages := [5][5]int{
		{54, 27, 5, 2, 2},
		{40, 20, 16, 7, 7},
		{32, 16, 22, 10, 10},
		{16, 8, 26, 20, 20},
		{0, 0, 30, 30, 30},
	}

	pct := tierPercentages[tier]
	cumulative := [5]int{
		pct[0],
		pct[0] + pct[1],
		pct[0] + pct[1] + pct[2],
		pct[0] + pct[1] + pct[2] + pct[3],
		pct[0] + pct[1] + pct[2] + pct[3] + pct[4],
	}

	roll := rng.IntN(100) + 1

	switch {
	case roll <= cumulative[0]:
		return cloneTemplate("zombie")
	case roll <= cumulative[1]:
		return cloneTemplate("ghost")
	case roll <= cumulative[2]:
		return cloneTemplate("snakemage")
	case roll <= cumulative[3]:
		return cloneTemplate("ogre")
	case roll <= cumulative[4]:
		return cloneTemplate("vampire")
	default:
		return cloneTemplate("mimic")
	}
}

func GetRandomMimicRune(rng *rand.Rand) string {
	roll := rng.IntN(4)
	switch roll {
	case 0:
		return "weapon"
	case 1:
		return "food"
	case 2:
		return "scroll"
	case 3:
		return "elixir"
	}
	return "food"
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
