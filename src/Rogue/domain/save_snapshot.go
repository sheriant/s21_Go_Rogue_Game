package domain

import (
	"math/rand/v2"
)

type ItemSnapshot struct {
	Type      string `json:"type"`
	Subtype   string `json:"subtype"`
	Health    int    `json:"health"`
	MaxHealth int    `json:"max_health"`
	Dexterity int    `json:"dexterity"`
	Strength  int    `json:"strength"`
	Value     int    `json:"value"`
}

type BackpackSnapshot struct {
	Weapons [10]*ItemSnapshot `json:"weapons"`
	Food    [10]*ItemSnapshot `json:"food"`
	Elixirs [10]*ItemSnapshot `json:"elixirs"`
	Scrolls [10]*ItemSnapshot `json:"scrolls"`
	Gold    int               `json:"gold"`
}

type CharacterSnapshot struct {
	MaxHP         int              `json:"max_hp"`
	HP            int              `json:"hp"`
	Dex           int              `json:"dex"`
	Strength      int              `json:"strength"`
	SleepTurns    int              `json:"sleep_turns"`
	ActiveEffects []ActiveEffect   `json:"active_effects"`
	WeaponSlot    int              `json:"weapon_slot"`
	Pos           Point            `json:"pos"`
	Inventory     BackpackSnapshot `json:"inventory"`
}

type EnemySnapshot struct {
	Type             string `json:"type"`
	HP               int    `json:"hp"`
	Strength         int    `json:"strength"`
	Dexterity        int    `json:"dexterity"`
	Hostility        int    `json:"hostility"`
	PosX             int    `json:"pos_x"`
	PosY             int    `json:"pos_y"`
	Visibility       int    `json:"visibility"`
	InvisibleTimer   int    `json:"invisible_timer"`
	CurrentDirX      int    `json:"current_dir_x"`
	CurrentDirY      int    `json:"current_dir_y"`
	TeleportCooldown int    `json:"teleport_cooldown"`
	FirstHitMissed   bool   `json:"first_hit_missed"`
	RestFlag         bool   `json:"rest_flag"`
	MimicFlag        bool   `json:"mimic_flag"`
	MimicItemName    string `json:"mimic_item_name"`
	InCombatFlag     bool   `json:"in_combat_flag"`
	MoveCount        int    `json:"move_count"`
}

type CellSnapshot struct {
	Kind       string         `json:"kind"`
	X          int            `json:"x"`
	Y          int            `json:"y"`
	RoomID     int            `json:"room_id,omitempty"`
	IsVertical bool           `json:"is_vertical,omitempty"`
	IsOpen     bool           `json:"is_open,omitempty"`
	Item       *ItemSnapshot  `json:"item,omitempty"`
	Enemy      *EnemySnapshot `json:"enemy,omitempty"`
	Underlay   *CellSnapshot  `json:"underlay,omitempty"`
}

type RoomSnapshot struct {
	ULCorner Point `json:"ul_corner"`
	Width    int   `json:"width"`
	Height   int   `json:"height"`
	NDoor    Point `json:"n_door"`
	WDoor    Point `json:"w_door"`
	SDoor    Point `json:"s_door"`
	EDoor    Point `json:"e_door"`
	RoomID   int   `json:"room_id"`
}

type CorridorSnapshot struct {
	Connections map[int][]int   `json:"connections"`
	Turns       map[int][]Point `json:"turns"`
}

type LevelSnapshot struct {
	StartRoomI int              `json:"start_room_i"`
	ChuteRoomI int              `json:"chute_room_i"`
	StartPos   Point            `json:"start_pos"`
	ChutePos   Point            `json:"chute_pos"`
	Layout     [9]RoomSnapshot  `json:"layout"`
	Corridors  CorridorSnapshot `json:"corridors"`
}

type GameSessionSnapshot struct {
	Seed1 uint64            `json:"seed_1"`
	Seed2 uint64            `json:"seed_2"`
	Level [21]LevelSnapshot `json:"level"`
}

type GameSnapshot struct {
	Width    int                   `json:"width"`
	Height   int                   `json:"height"`
	Level    int                   `json:"level"`
	Stats    Statistics            `json:"stats"`
	Player   CharacterSnapshot     `json:"player"`
	Grid     [80][24]*CellSnapshot `json:"grid"`
	Explored [80][24]bool          `json:"explored"`
	Visible  [80][24]bool          `json:"visible"`
	Dungeon  GameSessionSnapshot   `json:"dungeon"`
}

func Snapshot(g *Game) GameSnapshot {
	var snap GameSnapshot
	snap.Width = g.Width
	snap.Height = g.Height
	snap.Level = g.Level
	snap.Stats = g.Stats
	snap.Explored = g.Explored
	snap.Visible = g.Visible
	snap.Player = characterToSnapshot(g.Player)
	snap.Dungeon = sessionToSnapshot(g.dungeon)

	for x := 0; x < 80; x++ {
		for y := 0; y < 24; y++ {
			if g.Grid[x][y] != nil {
				snap.Grid[x][y] = entityToCellSnapshot(g.Grid[x][y], g.Player.GetX(), g.Player.GetY())
			}
		}
	}
	return snap
}

func NewGameFromSnapshot(snap GameSnapshot) *Game {
	g := &Game{
		Width:  snap.Width,
		Height: snap.Height,
		Level:  snap.Level,
	}
	g.Explored = snap.Explored
	g.Visible = snap.Visible
	g.Stats = snap.Stats
	g.dungeon = snapshotToSession(snap.Dungeon)

	g.Player = characterFromSnapshot(snap.Player, g)

	for x := 0; x < 80; x++ {
		for y := 0; y < 24; y++ {
			cell := snap.Grid[x][y]
			if cell == nil {
				continue
			}
			ent := cellSnapshotToEntity(cell, g)
			if ent == nil {
				continue
			}
			g.Grid[x][y] = ent
			if enemy, ok := ent.(*Enemy); ok {
				g.Enemies = append(g.Enemies, enemy)
			}
		}
	}
	return g
}

func entityToCellSnapshot(e Entity, playerX, playerY int) *CellSnapshot {
	if e == nil {
		return nil
	}
	switch v := e.(type) {
	case *Character:
		return &CellSnapshot{
			Kind:     "player",
			X:        v.GetX(),
			Y:        v.GetY(),
			Underlay: entityToCellSnapshot(v.GetUnderlay(), playerX, playerY),
		}
	case *Enemy:
		return &CellSnapshot{
			Kind:     "enemy",
			X:        v.GetX(),
			Y:        v.GetY(),
			Enemy:    enemyToSnapshot(v),
			Underlay: entityToCellSnapshot(v.GetUnderlay(), playerX, playerY),
		}
	case *Wall:
		return &CellSnapshot{Kind: "wall", X: v.GetX(), Y: v.GetY(), IsVertical: v.isVertical}
	case *Door:
		return &CellSnapshot{Kind: "door", X: v.GetX(), Y: v.GetY(), IsOpen: v.isOpen}
	case *Floor:
		return &CellSnapshot{Kind: "floor", X: v.GetX(), Y: v.GetY(), RoomID: v.RoomID}
	case *CorridorTile:
		return &CellSnapshot{Kind: "corridor", X: v.GetX(), Y: v.GetY()}
	case *TrapChute:
		return &CellSnapshot{Kind: "trap_chute", X: v.GetX(), Y: v.GetY()}
	case *Item:
		return &CellSnapshot{
			Kind:     "item",
			X:        v.GetX(),
			Y:        v.GetY(),
			Item:     itemToSnapshot(v),
			Underlay: entityToCellSnapshot(v.GetUnderlay(), playerX, playerY),
		}
	default:
		return nil
	}
}

func cellSnapshotToEntity(s *CellSnapshot, g *Game) Entity {
	if s == nil {
		return nil
	}
	switch s.Kind {
	case "player":
		g.Player.SetX(s.X)
		g.Player.SetY(s.Y)
		g.Player.SetUnderlay(cellSnapshotToEntity(s.Underlay, g))
		return &g.Player
	case "enemy":
		enemy := enemyFromSnapshot(s.Enemy)
		enemy.posX = s.X
		enemy.posY = s.Y
		enemy.StandingOn = cellSnapshotToEntity(s.Underlay, g)
		return enemy
	case "wall":
		return &Wall{posX: s.X, posY: s.Y, isVertical: s.IsVertical}
	case "door":
		return &Door{posX: s.X, posY: s.Y, isOpen: s.IsOpen}
	case "floor":
		return &Floor{posX: s.X, posY: s.Y, RoomID: s.RoomID}
	case "corridor":
		return &CorridorTile{posX: s.X, posY: s.Y}
	case "trap_chute":
		return &TrapChute{posX: s.X, posY: s.Y}
	case "item":
		item := itemFromSnapshot(s.Item)
		item.posX = s.X
		item.posY = s.Y
		item.standingOn = cellSnapshotToEntity(s.Underlay, g)
		return item
	default:
		return nil
	}
}

func itemToSnapshot(i *Item) *ItemSnapshot {
	if i == nil {
		return nil
	}
	return &ItemSnapshot{
		Type:      i.Type,
		Subtype:   i.Subtype,
		Health:    i.Health,
		MaxHealth: i.MaxHealth,
		Dexterity: i.Dexterity,
		Strength:  i.Strength,
		Value:     i.Value,
	}
}

func itemFromSnapshot(i *ItemSnapshot) *Item {
	if i == nil {
		return nil
	}
	return &Item{
		Type:      i.Type,
		Subtype:   i.Subtype,
		Health:    i.Health,
		MaxHealth: i.MaxHealth,
		Dexterity: i.Dexterity,
		Strength:  i.Strength,
		Value:     i.Value,
	}
}

func enemyToSnapshot(e *Enemy) *EnemySnapshot {
	if e == nil {
		return nil
	}
	return &EnemySnapshot{
		Type:             e.Type,
		HP:               e.HP,
		Strength:         e.Strength,
		Dexterity:        e.Dexterity,
		Hostility:        e.Hostility,
		PosX:             e.posX,
		PosY:             e.posY,
		Visibility:       e.Visibility,
		InvisibleTimer:   e.InvisibleTimer,
		CurrentDirX:      e.CurrentDirX,
		CurrentDirY:      e.CurrentDirY,
		TeleportCooldown: e.TeleportCooldown,
		FirstHitMissed:   e.FirstHitMissed,
		RestFlag:         e.RestFlag,
		MimicFlag:        e.MimicFlag,
		MimicItemName:    e.MimicItemName,
		InCombatFlag:     e.InCombatFlag,
		MoveCount:        e.moveCount,
	}
}

func enemyFromSnapshot(e *EnemySnapshot) *Enemy {
	if e == nil {
		return nil
	}
	return &Enemy{
		Type:             e.Type,
		HP:               e.HP,
		Strength:         e.Strength,
		Dexterity:        e.Dexterity,
		Hostility:        e.Hostility,
		posX:             e.PosX,
		posY:             e.PosY,
		Visibility:       e.Visibility,
		InvisibleTimer:   e.InvisibleTimer,
		CurrentDirX:      e.CurrentDirX,
		CurrentDirY:      e.CurrentDirY,
		TeleportCooldown: e.TeleportCooldown,
		FirstHitMissed:   e.FirstHitMissed,
		RestFlag:         e.RestFlag,
		MimicFlag:        e.MimicFlag,
		MimicItemName:    e.MimicItemName,
		InCombatFlag:     e.InCombatFlag,
		moveCount:        e.MoveCount,
	}
}

func backpackToSnapshot(b Backpack) BackpackSnapshot {
	var out BackpackSnapshot
	out.Gold = b.Gold
	for i := 0; i < 10; i++ {
		out.Weapons[i] = itemToSnapshot(b.Weapons[i])
		out.Food[i] = itemToSnapshot(b.Food[i])
		out.Elixirs[i] = itemToSnapshot(b.Elixirs[i])
		out.Scrolls[i] = itemToSnapshot(b.Scrolls[i])
	}
	return out
}

func backpackFromSnapshot(b BackpackSnapshot) Backpack {
	var out Backpack
	out.Gold = b.Gold
	for i := 0; i < 10; i++ {
		out.Weapons[i] = itemFromSnapshot(b.Weapons[i])
		out.Food[i] = itemFromSnapshot(b.Food[i])
		out.Elixirs[i] = itemFromSnapshot(b.Elixirs[i])
		out.Scrolls[i] = itemFromSnapshot(b.Scrolls[i])
	}
	return out
}

func characterToSnapshot(c Character) CharacterSnapshot {
	return CharacterSnapshot{
		MaxHP:         c.MaxHp,
		HP:            c.HP,
		Dex:           c.Dex,
		Strength:      c.Strength,
		SleepTurns:    c.SleepTurns,
		ActiveEffects: c.ActiveEffects,
		WeaponSlot:    c.WeaponSlot,
		Pos:           c.Pos,
		Inventory:     backpackToSnapshot(c.Inventory),
	}
}

func characterFromSnapshot(c CharacterSnapshot, g *Game) Character {
	return Character{
		MaxHp:         c.MaxHP,
		HP:            c.HP,
		Dex:           c.Dex,
		Strength:      c.Strength,
		SleepTurns:    c.SleepTurns,
		ActiveEffects: c.ActiveEffects,
		WeaponSlot:    c.WeaponSlot,
		Pos:           c.Pos,
		game:          g,
		Inventory:     backpackFromSnapshot(c.Inventory),
	}
}

func sessionToSnapshot(s GameSession) GameSessionSnapshot {
	var out GameSessionSnapshot
	out.Seed1 = s.seed1
	out.Seed2 = s.seed2
	for i := 0; i < 21; i++ {
		out.Level[i] = levelToSnapshot(s.level[i])
	}
	return out
}

func snapshotToSession(s GameSessionSnapshot) GameSession {
	var out GameSession
	out.seed1 = s.Seed1
	out.seed2 = s.Seed2
	out.rng = rand.New(rand.NewPCG(out.seed1, out.seed2))
	for i := 0; i < 21; i++ {
		out.level[i] = levelFromSnapshot(s.Level[i])
	}
	return out
}

func levelToSnapshot(l Level) LevelSnapshot {
	var out LevelSnapshot
	out.StartRoomI = l.startRoomi
	out.ChuteRoomI = l.chuteRoomi
	out.StartPos = l.startPos
	out.ChutePos = l.chutePos
	for i := 0; i < 9; i++ {
		out.Layout[i] = roomToSnapshot(l.Layout[i])
	}
	out.Corridors = CorridorSnapshot{
		Connections: l.corridors.connections,
		Turns:       l.corridors.turns,
	}
	return out
}

func levelFromSnapshot(l LevelSnapshot) Level {
	var out Level
	out.startRoomi = l.StartRoomI
	out.chuteRoomi = l.ChuteRoomI
	out.startPos = l.StartPos
	out.chutePos = l.ChutePos
	for i := 0; i < 9; i++ {
		out.Layout[i] = roomFromSnapshot(l.Layout[i])
	}
	out.corridors = Corridor{
		connections: l.Corridors.Connections,
		turns:       l.Corridors.Turns,
	}
	return out
}

func roomToSnapshot(r Room) RoomSnapshot {
	return RoomSnapshot{
		ULCorner: r.ULCorner,
		Width:    r.width,
		Height:   r.height,
		NDoor:    r.nDoor,
		WDoor:    r.wDoor,
		SDoor:    r.sDoor,
		EDoor:    r.eDoor,
		RoomID:   r.roomID,
	}
}

func roomFromSnapshot(r RoomSnapshot) Room {
	return Room{
		ULCorner: r.ULCorner,
		width:    r.Width,
		height:   r.Height,
		nDoor:    r.NDoor,
		wDoor:    r.WDoor,
		sDoor:    r.SDoor,
		eDoor:    r.EDoor,
		roomID:   r.RoomID,
	}
}
