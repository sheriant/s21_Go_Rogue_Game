package domain

import "math/rand/v2"

type EntityWithStats interface {
	GetHP() int
	SetHP(int)
	GetStrength() int
	GetDex() int
}

func CalculateHitChance(attackerDex, defenderDex int) float64 {
	return float64(attackerDex) / float64(attackerDex+defenderDex)
}

func Attack(attacker, defender EntityWithStats, rng *rand.Rand) bool {
	if enemy, ok := attacker.(*Enemy); ok {
		if enemy.OnFirstHit() {
			return false
		}
	}

	if CalculateHitChance(attacker.GetDex(), defender.GetDex()) < rng.Float64() {
		return false
	}
	damage := attacker.GetStrength()
	defenderHP := defender.GetHP() - damage
	if defenderHP < 0 {
		defenderHP = 0
	}
	defender.SetHP(defenderHP)
	return true
}
