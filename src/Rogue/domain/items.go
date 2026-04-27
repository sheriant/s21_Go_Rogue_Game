package domain

import "math/rand/v2"

var FoodItems = map[string]*Item{
	"bread": {
		Type:    "food",
		Subtype: "bread",
		Health:  5,
	},
	"apple": {
		Type:    "food",
		Subtype: "apple",
		Health:  10,
	},
	"jerky": {
		Type:    "food",
		Subtype: "jerky",
		Health:  20,
	},
	"drumstick": {
		Type:    "food",
		Subtype: "drumstick",
		Health:  40,
	},
	"whole_chicken": {
		Type:    "food",
		Subtype: "whole_chicken",
		Health:  100,
	},
}

var WeaponItems = map[string]*Item{
	"knife": {
		Type:     "weapon",
		Subtype:  "knife",
		Strength: 2,
	},
	"short_sword": {
		Type:     "weapon",
		Subtype:  "short_sword",
		Strength: 4,
	},
	"sword": {
		Type:     "weapon",
		Subtype:  "sword",
		Strength: 7,
	},
	"claymore": {
		Type:     "weapon",
		Subtype:  "claymore",
		Strength: 12,
	},
	"warhammer": {
		Type:     "weapon",
		Subtype:  "warhammer",
		Strength: 20,
	},
}

var ScrollItems = map[string]*Item{
	"strength_scroll": {
		Type:     "scroll",
		Subtype:  "strength_scroll",
		Strength: 2,
	},
	"dexterity_scroll": {
		Type:      "scroll",
		Subtype:   "dexterity_scroll",
		Dexterity: 2,
	},
	"health_scroll": {
		Type:      "scroll",
		Subtype:   "health_scroll",
		MaxHealth: 10,
	},
	"god_scroll": {
		Type:      "scroll",
		Subtype:   "god_scroll",
		Strength:  3,
		Dexterity: 3,
		MaxHealth: 20,
	},
}

var PotionItems = map[string]*Item{
	"weak_strength_potion": {
		Type:     "elixir",
		Subtype:  "weak_strength_potion",
		Strength: 5,
	},
	"weak_dexterity_potion": {
		Type:      "elixir",
		Subtype:   "weak_dexterity_potion",
		Dexterity: 5,
	},
	"weak_health_potion": {
		Type:      "elixir",
		Subtype:   "weak_health_potion",
		MaxHealth: 15,
	},
	"strong_strength_potion": {
		Type:     "elixir",
		Subtype:  "strong_strength_potion",
		Strength: 10,
	},
	"strong_dexterity_potion": {
		Type:      "elixir",
		Subtype:   "strong_dexterity_potion",
		Dexterity: 10,
	},
	"strong_health_potion": {
		Type:      "elixir",
		Subtype:   "strong_health_potion",
		MaxHealth: 30,
	},
	"god_potion": {
		Type:      "elixir",
		Subtype:   "god_potion",
		Strength:  15,
		Dexterity: 15,
		MaxHealth: 45,
	},
}

func GetRandomFoodByRarity(rng *rand.Rand) *Item {
	roll := rng.IntN(100)
	var food *Item
	switch {
	case roll < 40:
		food = FoodItems["bread"]
	case roll < 60:
		food = FoodItems["apple"]
	case roll < 75:
		food = FoodItems["jerky"]
	case roll < 90:
		food = FoodItems["drumstick"]
	default:
		food = FoodItems["whole_chicken"]
	}
	copy := *food
	return &copy
}
func GetRandomWeaponByRarity(rng *rand.Rand) *Item {
	roll := rng.IntN(100)
	var weapon *Item
	switch {
	case roll < 40:
		weapon = WeaponItems["knife"]

	case roll < 70:
		weapon = WeaponItems["short_sword"]
	case roll < 85:
		weapon = WeaponItems["sword"]
	case roll < 95:
		weapon = WeaponItems["claymore"]
	default:
		weapon = WeaponItems["warhammer"]
	}
	copy := *weapon
	return &copy
}

func GetRandomScrollByRarity(rng *rand.Rand) *Item {
	roll := rng.IntN(100)

	if roll < 95 {
		scrolls := []string{"strength_scroll", "dexterity_scroll", "health_scroll"}
		subtype := scrolls[rng.IntN(len(scrolls))]
		original := ScrollItems[subtype]
		copy := *original
		return &copy
	} else {
		original := ScrollItems["god_scroll"]
		copy := *original
		return &copy
	}
}

func GetRandomPotionByRarity(rng *rand.Rand) *Item {
	roll := rng.IntN(100)

	if roll < 70 {
		weakPotions := []string{
			"weak_strength_potion", "weak_dexterity_potion", "weak_health_potion",
		}
		subtype := weakPotions[rng.IntN(len(weakPotions))]
		original := PotionItems[subtype]
		copy := *original
		return &copy
	} else if roll < 95 {
		strongPotions := []string{
			"strong_strength_potion", "strong_dexterity_potion", "strong_health_potion",
		}
		subtype := strongPotions[rng.IntN(len(strongPotions))]
		original := PotionItems[subtype]
		copy := *original
		return &copy
	} else {
		original := PotionItems["god_potion"]
		copy := *original
		return &copy
	}
}

func GetRandomTreasureByValue(rng *rand.Rand, monsterType string) Item {
	var minGold, maxGold int

	switch monsterType {
	case "zombie", "ghost":
		minGold, maxGold = 10, 25
	case "mimic":
		minGold, maxGold = 50, 130
	case "snakemage":
		minGold, maxGold = 20, 50
	case "vampire", "ogre":
		minGold, maxGold = 40, 100
	}

	value := minGold + rng.IntN(maxGold-minGold+1)

	return Item{
		Type:  "treasure",
		Value: value,
	}
}
