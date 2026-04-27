package presentation

import (
	"Rogue/domain"
	"fmt"

	"github.com/gdamore/tcell/v2"
)

// ─── styles ───────────────────────────────────────────────────────────────────

var (
	styleBorder   = tcell.StyleDefault.Foreground(tcell.ColorYellow)
	styleTitle    = tcell.StyleDefault.Foreground(tcell.ColorWhite).Bold(true)
	styleItem     = tcell.StyleDefault.Foreground(tcell.ColorWhite)
	styleEmpty    = tcell.StyleDefault.Foreground(tcell.ColorGray)
	styleHint     = tcell.StyleDefault.Foreground(tcell.ColorTeal)
	styleEquipped = tcell.StyleDefault.Foreground(tcell.ColorGreen).Bold(true)
)

// ─── drawing helpers ──────────────────────────────────────────────────────────

func drawStr(s tcell.Screen, x, y int, style tcell.Style, text string) {
	for i, ch := range text {
		s.SetContent(x+i, y, ch, nil, style)
	}
}

func drawBox(s tcell.Screen, x, y, w, h int, style tcell.Style) {
	for i := 1; i < w-1; i++ {
		s.SetContent(x+i, y, tcell.RuneHLine, nil, style)
		s.SetContent(x+i, y+h-1, tcell.RuneHLine, nil, style)
	}
	for i := 1; i < h-1; i++ {
		s.SetContent(x, y+i, tcell.RuneVLine, nil, style)
		s.SetContent(x+w-1, y+i, tcell.RuneVLine, nil, style)
	}
	s.SetContent(x, y, tcell.RuneULCorner, nil, style)
	s.SetContent(x+w-1, y, tcell.RuneURCorner, nil, style)
	s.SetContent(x, y+h-1, tcell.RuneLLCorner, nil, style)
	s.SetContent(x+w-1, y+h-1, tcell.RuneLRCorner, nil, style)
}

func clearRegion(s tcell.Screen, x, y, w, h int) {
	bg := tcell.StyleDefault.Background(tcell.ColorBlack)
	for row := y; row < y+h; row++ {
		for col := x; col < x+w; col++ {
			s.SetContent(col, row, ' ', nil, bg)
		}
	}
}

func drawHDivider(s tcell.Screen, x, y, w int, style tcell.Style) {
	s.SetContent(x, y, tcell.RuneLTee, nil, style)
	for i := 1; i < w-1; i++ {
		s.SetContent(x+i, y, tcell.RuneHLine, nil, style)
	}
	s.SetContent(x+w-1, y, tcell.RuneRTee, nil, style)
}

// ─── item description ─────────────────────────────────────────────────────────

func itemDescription(item *domain.Item) string {
	if item == nil {
		return "-"
	}
	switch item.Type {
	case "weapon":
		return fmt.Sprintf("%-18s +%d STR", item.Subtype, item.Strength)
	case "food":
		return fmt.Sprintf("%-18s +%d HP", item.Subtype, item.Health)
	case "elixir":
		desc := fmt.Sprintf("%-18s", item.Subtype)
		if item.Strength > 0 {
			desc += fmt.Sprintf(" STR+%d", item.Strength)
		}
		if item.Dexterity > 0 {
			desc += fmt.Sprintf(" DEX+%d", item.Dexterity)
		}
		if item.MaxHealth > 0 {
			desc += fmt.Sprintf(" HP+%d", item.MaxHealth)
		}
		return desc
	case "scroll":
		desc := fmt.Sprintf("%-18s", item.Subtype)
		if item.Strength > 0 {
			desc += fmt.Sprintf(" STR+%d", item.Strength)
		}
		if item.Dexterity > 0 {
			desc += fmt.Sprintf(" DEX+%d", item.Dexterity)
		}
		if item.MaxHealth > 0 {
			desc += fmt.Sprintf(" HP+%d", item.MaxHealth)
		}
		return desc
	}
	return item.Subtype
}

// ─── inventory panel ──────────────────────────────────────────────────────────

func ShowInventoryPanel(g *domain.Game, s tcell.Screen, title string, slots [10]*domain.Item, canUnequip bool) int {
	const panelW = 42

	extraRow := 0
	if canUnequip {
		extraRow = 1
	}
	panelH := 1 + 1 + extraRow + 9 + 1 + 1 + 1

	sw, sh := s.Size()
	px := (sw - panelW) / 2
	py := (sh - panelH) / 2

	for {
		clearRegion(s, px, py, panelW, panelH)
		drawBox(s, px, py, panelW, panelH, styleBorder)

		titleX := px + (panelW-len(title))/2
		drawStr(s, titleX, py, styleTitle, title)

		drawHDivider(s, px, py+1, panelW, styleBorder)

		row := py + 2

		if canUnequip {
			var line string
			if g.Player.WeaponSlot != 0 {
				equippedItem := g.Player.Inventory.Weapons[g.Player.WeaponSlot]
				if equippedItem != nil {
					line = fmt.Sprintf("  0) unequip: %s", equippedItem.Subtype)
				} else {
					line = "  0) unequip"
				}
			} else {
				line = "  0) [no weapon equipped]"
			}
			drawStr(s, px+1, row, styleEquipped, line)
			row++
		}

		for i := 1; i <= 9; i++ {
			item := slots[i]
			var line string
			var st tcell.Style
			if item != nil {
				desc := itemDescription(item)
				if item.Type == "weapon" && i == g.Player.WeaponSlot {
					line = fmt.Sprintf("  %d) %s [E]", i, desc)
					st = styleEquipped
				} else {
					line = fmt.Sprintf("  %d) %s", i, desc)
					st = styleItem
				}
			} else {
				line = fmt.Sprintf("  %d) -", i)
				st = styleEmpty
			}
			if len(line) > panelW-2 {
				line = line[:panelW-2]
			}
			drawStr(s, px+1, row, st, line)
			row++
		}

		drawHDivider(s, px, row, panelW, styleBorder)
		row++

		hint := "1-9 or ESC"
		if canUnequip {
			hint = "0-9 or ESC"
		}
		hintX := px + (panelW-len(hint))/2
		drawStr(s, hintX, row, styleHint, hint)

		s.Show()

		ev := s.PollEvent()
		switch ev := ev.(type) {
		case *tcell.EventKey:
			switch ev.Key() {
			case tcell.KeyEscape:
				return -1
			case tcell.KeyRune:
				ch := ev.Rune()
				if ch >= '1' && ch <= '9' {
					idx := int(ch - '0')
					if slots[idx] != nil {
						return idx
					}
				}
				if canUnequip && ch == '0' {
					return 0
				}
			}
		}
	}
}

// ─── per-type wrappers ────────────────────────────────────────────────────────

func dropEquippedWeapon(g *domain.Game) {
	if g.Player.WeaponSlot == 0 {
		return
	}
	weaponSlot := g.Player.WeaponSlot
	weaponItem := g.Player.Inventory.Weapons[weaponSlot]
	if weaponItem == nil {
		return
	}
	px, py := g.Player.Pos.X, g.Player.Pos.Y
	dirs := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	for _, d := range dirs {
		nx, ny := px+d[0], py+d[1]
		if nx < 0 || nx >= g.Width || ny < 0 || ny >= g.Height {
			continue
		}
		existing := g.Grid[nx][ny]
		if existing != nil && !existing.IsBlocking() {
			weaponItem.SetX(nx)
			weaponItem.SetY(ny)
			g.AddEntity(weaponItem)
			g.Player.Inventory.Weapons[weaponSlot] = nil
			return
		}
	}
}

func OpenWeaponMenu(g *domain.Game, s tcell.Screen) {
	idx := ShowInventoryPanel(g, s, " WEAPONS ", g.Player.Inventory.Weapons, true)
	if idx == -1 {
		return
	}
	if idx == 0 {
		if g.Player.WeaponSlot != 0 {
			oldWeapon := g.Player.Inventory.Weapons[g.Player.WeaponSlot]
			if oldWeapon != nil {
				g.Player.Strength -= domain.WeaponItems[oldWeapon.Subtype].Strength
			}
		}
		g.Player.WeaponSlot = 0
		return
	}
	if w := g.Player.Inventory.Weapons[idx]; w != nil {
		if g.Player.WeaponSlot == idx {
			oldWeapon := g.Player.Inventory.Weapons[g.Player.WeaponSlot]
			if oldWeapon != nil {
				g.Player.Strength -= domain.WeaponItems[oldWeapon.Subtype].Strength
			}
			dropEquippedWeapon(g)
			g.Player.WeaponSlot = 0
		} else if g.Player.WeaponSlot != 0 {
			oldWeapon := g.Player.Inventory.Weapons[g.Player.WeaponSlot]
			if oldWeapon != nil {
				g.Player.Strength -= domain.WeaponItems[oldWeapon.Subtype].Strength
			}
			dropEquippedWeapon(g)
			g.Player.WeaponSlot = idx
			g.Player.Strength += domain.WeaponItems[w.Subtype].Strength
		} else {
			g.Player.WeaponSlot = idx
			g.Player.Strength += domain.WeaponItems[w.Subtype].Strength
		}
	}
}

func OpenFoodMenu(g *domain.Game, s tcell.Screen) {
	idx := ShowInventoryPanel(g, s, " FOOD ", g.Player.Inventory.Food, false)
	if idx == -1 {
		return
	}
	food := g.Player.Inventory.Food[idx]
	if food == nil {
		return
	}
	g.Player.HP += food.Health
	if g.Player.HP > g.Player.MaxHp {
		g.Player.HP = g.Player.MaxHp
	}
	g.Player.Inventory.Food[idx] = nil
	g.Stats.ConsumedFood++
}

func OpenElixirMenu(g *domain.Game, s tcell.Screen) {
	idx := ShowInventoryPanel(g, s, " ELIXIRS ", g.Player.Inventory.Elixirs, false)
	if idx == -1 {
		return
	}
	elixir := g.Player.Inventory.Elixirs[idx]
	if elixir == nil {
		return
	}
	effect := domain.ActiveEffect{
		Strength:  elixir.Strength,
		Dexterity: elixir.Dexterity,
		MaxHp:     elixir.MaxHealth,
		TurnsLeft: 20,
	}
	g.Player.Strength += effect.Strength
	g.Player.Dex += effect.Dexterity
	g.Player.MaxHp += effect.MaxHp
	g.Player.HP += effect.MaxHp
	if g.Player.HP > g.Player.MaxHp {
		g.Player.HP = g.Player.MaxHp
	}
	g.Player.ActiveEffects = append(g.Player.ActiveEffects, effect)
	g.Player.Inventory.Elixirs[idx] = nil
	g.Stats.ConsumedElixirs++
}

func OpenScrollMenu(g *domain.Game, s tcell.Screen) {
	idx := ShowInventoryPanel(g, s, " SCROLLS ", g.Player.Inventory.Scrolls, false)
	if idx == -1 {
		return
	}
	scroll := g.Player.Inventory.Scrolls[idx]
	if scroll == nil {
		return
	}
	g.Player.Strength += scroll.Strength
	g.Player.Dex += scroll.Dexterity
	g.Player.MaxHp += scroll.MaxHealth
	g.Player.HP += scroll.MaxHealth
	if g.Player.HP > g.Player.MaxHp {
		g.Player.HP = g.Player.MaxHp
	}
	g.Player.Inventory.Scrolls[idx] = nil
	g.Stats.ConsumedScrolls++
}
