// PBH Ref: src/fishing.c, include/fishing.h
package encounter

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
)

const (
	fishingProximityBoost   uint32 = 20
	fishingTimeOfDayBoost   uint32 = 20
	fishingGen3StickyChance uint32 = 85
	fishingChainShinyMax    uint8  = 20
)

type friendshipHookBoost struct {
	threshold uint8
	bonus     uint32
}

var friendshipHookChanceBoosts = [...]friendshipHookBoost{
	{threshold: 250, bonus: 50},
	{threshold: 200, bonus: 40},
	{threshold: 150, bonus: 30},
	{threshold: 100, bonus: 20},
	{threshold: 0, bonus: 0},
}

// FishingStep enumera las fases protocolarias del minijuego de pesca (PBH: enum FISHING_*).
type FishingStep uint8

const (
	FishingStepIdle FishingStep = iota
	FishingStepInit
	FishingStepGetRodOut
	FishingStepWaitBeforeDots
	FishingStepInitDots
	FishingStepShowDots
	FishingStepCheckForBite
	FishingStepGotBite
	FishingStepChangeMinigame
	FishingStepWaitForA
	FishingStepAPressNoMinigame
	FishingStepCheckMoreDots
	FishingStepMonOnHook
	FishingStepStartEncounter
	FishingStepNotEvenNibble
	FishingStepGotAway
	FishingStepEnded
)

// FishingTickResult informa al servidor del evento resultante de avanzar un tick de pesca.
type FishingTickResult struct {
	Completed   bool
	BiteMessage bool
	NotEvenBite bool
	GotAway     bool
	Encounter   WildEncounterResult
}

// FishingSession almacena el estado de una sesión de pesca activa sin globales (PBH: Task_Fishing).
type FishingSession struct {
	Active            bool
	Step              FishingStep
	Rod               constants.RodType
	FrameCounter      int16
	NumDots           int16
	DotsRequired      int16
	RoundsPlayed      int16
	MinRoundsRequired int16
	Cfg               config.FishingConfig
}

// NewFishingSession crea una sesión de pesca configurada con cfg.
func NewFishingSession(cfg config.FishingConfig) *FishingSession {
	return &FishingSession{Cfg: cfg}
}

func baseBiteOdds(rod constants.RodType, gen constants.Gen) uint32 {
	switch {
	case gen >= constants.Gen4:
		switch rod {
		case constants.OldRod:
			return 25
		case constants.GoodRod:
			return 50
		default:
			return 75
		}
	case gen >= constants.Gen3:
		return 50
	default:
		switch rod {
		case constants.OldRod:
			return 100
		case constants.GoodRod:
			return 33
		default:
			return 50
		}
	}
}

func firstMonHasSuctionCupsOrStickyHold(party []entity.Pokemon, snap *catalog.CatalogSnapshot) bool {
	if len(party) == 0 || party[0].Box.IsEgg || party[0].Box.Species == constants.SpeciesNone {
		return false
	}
	ab := entity.GetMonAbility(snap, &party[0])
	return ab == constants.AbilitySuctionCups || ab == constants.AbilityStickyHold
}

// CalculateFishingFollowerBoost calcula el bono por amistad del primer Pokémon vivo (PBH: CalculateFishingFollowerBoost).
func CalculateFishingFollowerBoost(cfg config.FishingConfig, party []entity.Pokemon) uint32 {
	if !cfg.FollowerBoost {
		return 0
	}
	for i := range party {
		if party[i].HP > 0 && !party[i].Box.IsEgg && party[i].Box.Species != constants.SpeciesNone {
			fr := party[i].Box.Friendship
			for _, b := range friendshipHookChanceBoosts {
				if fr >= b.threshold {
					return b.bonus
				}
			}
			return 0
		}
	}
	return 0
}

// CalculateFishingProximityBoost suma +20 por cada tile adyacente al sedal no navegable/impassable/borde
// (excluyendo la casilla del jugador) (PBH: CalculateFishingProximityBoost).
func CalculateFishingProximityBoost(cfg config.FishingConfig, wm *movement.WorldMovement) uint32 {
	if !cfg.Proximity || wm == nil || wm.MapView == nil {
		return 0
	}
	p := wm.PlayerObjectEvent()
	if p == nil {
		return 0
	}
	bx, by := p.CurrentCoords.X, p.CurrentCoords.Y
	movement.MoveCoords(wm.GetPlayerFacingDirection(), &bx, &by)

	var qualifying uint32
	for dir := constants.DirSouth; dir <= constants.DirEast; dir++ {
		tx, ty := bx, by
		movement.MoveCoords(dir, &tx, &ty)
		if tx == p.CurrentCoords.X && ty == p.CurrentCoords.Y {
			continue
		}
		mb := wm.MapView.GetMetatileBehaviorAt(int(tx), int(ty))
		if !mapgrid.MetatileBehaviorIsSurfableFishableWater(mb) ||
			wm.MapView.GetCollisionAt(int(tx), int(ty)) != 0 ||
			wm.MapView.GetMapBorderIDAt(int(tx), int(ty)) == constants.ConnectionInvalid {
			qualifying++
		}
	}
	return qualifying * fishingProximityBoost
}

// CalculateFishingTimeOfDayBoost suma +20 en mañana o atardecer si TimeOfDayBoost está activo
// (PBH: CalculateFishingTimeOfDayBoost).
func CalculateFishingTimeOfDayBoost(cfg config.FishingConfig, tod constants.TimeOfDay) uint32 {
	if !cfg.TimeOfDayBoost {
		return 0
	}
	if tod == constants.TimeMorning || tod == constants.TimeEvening {
		return fishingTimeOfDayBoost
	}
	return 0
}

// CalculateFishingBiteOdds calcula el porcentaje final [0..100] de picada (PBH: CalculateFishingBiteOdds).
func CalculateFishingBiteOdds(
	cfg config.FishingConfig,
	rod constants.RodType,
	party []entity.Pokemon,
	snap *catalog.CatalogSnapshot,
	wm *movement.WorldMovement,
	tod constants.TimeOfDay,
) uint32 {
	odds := baseBiteOdds(rod, cfg.BiteOdds)
	odds += CalculateFishingFollowerBoost(cfg, party)
	odds += CalculateFishingProximityBoost(cfg, wm)
	odds += CalculateFishingTimeOfDayBoost(cfg, tod)

	if firstMonHasSuctionCupsOrStickyHold(party, snap) && cfg.StickyBoost >= constants.Gen4 {
		odds *= 2
	}
	if odds > 100 {
		odds = 100
	}
	return odds
}

// RollForBite ejecuta la tirada completa de picada incluyendo la comprobación previa de 85% de Gen 3
// para Ventosas/Viscosidad (PBH: Fishing_CheckForBite + Fishing_RollForBite).
func RollForBite(
	cfg config.FishingConfig,
	rod constants.RodType,
	party []entity.Pokemon,
	snap *catalog.CatalogSnapshot,
	wm *movement.WorldMovement,
	tod constants.TimeOfDay,
	r *rng.RNG,
) bool {
	hasSticky := firstMonHasSuctionCupsOrStickyHold(party, snap)
	if hasSticky && cfg.StickyBoost < constants.Gen4 {
		if r == nil || uint32(r.Random()%100) < fishingGen3StickyChance {
			return true
		}
	}
	odds := CalculateFishingBiteOdds(cfg, rod, party, snap, wm, tod)
	if r == nil {
		return odds > 0
	}
	roll := uint32(r.Random()%100) + 1
	return roll <= odds
}

// Start inicia una secuencia de pesca con la caña rod (PBH: StartFishing).
func (fs *FishingSession) Start(rod constants.RodType, r *rng.RNG) {
	minRounds2 := [3]int16{1, 3, 6}
	idx := int(rod)
	if idx < 0 || idx > 2 {
		idx = 0
	}
	extra := int16(0)
	if r != nil && minRounds2[idx] > 1 {
		extra = int16(r.Random() % uint16(minRounds2[idx]))
	}
	fs.Active = true
	fs.Rod = rod
	fs.Step = FishingStepWaitBeforeDots
	fs.FrameCounter = 0
	fs.NumDots = 0
	fs.DotsRequired = 0
	fs.RoundsPlayed = 0
	fs.MinRoundsRequired = 1 + extra
}

// Tick avanza un frame la máquina de estado protocolaria de pesca (PBH: Task_Fishing).
func (fs *FishingSession) Tick(newKeys uint16, engine *WildEncounterEngine, ctx WildEncounterContext) FishingTickResult {
	var res FishingTickResult
	if !fs.Active {
		return res
	}
	allowCancel := fs.Cfg.Minigame >= constants.Gen3
	reelTimeouts := [3]int16{36, 33, 30}
	moreDotsChance := [3][2]int16{
		{0, 0},
		{40, 10},
		{70, 30},
	}

	for guard := 0; guard < 8 && fs.Active; guard++ {
		switch fs.Step {
		case FishingStepWaitBeforeDots:
			fs.FrameCounter++
			if fs.FrameCounter >= 60 {
				fs.Step = FishingStepInitDots
			}
			return res

		case FishingStepInitDots:
			fs.Step = FishingStepShowDots
			fs.FrameCounter = 0
			fs.NumDots = 0
			var rv int16
			if ctx.RNG != nil {
				rv = int16(ctx.RNG.Random() % 10)
			}
			fs.DotsRequired = rv + 1
			if fs.RoundsPlayed == 0 {
				fs.DotsRequired = rv + 4
			}
			if fs.DotsRequired >= 10 {
				fs.DotsRequired = 10
			}

		case FishingStepShowDots:
			fs.FrameCounter++
			if (newKeys & movement.KeyA) != 0 {
				if !allowCancel {
					return res
				}
				if fs.RoundsPlayed != 0 {
					fs.Step = FishingStepGotAway
				} else {
					fs.Step = FishingStepNotEvenNibble
				}
				continue
			}
			if fs.FrameCounter >= 20 {
				fs.FrameCounter = 0
				if fs.NumDots >= fs.DotsRequired {
					if fs.RoundsPlayed != 0 {
						fs.Step = FishingStepGotBite
					} else {
						fs.Step = FishingStepCheckForBite
					}
					fs.RoundsPlayed++
				} else {
					fs.NumDots++
				}
			}
			return res

		case FishingStepCheckForBite:
			if engine == nil || !engine.DoesCurrentMapHaveFishingMons(ctx) {
				fs.Step = FishingStepNotEvenNibble
				continue
			}
			if RollForBite(fs.Cfg, fs.Rod, ctx.Party, ctx.Snap, ctx.Move, ctx.TimeOfDay, ctx.RNG) {
				fs.Step = FishingStepGotBite
			} else {
				fs.Step = FishingStepNotEvenNibble
			}

		case FishingStepGotBite:
			res.BiteMessage = true
			fs.FrameCounter = 0
			if fs.Cfg.Minigame <= constants.Gen2 {
				fs.Step = FishingStepAPressNoMinigame
			} else {
				fs.Step = FishingStepWaitForA
			}
			return res

		case FishingStepWaitForA:
			fs.FrameCounter++
			rodIdx := int(fs.Rod)
			if rodIdx > 2 {
				rodIdx = 2
			}
			if fs.FrameCounter >= reelTimeouts[rodIdx] {
				fs.Step = FishingStepGotAway
				continue
			}
			if (newKeys & movement.KeyA) != 0 {
				fs.Step = FishingStepCheckMoreDots
			}
			return res

		case FishingStepAPressNoMinigame:
			if (newKeys & movement.KeyA) != 0 {
				fs.Step = FishingStepMonOnHook
			}
			return res

		case FishingStepCheckMoreDots:
			fs.Step = FishingStepMonOnHook
			rodIdx := int(fs.Rod)
			if rodIdx > 2 {
				rodIdx = 2
			}
			if fs.RoundsPlayed < fs.MinRoundsRequired {
				fs.Step = FishingStepInitDots
			} else if fs.RoundsPlayed < 2 && ctx.RNG != nil {
				prob := int16(ctx.RNG.Random() % 100)
				if moreDotsChance[rodIdx][fs.RoundsPlayed] > prob {
					fs.Step = FishingStepInitDots
				}
			}
			return res

		case FishingStepMonOnHook:
			fs.Step = FishingStepStartEncounter
			return res

		case FishingStepStartEncounter:
			fs.Active = false
			fs.Step = FishingStepEnded
			res.Completed = true
			if engine != nil {
				res.Encounter = engine.FishingWildEncounter(fs.Rod, ctx)
			}
			return res

		case FishingStepNotEvenNibble:
			if engine != nil {
				engine.ChainFishingDexNavStreak = 0
			}
			fs.Active = false
			fs.Step = FishingStepEnded
			res.Completed = true
			res.NotEvenBite = true
			return res

		case FishingStepGotAway:
			if engine != nil {
				engine.ChainFishingDexNavStreak = 0
			}
			fs.Active = false
			fs.Step = FishingStepEnded
			res.Completed = true
			res.GotAway = true
			return res

		default:
			fs.Active = false
			return res
		}
	}
	return res
}

// UpdateChainFishingStreak incrementa la racha de Chain Fishing hasta 255 si I_FISHING_CHAIN está activo
// (PBH: UpdateChainFishingStreak).
func UpdateChainFishingStreak(cfg config.FishingConfig, engine *WildEncounterEngine) {
	if !cfg.Chain || engine == nil || engine.ChainFishingDexNavStreak == 0xFF {
		return
	}
	engine.ChainFishingDexNavStreak++
}

// CalculateChainFishingShinyRolls devuelve las tiradas shiny extra (2 * min(streak, 20))
// (PBH: CalculateChainFishingShinyRolls).
func CalculateChainFishingShinyRolls(cfg config.FishingConfig, engine *WildEncounterEngine) uint32 {
	if !cfg.Chain || engine == nil || !engine.IsFishingEncounter {
		return 0
	}
	streak := engine.ChainFishingDexNavStreak
	if streak > fishingChainShinyMax {
		streak = fishingChainShinyMax
	}
	return 2 * uint32(streak)
}

// ShouldUseFishingEnvironmentInBattle devuelve true en Gen 4+ durante combates de pesca
// (PBH: ShouldUseFishingEnvironmentInBattle).
func ShouldUseFishingEnvironmentInBattle(cfg config.FishingConfig, engine *WildEncounterEngine) bool {
	return cfg.Environment >= constants.Gen4 && engine != nil && engine.IsFishingEncounter
}
