package domain

func AddToInventory(b *Backpack, i *Item, g *Game) bool {
	switch i.Type {
	case "weapon":
		for j := 1; j < 10; j++ {
			if b.Weapons[j] == nil {
				b.Weapons[j] = i
				return true
			}
		}
	case "food":
		for j := 1; j < 10; j++ {
			if b.Food[j] == nil {
				b.Food[j] = i
				return true
			}
		}
	case "elixir":
		for j := 1; j < 10; j++ {
			if b.Elixirs[j] == nil {
				b.Elixirs[j] = i
				return true
			}
		}
	case "scroll":
		for j := 1; j < 10; j++ {
			if b.Scrolls[j] == nil {
				b.Scrolls[j] = i
				return true
			}
		}
	case "treasure":
		b.Gold += i.Value
		g.Stats.Treasure = b.Gold
		return true
	}
	return false
}
