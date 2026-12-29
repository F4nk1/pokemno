// PBH Ref: include/pokemon.h (struct Volatiles, struct BattlePokemon), src/pokemon.c (PokemonToBattleMon), include/constants/battle.h (VOLATILE_DEFINITIONS)
package state

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// Volatiles agrupa todos los estados volátiles de un combatiente en campo
// exactamente según VOLATILE_DEFINITIONS en include/constants/battle.h:178-295.
type Volatiles struct {
	ConfusionTurns          uint8                           // 0..B_CONFUSION_TURNS+1 (baton passable)
	Flinched                bool                            // 0..1
	UproarTurns             uint8                           // 0..5
	Torment                 bool                            // 0..1
	BideTurns               uint8                           // 0..3
	RampageTurns            uint8                           // 0..B_RAMPAGE_TURNS+1
	MultipleTurns           bool                            // 0..1
	Wrapped                 bool                            // 0..1
	WrappedBy               constants.BattlerID             // 0..3
	WrappedMove             constants.Move                  // 0..MovesCountAll-1
	Powder                  bool                            // 0..1
	Infatuation             constants.BattlerID             // 0..3 (bitmask / battler según PBH MAX_BITS(MAX_BATTLERS_COUNT))
	DefenseCurl             bool                            // 0..1
	Transformed             bool                            // 0..1
	Rage                    bool                            // 0..1
	Substitute              bool                            // 0..1 (baton passable)
	DestinyBond             uint8                           // 0..2
	EscapePrevention        bool                            // 0..1 (baton passable)
	Nightmare               bool                            // 0..1
	Cursed                  bool                            // 0..1 (baton passable)
	Foresight               bool                            // 0..1
	DragonCheer             bool                            // 0..1 (baton passable)
	FocusEnergy             bool                            // 0..1 (baton passable)
	BonusCritStages         uint8                           // 0..4
	SemiInvulnerable        constants.SemiInvulnerableState // enum SemiInvulnerableState
	Electrified             bool                            // 0..1
	MudSport                bool                            // 0..1 (baton passable)
	WaterSport              bool                            // 0..1 (baton passable)
	InfiniteConfusion       bool                            // 0..1 (baton passable)
	SaltCure                bool                            // 0..1
	SyrupBomb               bool                            // 0..1
	StickySyrupedBy         constants.BattlerID             // 0..3
	GlaiveRush              bool                            // 0..1
	LeechSeed               constants.BattlerID             // 0..3 (baton passable)
	LockOn                  uint8                           // 0..2 (baton passable)
	PerishSong              bool                            // 0..1 (baton passable)
	Minimize                bool                            // 0..1
	ChargeTimer             uint8                           // 0..3
	Root                    bool                            // 0..1 (baton passable)
	Yawn                    uint8                           // 0..2
	Imprison                bool                            // 0..1
	Grudge                  bool                            // 0..1
	GastroAcid              bool                            // 0..1 (baton passable)
	Embargo                 bool                            // 0..1 (baton passable)
	SmackDown               bool                            // 0..1
	Telekinesis             bool                            // 0..1 (baton passable)
	MiracleEye              bool                            // 0..1
	MagnetRise              bool                            // 0..1 (baton passable)
	HealBlock               bool                            // 0..1 (baton passable)
	AquaRing                bool                            // 0..1 (baton passable)
	LaserFocus              bool                            // 0..1
	PowerTrick              bool                            // 0..1 (baton passable)
	NoRetreat               bool                            // 0..1 (baton passable)
	VesselOfRuin            bool                            // 0..1
	SwordOfRuin             bool                            // 0..1
	TabletsOfRuin           bool                            // 0..1
	BeadsOfRuin             bool                            // 0..1
	IsTransformedMonShiny   bool                            // 0..1
	TransformedMonPID       uint32                          // uint32
	TransformedMonSpecies   constants.SpeciesID             // 0..NumSpecies
	DisabledMove            constants.Move                  // 0..MovesCountAll
	EncoredMove             constants.Move                  // 0..MovesCountAll
	ConsecutiveMoveUses     uint8                           // VOLATILE_PROTECT_USES (0..255)
	StockpileCounter        uint8                           // 0..MaxStatStage
	StockpileDef            uint8                           // 0..MaxStatStage
	StockpileSpDef          uint8                           // 0..MaxStatStage
	StockpileBeforeDef      uint8                           // 0..MaxStatStage
	StockpileBeforeSpDef    uint8                           // 0..MaxStatStage
	SubstituteHP            uint8                           // 0..255
	EncoredMovePos          uint8                           // 0..MaxMonMoves-1
	DisableTimer            uint8                           // 0..B_DISABLE_TIMER
	EncoreTimer             uint8                           // 0..B_ENCORE_TIMER
	PerishSongTimer         uint8                           // 0..B_PERISH_SONG_TIMER
	RolloutTimer            uint8                           // 0..255
	FuryCutterCounter       uint8                           // 0..255
	MetronomeItemCounter    uint8                           // 0..255
	BattlerPreventingEscape constants.BattlerID             // 0..3
	BattlerWithSureHit      constants.BattlerID             // 0..3
	MimickedMoves           uint8                           // bitmask 4 bits
	RechargeTimer           uint8                           // 0..2
	AutotomizeCount         uint8                           // 0..255
	SlowStartTimer          uint8                           // 0..B_SLOW_START_TIMER
	EmbargoTimer            uint8                           // 0..B_EMBARGO_TIMER
	MagnetRiseTimer         uint8                           // 0..B_MAGNET_RISE_TIMER
	TelekinesisTimer        uint8                           // 0..B_TELEKINESIS_TIMER
	HealBlockTimer          uint8                           // 0..B_HEAL_BLOCK_TIMER
	TauntTimer              uint8                           // 0..B_TAUNT_TIMER
	TormentTimer            uint8                           // 0..B_TORMENT_TIMER
	LaserFocusTimer         uint8                           // 0..B_LASER_FOCUS_TIMER
	ThroatChopTimer         uint8                           // 0..B_THROAT_CHOP_TIMER
	WrapTurns               uint8                           // 0..B_WRAP_TURNS
	SyrupBombTimer          uint8                           // 0..B_SYRUP_BOMB_TIMER
	UsedMoves               uint8                           // bitmask 4 bits
	TruantCounter           bool                            // 0..1
	TruantSwitchInHack      bool                            // 0..1
	TarShot                 bool                            // 0..1
	Octolock                bool                            // 0..1
	CudChew                 bool                            // 0..1
	WeatherAbilityDone      bool                            // 0..1
	TerrainAbilityDone      bool                            // 0..1
	SyrupBombIsShiny        bool                            // 0..1
	UsedProteanLibero       bool                            // 0..1
	FlashFireBoosted        bool                            // 0..1
	BoosterEnergyActivated  bool                            // 0..1
	OverwrittenAbility      constants.Ability               // 0..AbilitiesCount
	RoostActive             bool                            // 0..1
	UnburdenActive          bool                            // 0..1
	NeutralizingGas         bool                            // 0..1
	UnnerveActivated        bool                            // 0..1
	Endured                 bool                            // 0..1
	TryEjectPack            bool                            // 0..1
	OctolockedBy            constants.BattlerID             // 0..3
	ParadoxBoostedStat      constants.Stat                  // 0..NumStats-1
	UnableToUseMove         bool                            // 0..1
	ActivateDancer          bool                            // 0..1
}

// ClearBatonPassable preserva los volátiles marcados con V_BATON_PASSABLE al hacer Baton Pass
// y limpia los no transferibles (PBH: VOLATILE_DEFINITIONS).
func (v *Volatiles) BatonPassCopy() Volatiles {
	return Volatiles{
		ConfusionTurns:    v.ConfusionTurns,
		Substitute:        v.Substitute,
		SubstituteHP:      v.SubstituteHP,
		EscapePrevention:  v.EscapePrevention,
		Cursed:            v.Cursed,
		DragonCheer:       v.DragonCheer,
		FocusEnergy:       v.FocusEnergy,
		MudSport:          v.MudSport,
		WaterSport:        v.WaterSport,
		InfiniteConfusion: v.InfiniteConfusion,
		LeechSeed:         v.LeechSeed,
		LockOn:            v.LockOn,
		PerishSong:        v.PerishSong,
		PerishSongTimer:   v.PerishSongTimer,
		Root:              v.Root,
		GastroAcid:        v.GastroAcid,
		Embargo:           v.Embargo,
		EmbargoTimer:      v.EmbargoTimer,
		Telekinesis:       v.Telekinesis,
		TelekinesisTimer:  v.TelekinesisTimer,
		MagnetRise:        v.MagnetRise,
		MagnetRiseTimer:   v.MagnetRiseTimer,
		HealBlock:         v.HealBlock,
		HealBlockTimer:    v.HealBlockTimer,
		AquaRing:          v.AquaRing,
		PowerTrick:        v.PowerTrick,
		NoRetreat:         v.NoRetreat,
	}
}

// BattlePokemon representa un Pokémon activo en el campo de batalla (PBH: struct BattlePokemon en include/pokemon.h:320-360).
type BattlePokemon struct {
	Species     constants.SpeciesID
	Attack      uint16
	Defense     uint16
	Speed       uint16
	SpAttack    uint16
	SpDefense   uint16
	Moves       [constants.MaxMonMoves]constants.Move
	HPIV        uint8 // 0..31
	AttackIV    uint8 // 0..31
	DefenseIV   uint8 // 0..31
	SpeedIV     uint8 // 0..31
	SpAttackIV  uint8 // 0..31
	SpDefenseIV uint8 // 0..31
	AbilityNum  uint8 // 0..2
	StatStages  [constants.NumBattleStats]int8
	Ability     constants.Ability
	Types       [3]constants.Type
	PP          [constants.MaxMonMoves]uint8
	HP          uint16
	Level       uint8
	Friendship  uint8
	MaxHP       uint16
	Item        constants.Item
	Nickname    string
	PPBonuses   uint8
	OTName      string
	Experience  uint32
	Personality uint32
	Status1     constants.Status1
	Volatiles   Volatiles
	OTID        uint32
	MetLevel    uint8
	IsShiny     bool
}

// PokemonToBattleMon convierte un entity.Pokemon de equipo en su representación de combate
// replicando exactamente PokemonToBattleMon en src/pokemon.c:3819-3866.
func PokemonToBattleMon(snap *catalog.CatalogSnapshot, src *entity.Pokemon, dst *BattlePokemon) {
	if src == nil || dst == nil {
		return
	}
	*dst = BattlePokemon{}

	for i := 0; i < constants.MaxMonMoves; i++ {
		dst.Moves[i] = src.Box.Moves[i]
		dst.PP[i] = src.Box.PP[i]
	}

	dst.Species = src.Box.Species
	dst.Item = src.Box.HeldItem
	dst.PPBonuses = src.Box.PPBonuses
	dst.Friendship = src.Box.Friendship
	dst.Experience = src.Box.Experience
	dst.HPIV = src.Box.IVs[constants.StatHP]
	dst.AttackIV = src.Box.IVs[constants.StatAtk]
	dst.DefenseIV = src.Box.IVs[constants.StatDef]
	dst.SpeedIV = src.Box.IVs[constants.StatSpeed]
	dst.SpAttackIV = src.Box.IVs[constants.StatSpAtk]
	dst.SpDefenseIV = src.Box.IVs[constants.StatSpDef]
	dst.Personality = src.Box.Personality
	dst.Status1 = src.Status
	dst.Level = src.Level
	dst.HP = src.HP
	dst.MaxHP = src.MaxHP
	dst.Attack = src.Attack
	dst.Defense = src.Defense
	dst.Speed = src.Speed
	dst.SpAttack = src.SpAttack
	dst.SpDefense = src.SpDefense
	dst.AbilityNum = src.Box.AbilityNum
	dst.OTID = src.Box.OTID
	dst.MetLevel = src.Box.MetLevel
	dst.IsShiny = entity.IsMonShiny(src)
	dst.Nickname = src.Box.Nickname
	dst.OTName = src.Box.OTName

	if snap != nil {
		if sp, ok := snap.Species[dst.Species]; ok {
			dst.Types[0] = sp.Types[0]
			dst.Types[1] = sp.Types[1]
		}
		dst.Ability = entity.GetAbilityBySpecies(snap, dst.Species, dst.AbilityNum)
	}
	dst.Types[2] = constants.TypeMystery

	for i := range dst.StatStages {
		dst.StatStages[i] = constants.DefaultStatStage
	}
}

// SetType fija los tres slots de tipo del combatiente (PBH: SET_BATTLER_TYPE en include/battle.h:768).
func (bp *BattlePokemon) SetType(t constants.Type) {
	bp.Types[0] = t
	bp.Types[1] = t
	bp.Types[2] = constants.TypeMystery
}

// RestoreType restaura los tipos base de la especie (PBH: RESTORE_BATTLER_TYPE en include/battle.h:775).
func (bp *BattlePokemon) RestoreType(snap *catalog.CatalogSnapshot) {
	if snap != nil {
		if sp, ok := snap.Species[bp.Species]; ok {
			bp.Types[0] = sp.Types[0]
			bp.Types[1] = sp.Types[1]
		}
	}
	bp.Types[2] = constants.TypeMystery
}

// HasAnyType comprueba si alguno de los 3 tipos del combatiente coincide con typesList.
func HasAnyType(battlerTypes [3]constants.Type, targets ...constants.Type) bool {
	for _, want := range targets {
		if battlerTypes[0] == want || battlerTypes[1] == want || battlerTypes[2] == want {
			return true
		}
	}
	return false
}

// IsTypeless devuelve true si los 3 slots son TypeMystery (PBH: IS_BATTLER_TYPELESS en include/battle.h:761).
func IsTypeless(battlerTypes [3]constants.Type) bool {
	return battlerTypes[0] == constants.TypeMystery &&
		battlerTypes[1] == constants.TypeMystery &&
		battlerTypes[2] == constants.TypeMystery
}
