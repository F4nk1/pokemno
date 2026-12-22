package battle

import (
	"fmt"
	"math/rand"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

// ChooseAIMove selects a tactical move for wild/trainer opponents instead of pure random choice.
func ChooseAIMove(cat *gamedata.Catalog, ai, target *Combatant, isTrainer bool, rng *rand.Rand) int {
	if len(ai.Moves) == 0 {
		return -1
	}
	usable := make([]int, 0, len(ai.Moves))
	if ai.HasChoiceItem(cat) && ai.LockedMoveID != "" {
		for i, ms := range ai.Moves {
			if ms.MoveID == ai.LockedMoveID && ms.PP > 0 {
				return i
			}
		}
		return -1
	}
	for i, ms := range ai.Moves {
		if ms.PP > 0 {
			usable = append(usable, i)
		}
	}
	if len(usable) == 0 {
		return -1
	}
	if !isTrainer || len(usable) == 1 {
		return usable[rng.Intn(len(usable))]
	}
	bestIdx := usable[0]
	bestScore := -1.0
	for _, idx := range usable {
		mv := cat.Moves[ai.Moves[idx].MoveID]
		score := 15.0 + float64(rng.Intn(15))
		if mv.Power > 0 {
			eff := cat.TypeEffectiveness(mv.Type, target.EffectiveTypes())
			if eff == 0 || isAbilityImmune(target, mv.Type) {
				score = 0.0
			} else {
				stab := 1.0
				if hasType(ai, mv.Type) {
					stab = 1.5
				}
				score = float64(mv.Power)*eff*stab + float64(rng.Intn(18))
				if mv.Priority > 0 && target.HP <= target.MaxHP/3 {
					score += 45.0
				}
			}
		} else if mv.Effect == "EFFECT_RESTORE_HP" || mv.Effect == "EFFECT_SOFTBOILED" {
			if ai.HP < ai.MaxHP/2 {
				score = 95.0
			} else {
				score = 2.0
			}
		} else if mv.StatusEffect != "" && target.Status == "none" {
			score = 60.0 + float64(rng.Intn(20))
		}
		if score > bestScore {
			bestScore = score
			bestIdx = idx
		}
	}
	return bestIdx
}

// TryTrainerHealItem checks whether a trainer AI should spend its next healing item this turn.
func TryTrainerHealItem(cat *gamedata.Catalog, trainerName string, items []string, itemsUsed int, active *Combatant) (Event, bool) {
	if itemsUsed >= len(items) || active == nil || active.HP <= 0 || active.HP*4 > active.MaxHP {
		return Event{}, false
	}
	itemID := items[itemsUsed]
	it, ok := cat.Items[itemID]
	if !ok || !it.UsableInBattle || it.IsBall {
		return Event{}, false
	}
	newHP, newSt, verb, can := ApplyMedicineEffect(it, active.HP, active.MaxHP, active.Status)
	if !can {
		return Event{}, false
	}
	active.HP = newHP
	active.Status = newSt
	return Event{
		Kind:    "heal",
		Side:    "opponent",
		HPAfter: active.HP,
		Text:    fmt.Sprintf("¡%s usó %s! %s %s.", trainerName, it.Name, active.EffectiveName(), verb),
	}, true
}
