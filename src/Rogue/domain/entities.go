package domain

import (
	"math/rand/v2"
)

type Game struct {
	Width, Height int
	Enemies       []*Enemy
	Grid          [80][24]Entity
	Explored      [80][24]bool
	Visible       [80][24]bool
	Player        Character
	dungeon       GameSession
	Level         int
	Stats         Statistics
}

type Statistics struct {
	Treasure        int
	Level           int
	Kills           int
	ConsumedFood    int
	ConsumedElixirs int
	ConsumedScrolls int
	HitsDealt       int
	HitsRecieved    int
	TilesTraveled   int
}

type GameSession struct {
	seed1 uint64
	seed2 uint64
	rng   *rand.Rand
	level [21]Level
}

type Point struct {
	X, Y int
}

type Level struct {
	startRoomi int
	chuteRoomi int
	startPos   Point
	chutePos   Point
	Layout     [9]Room
	corridors  Corridor
}

func (l *Level) FindRoom(x, y int) *Room {
	for i := range l.Layout {
		r := &l.Layout[i]
		if x >= r.ULCorner.X && x < r.ULCorner.X+r.width &&
			y >= r.ULCorner.Y && y < r.ULCorner.Y+r.height {
			return r
		}
	}
	return nil
}

type Room struct {
	ULCorner                   Point
	width, height              int
	nDoor, wDoor, sDoor, eDoor Point
	roomID                     int
}

type Corridor struct {
	connections map[int][]int
	turns       map[int][]Point
}

type Backpack struct {
	Weapons [10]*Item
	Food    [10]*Item
	Elixirs [10]*Item
	Scrolls [10]*Item
	Gold    int
}

type Entity interface {
	GetX() int
	GetY() int
	SetX(int)
	SetY(int)
	GetRune() rune
	GetColor() Color
	IsBlocking() bool
	GetUnderlay() Entity
	SetUnderlay(Entity)
	Interact(Entity)
}

type ActiveEffect struct {
	Strength  int
	Dexterity int
	MaxHp     int
	TurnsLeft int
}

type Character struct {
	MaxHp         int
	HP            int
	Dex           int
	Strength      int
	SleepTurns    int
	ActiveEffects []ActiveEffect
	WeaponSlot    int // 0 = unequipped, 1-9 = slot index
	Pos           Point
	standingOn    Entity
	game          *Game
	Inventory     Backpack
}

func (c *Character) GetX() int     { return c.Pos.X }
func (c *Character) GetY() int     { return c.Pos.Y }
func (c *Character) SetX(x int)    { c.Pos.X = x }
func (c *Character) SetY(y int)    { c.Pos.Y = y }
func (c *Character) GetRune() rune { return '@' }
func (c *Character) GetColor() Color {
	return ColorWhite
}
func (c *Character) IsBlocking() bool     { return true }
func (c *Character) GetUnderlay() Entity  { return c.standingOn }
func (c *Character) SetUnderlay(e Entity) { c.standingOn = e }
func (c *Character) Interact(e Entity) {
	if enemy, ok := e.(*Enemy); ok {
		if Attack(enemy, c, c.game.dungeon.rng) == true {
			c.game.Stats.HitsRecieved++
		}
	}
}

func (c *Character) GetHP() int       { return c.HP }
func (c *Character) SetHP(hp int)     { c.HP = hp }
func (c *Character) GetStrength() int { return c.Strength }
func (c *Character) GetDex() int      { return c.Dex }
func (c *Character) ReduceMaxHp(amount int) {
	c.MaxHp -= amount
	if c.MaxHp < 0 {
		c.MaxHp = 0
	}
	if c.HP > c.MaxHp {
		c.HP = c.MaxHp
	}
}

func (c *Character) IsAsleep() bool {
	return c.SleepTurns > 0
}

func (c *Character) TickEffects() {
	remaining := c.ActiveEffects[:0]
	for _, e := range c.ActiveEffects {
		e.TurnsLeft--
		if e.TurnsLeft <= 0 {
			c.Strength -= e.Strength
			c.Dex -= e.Dexterity
			c.MaxHp -= e.MaxHp
			if c.HP > c.MaxHp {
				if c.MaxHp <= 0 {
					c.HP = 1
				} else {
					c.HP = c.MaxHp
				}
			}
		} else {
			remaining = append(remaining, e)
		}
	}
	c.ActiveEffects = remaining
}

type Wall struct {
	posX, posY int
	isVertical bool
}

func (w *Wall) GetX() int  { return w.posX }
func (w *Wall) GetY() int  { return w.posY }
func (w *Wall) SetX(x int) { w.posX = x }
func (w *Wall) SetY(y int) { w.posY = y }
func (w *Wall) GetRune() rune {
	if w.isVertical {
		return '|'
	}
	return '-'
}
func (w *Wall) GetColor() Color {
	return ColorOrange
}
func (w *Wall) IsBlocking() bool     { return true }
func (w *Wall) GetUnderlay() Entity  { return nil }
func (w *Wall) SetUnderlay(e Entity) {}
func (w *Wall) Interact(e Entity)    {}

type Door struct {
	posX, posY int
	isOpen     bool
}

func (d *Door) GetX() int  { return d.posX }
func (d *Door) GetY() int  { return d.posY }
func (d *Door) SetX(x int) { d.posX = x }
func (d *Door) SetY(y int) { d.posY = y }
func (d *Door) GetRune() rune {
	return '+'
}
func (d *Door) GetColor() Color {
	return ColorYellow
}

func (d *Door) IsBlocking() bool     { return false }
func (d *Door) GetUnderlay() Entity  { return nil }
func (d *Door) SetUnderlay(e Entity) {}
func (d *Door) Interact(e Entity) {
}

type Floor struct {
	posX, posY int
	RoomID     int
}

func (f *Floor) GetX() int     { return f.posX }
func (f *Floor) GetY() int     { return f.posY }
func (f *Floor) SetX(x int)    { f.posX = x }
func (f *Floor) SetY(y int)    { f.posY = y }
func (f *Floor) GetRune() rune { return '.' }
func (f *Floor) GetColor() Color {
	return ColorBrown
}
func (f *Floor) IsBlocking() bool     { return false }
func (f *Floor) GetUnderlay() Entity  { return nil }
func (f *Floor) SetUnderlay(e Entity) {}
func (f *Floor) Interact(e Entity)    {}

type CorridorTile struct {
	posX, posY int
}

func (c *CorridorTile) GetX() int     { return c.posX }
func (c *CorridorTile) GetY() int     { return c.posY }
func (c *CorridorTile) SetX(x int)    { c.posX = x }
func (c *CorridorTile) SetY(y int)    { c.posY = y }
func (c *CorridorTile) GetRune() rune { return '#' }
func (c *CorridorTile) GetColor() Color {
	return ColorYellow
}
func (c *CorridorTile) IsBlocking() bool     { return false }
func (c *CorridorTile) GetUnderlay() Entity  { return nil }
func (c *CorridorTile) SetUnderlay(e Entity) {}
func (c *CorridorTile) Interact(e Entity)    {}

type TrapChute struct {
	posX, posY int
}

func (t *TrapChute) GetX() int     { return t.posX }
func (t *TrapChute) GetY() int     { return t.posY }
func (t *TrapChute) SetX(x int)    { t.posX = x }
func (t *TrapChute) SetY(y int)    { t.posY = y }
func (t *TrapChute) GetRune() rune { return '=' }
func (t *TrapChute) GetColor() Color {
	return ColorYellow
}
func (t *TrapChute) IsBlocking() bool     { return true }
func (t *TrapChute) GetUnderlay() Entity  { return nil }
func (t *TrapChute) SetUnderlay(e Entity) {}
func (t *TrapChute) Interact(e Entity) {
	if player, ok := e.(*Character); ok {
		player.game.LevelUp()
	}
}

type Item struct {
	posX, posY int
	standingOn Entity

	Type    string
	Subtype string

	Health    int
	MaxHealth int
	Dexterity int
	Strength  int
	Value     int
}

func (i *Item) GetX() int  { return i.posX }
func (i *Item) GetY() int  { return i.posY }
func (i *Item) SetX(x int) { i.posX = x }
func (i *Item) SetY(y int) { i.posY = y }
func (i *Item) GetRune() rune {
	switch i.Type {
	case "weapon":
		return ')'
	case "food":
		return '%'
	case "scroll":
		return '?'
	case "elixir":
		return '!'
	case "treasure":
		return '$'
	default:
		return 'e'
	}
}
func (i *Item) GetColor() Color {
	switch i.Type {
	case "weapon":
		return ColorWhite
	case "food":
		return ColorGreen
	case "scroll":
		return ColorLightCyan
	case "elixir":
		return ColorDarkMagenta
	case "treasure":
		return ColorYellow
	default:
		return ColorDefault
	}
}
func (i *Item) IsBlocking() bool     { return false }
func (i *Item) GetUnderlay() Entity  { return i.standingOn }
func (i *Item) SetUnderlay(e Entity) { i.standingOn = e }
func (i *Item) Interact(e Entity) {
	if character, ok := e.(*Character); ok {
		if character.game != nil {
			if AddToInventory(&character.Inventory, i, character.game) {
				character.game.RemoveEntity(i)
			}
		}
	}
}
