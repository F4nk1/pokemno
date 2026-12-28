// PBH Ref: include/generational_changes.h, src/generational_changes.c

package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// GenChanges almacena la configuración de cambios generacionales de combate y Pokérus.
// Reemplaza al struct bitfield C y al puntero global de testing (gConfigChangesTestOverride)
// mediante una estructura pura e instanciable sin estado global mutable.
type GenChanges struct {
	// Calculation settings
	CritChance uint32
	CritMultiplier uint32
	ParalysisSpeed uint32
	ConfusionSelfDmgChance uint32
	MultiHitChance uint32
	WhiteoutMoney uint32
	LightBallAttackBoost uint32

	// Experience settings
	ExpCatch uint32
	TrainerExpMultiplier uint32
	SplitExp uint32
	ScaledExp uint32
	UnevolvedExpMultiplier uint32
	LevelUpNotification uint32

	// Stat settings
	BadgeBoost uint32
	FriendshipBoost uint32
	MaxLevelEVGains uint32
	RecalculateStats uint32

	// Damage settings
	BurnDamage uint32
	BurnFacadeDmg uint32
	BindingDamage uint32
	PsywaveDmg uint32
	PaybackSwitchBoost uint32
	HiddenPowerDmg uint32
	RoughSkinDmg uint32
	KnockOffDmg uint32
	SportDmgReduction uint32
	ExplosionDefense uint32
	ParentalBondDmg uint32
	MultipleTargetsDmg uint32

	// Type settings
	GhostsEscape uint32
	ParalyzeElectric uint32
	PowderGrass uint32
	PowderOvercoat uint32
	UpdatedTypeMatchups uint32
	PranksterDarkTypes uint32
	SheerColdImmunity uint32
	RoostPureFlying uint32
	StatusTypeImmunity uint32
	HiddenPowerCounter uint32

	// Turn settings
	BindingTurns uint32
	UproarTurns uint32
	UproarIgnoreSoundproof uint32
	DisableTurns uint32
	TailwindTurns uint32
	SleepTurns uint32
	TauntTurns uint32
	SportTurns uint32
	MegaEvoTurnOrder uint32
	RecalcTurnAfterActions uint32
	FaintSwitchIn uint32

	// Move data settings
	UpdatedMoveData uint32
	UpdatedMoveTypes uint32
	UpdatedMoveFlags uint32
	PhysicalSpecialSplit uint32
	RecoilIfMissDmg uint32
	KlutzFlingInteraction uint32
	UpdatedConversion uint32
	UpdatedConversion2 uint32
	PPReducedBySpite uint32
	ExtrapolatedMoveFlags uint32
	ModernTrickChoiceLock uint32

	// Ability data settings
	UpdatedAbilityData uint32

	// Move accuracy settings
	ToxicNeverMiss uint32
	MinimizeDmgAcc uint32
	BlizzardHail uint32
	SheerColdAcc uint32

	// Move stat change settings
	FellStingerStatRaise uint32
	KingsShieldLowerAtk uint32
	SpeedBuffingRapidSpin uint32
	ChargeSpDefRaise uint32
	MinimizeEvasion uint32
	GrowthStatRaise uint32
	FocusEnergyCritRatio uint32
	PsychUpCritRatio uint32

	// Other move settings
	IncinerateGems uint32
	CanSpiteFail uint32
	CrashIfTargetImmune uint32
	MementoFail uint32
	PartingShotSwitch uint32
	BatonPassTrapping uint32
	GlareGhost uint32
	SkillSwap uint32
	BrickBreak uint32
	WishHPSource uint32
	RampageCancelling uint32
	HealBlocking uint32
	RootedGrounding uint32
	MetronomeMoves uint32
	TeleportBehavior uint32
	BeatUp uint32
	DarkVoidFail uint32
	HitThaw uint32
	HealingWishSwitch uint32
	DefogEffectClearing uint32
	StockpileRaisesDefs uint32
	TransformSemiInvFail uint32
	TransformTargetFail uint32
	TransformUserFail uint32
	TransformSubstituteFail uint32
	TransformShiny uint32
	TransformFormChanges uint32
	WideGuard uint32
	QuickGuard uint32
	Imprison uint32
	TauntMeFirst uint32
	AllySwitchFailChance uint32
	SketchBans uint32
	KnockOffRemoval uint32
	HealBellSoundproof uint32
	Charge uint32
	PowderStatusHeavyRain uint32
	AfterYouTurnOrder uint32
	QuashTurnOrder uint32
	DestinyBondFail uint32
	ForesightFail uint32
	MiracleEyeFail uint32
	PursuitTarget uint32
	SkipRecharge uint32
	EncoreTarget uint32
	TimeOfDayHealingMoves uint32
	DreamEaterLiquidOoze uint32
	FocusPunchFailure uint32
	RageBuilds uint32
	CheckUserFailure uint32
	AbsorbMessage uint32

	// Ability settings
	GaleWings uint32
	StanceChangeFail uint32
	ShadowTagEscape uint32
	MoodyAccEvasion uint32
	FlashFireFrozen uint32
	SynchronizeToxic uint32
	UpdatedIntimidate uint32
	ObliviousTaunt uint32
	Sturdy uint32
	PlusMinusInteraction uint32
	WeatherForms uint32
	SymbiosisGems uint32
	RedirectAbilityImmunity uint32
	RedirectAbilityAllies uint32
	LeafGuardPreventsRest uint32
	TransistorBoost uint32
	IlluminateEffect uint32
	WeakArmorSpeed uint32
	ProteanLibero uint32
	IntrepidSword uint32
	DauntlessShield uint32
	DisguiseHPLoss uint32
	AbilityTriggerChance uint32
	PickupWild uint32
	MagicGuard uint32
	BattleBond uint32
	AteMultiplier uint32
	DefiantStickyWeb uint32
	InfiltratorSubstitute uint32

	// Item settings
	ConfuseBerriesHeal uint32
	XItemsBuff uint32
	MentalHerb uint32
	TrainersKnockOffItems uint32
	ReturnStolenNPCItems uint32
	StealWildItems uint32
	RestoreHeldBattleItems uint32
	SoulDewBoost uint32
	NetBallModifier uint32
	DiveBallModifier uint32
	NestBallModifier uint32
	RepeatBallModifier uint32
	TimerBallModifier uint32
	DuskBallModifier uint32
	QuickBallModifier uint32
	LureBallModifier uint32
	HeavyBallModifier uint32
	DreamBallModifier uint32
	SportBallModifier uint32
	SafariBallModifier uint32
	FriendBallModifier uint32
	SereneGraceBoost uint32
	IronBall uint32

	// Weather settings
	AbilityWeather uint32
	SandstormSpDefBoost uint32
	OverworldFog uint32
	OverworldSnow uint32
	SnowWarning uint32
	PreferredIceWeather uint32

	// Terrain settings
	TerrainTypeBoost uint32
	SecretPowerEffect uint32
	SecretPowerAnimation uint32
	NaturePowerMoves uint32
	CamouflageTypes uint32

	// Catching settings
	SemiInvulnerableCatch uint32
	IncapacitatedCatchBonus uint32
	LowLevelCatchBonus uint32
	MissingBadgeCatchMalus uint32
	CriticalCaptureIfOwned uint32

	// Other settings
	WildNaturalEnemies uint32
	AffectionMechanics uint32
	ObedienceMechanics uint32
	UseFrostbite uint32
	SandstormSolarBeam uint32
	CounterMirrorCoatAlly uint32
	CounterTryHitPartner uint32

	// Pokérus settings
	PokerusEnabled uint32
	PokerusSpreadAdjacency uint32
	PokerusSpreadDaysLeft uint32
	PokerusInfectAgain uint32
	PokerusInfectEgg uint32
	PokerusHerdImmunity uint32
	PokerusWeakVariant uint32
}

// DefaultGenChanges devuelve una instancia de GenChanges inicializada con los
// valores por defecto de PBH (include/config/battle.h e include/config/pokerus.h).
func DefaultGenChanges() GenChanges {
	return GenChanges{
		// Calculation settings
		CritChance: uint32(constants.GenLatest),
		CritMultiplier: uint32(constants.GenLatest),
		ParalysisSpeed: uint32(constants.GenLatest),
		ConfusionSelfDmgChance: uint32(constants.GenLatest),
		MultiHitChance: uint32(constants.GenLatest),
		WhiteoutMoney: uint32(constants.GenLatest),
		LightBallAttackBoost: uint32(constants.GenLatest),

		// Experience settings
		ExpCatch: uint32(constants.GenLatest),
		TrainerExpMultiplier: uint32(constants.GenLatest),
		SplitExp: uint32(constants.GenLatest),
		ScaledExp: uint32(constants.GenLatest),
		UnevolvedExpMultiplier: uint32(constants.GenLatest),
		LevelUpNotification: uint32(constants.GenLatest),

		// Stat settings
		BadgeBoost: uint32(constants.GenLatest),
		FriendshipBoost: 0,
		MaxLevelEVGains: uint32(constants.GenLatest),
		RecalculateStats: uint32(constants.GenLatest),

		// Damage settings
		BurnDamage: uint32(constants.GenLatest),
		BurnFacadeDmg: uint32(constants.GenLatest),
		BindingDamage: uint32(constants.GenLatest),
		PsywaveDmg: uint32(constants.GenLatest),
		PaybackSwitchBoost: uint32(constants.GenLatest),
		HiddenPowerDmg: uint32(constants.GenLatest),
		RoughSkinDmg: uint32(constants.GenLatest),
		KnockOffDmg: uint32(constants.GenLatest),
		SportDmgReduction: uint32(constants.GenLatest),
		ExplosionDefense: uint32(constants.GenLatest),
		ParentalBondDmg: uint32(constants.GenLatest),
		MultipleTargetsDmg: uint32(constants.GenLatest),

		// Type settings
		GhostsEscape: uint32(constants.GenLatest),
		ParalyzeElectric: uint32(constants.GenLatest),
		PowderGrass: uint32(constants.GenLatest),
		PowderOvercoat: uint32(constants.GenLatest),
		UpdatedTypeMatchups: uint32(constants.GenLatest),
		PranksterDarkTypes: uint32(constants.GenLatest),
		SheerColdImmunity: uint32(constants.GenLatest),
		RoostPureFlying: uint32(constants.GenLatest),
		StatusTypeImmunity: uint32(constants.GenLatest),
		HiddenPowerCounter: uint32(constants.GenLatest),

		// Turn settings
		BindingTurns: uint32(constants.GenLatest),
		UproarTurns: uint32(constants.GenLatest),
		UproarIgnoreSoundproof: uint32(constants.GenLatest),
		DisableTurns: uint32(constants.GenLatest),
		TailwindTurns: uint32(constants.GenLatest),
		SleepTurns: uint32(constants.GenLatest),
		TauntTurns: uint32(constants.GenLatest),
		SportTurns: uint32(constants.GenLatest),
		MegaEvoTurnOrder: uint32(constants.GenLatest),
		RecalcTurnAfterActions: uint32(constants.GenLatest),
		FaintSwitchIn: uint32(constants.GenLatest),

		// Move data settings
		UpdatedMoveData: uint32(constants.GenLatest),
		UpdatedMoveTypes: uint32(constants.GenLatest),
		UpdatedMoveFlags: uint32(constants.GenLatest),
		PhysicalSpecialSplit: uint32(constants.GenLatest),
		RecoilIfMissDmg: uint32(constants.GenLatest),
		KlutzFlingInteraction: uint32(constants.GenLatest),
		UpdatedConversion: uint32(constants.GenLatest),
		UpdatedConversion2: uint32(constants.GenLatest),
		PPReducedBySpite: uint32(constants.GenLatest),
		ExtrapolatedMoveFlags: 1,
		ModernTrickChoiceLock: uint32(constants.GenLatest),

		// Ability data settings
		UpdatedAbilityData: uint32(constants.GenLatest),

		// Move accuracy settings
		ToxicNeverMiss: uint32(constants.GenLatest),
		MinimizeDmgAcc: uint32(constants.GenLatest),
		BlizzardHail: uint32(constants.GenLatest),
		SheerColdAcc: uint32(constants.GenLatest),

		// Move stat change settings
		FellStingerStatRaise: uint32(constants.GenLatest),
		KingsShieldLowerAtk: uint32(constants.GenLatest),
		SpeedBuffingRapidSpin: uint32(constants.GenLatest),
		ChargeSpDefRaise: uint32(constants.GenLatest),
		MinimizeEvasion: uint32(constants.GenLatest),
		GrowthStatRaise: uint32(constants.GenLatest),
		FocusEnergyCritRatio: uint32(constants.GenLatest),
		PsychUpCritRatio: uint32(constants.GenLatest),

		// Other move settings
		IncinerateGems: uint32(constants.GenLatest),
		CanSpiteFail: uint32(constants.GenLatest),
		CrashIfTargetImmune: uint32(constants.GenLatest),
		MementoFail: uint32(constants.GenLatest),
		PartingShotSwitch: uint32(constants.GenLatest),
		BatonPassTrapping: uint32(constants.GenLatest),
		GlareGhost: uint32(constants.GenLatest),
		SkillSwap: uint32(constants.GenLatest),
		BrickBreak: uint32(constants.GenLatest),
		WishHPSource: uint32(constants.GenLatest),
		RampageCancelling: uint32(constants.GenLatest),
		HealBlocking: uint32(constants.GenLatest),
		RootedGrounding: uint32(constants.GenLatest),
		MetronomeMoves: uint32(constants.GenLatest),
		TeleportBehavior: uint32(constants.GenLatest),
		BeatUp: uint32(constants.GenLatest),
		DarkVoidFail: uint32(constants.GenLatest),
		HitThaw: uint32(constants.GenLatest),
		HealingWishSwitch: uint32(constants.GenLatest),
		DefogEffectClearing: uint32(constants.GenLatest),
		StockpileRaisesDefs: uint32(constants.GenLatest),
		TransformSemiInvFail: uint32(constants.GenLatest),
		TransformTargetFail: uint32(constants.GenLatest),
		TransformUserFail: uint32(constants.GenLatest),
		TransformSubstituteFail: uint32(constants.GenLatest),
		TransformShiny: uint32(constants.GenLatest),
		TransformFormChanges: uint32(constants.GenLatest),
		WideGuard: uint32(constants.GenLatest),
		QuickGuard: uint32(constants.GenLatest),
		Imprison: uint32(constants.GenLatest),
		TauntMeFirst: uint32(constants.GenLatest),
		AllySwitchFailChance: uint32(constants.GenLatest),
		SketchBans: uint32(constants.GenLatest),
		KnockOffRemoval: uint32(constants.GenLatest),
		HealBellSoundproof: uint32(constants.GenLatest),
		Charge: uint32(constants.GenLatest),
		PowderStatusHeavyRain: uint32(constants.GenLatest),
		AfterYouTurnOrder: uint32(constants.GenLatest),
		QuashTurnOrder: uint32(constants.GenLatest),
		DestinyBondFail: uint32(constants.GenLatest),
		ForesightFail: uint32(constants.GenLatest),
		MiracleEyeFail: uint32(constants.GenLatest),
		PursuitTarget: uint32(constants.GenLatest),
		SkipRecharge: uint32(constants.GenLatest),
		EncoreTarget: uint32(constants.GenLatest),
		TimeOfDayHealingMoves: uint32(constants.GenLatest),
		DreamEaterLiquidOoze: uint32(constants.GenLatest),
		FocusPunchFailure: uint32(constants.GenLatest),
		RageBuilds: uint32(constants.GenLatest),
		CheckUserFailure: uint32(constants.GenLatest),
		AbsorbMessage: uint32(constants.GenLatest),

		// Ability settings
		GaleWings: uint32(constants.GenLatest),
		StanceChangeFail: uint32(constants.GenLatest),
		ShadowTagEscape: uint32(constants.GenLatest),
		MoodyAccEvasion: uint32(constants.GenLatest),
		FlashFireFrozen: uint32(constants.GenLatest),
		SynchronizeToxic: uint32(constants.GenLatest),
		UpdatedIntimidate: uint32(constants.GenLatest),
		ObliviousTaunt: uint32(constants.GenLatest),
		Sturdy: uint32(constants.GenLatest),
		PlusMinusInteraction: uint32(constants.GenLatest),
		WeatherForms: uint32(constants.GenLatest),
		SymbiosisGems: uint32(constants.GenLatest),
		RedirectAbilityImmunity: uint32(constants.GenLatest),
		RedirectAbilityAllies: uint32(constants.GenLatest),
		LeafGuardPreventsRest: uint32(constants.GenLatest),
		TransistorBoost: uint32(constants.GenLatest),
		IlluminateEffect: uint32(constants.GenLatest),
		WeakArmorSpeed: uint32(constants.GenLatest),
		ProteanLibero: uint32(constants.GenLatest),
		IntrepidSword: uint32(constants.GenLatest),
		DauntlessShield: uint32(constants.GenLatest),
		DisguiseHPLoss: uint32(constants.GenLatest),
		AbilityTriggerChance: uint32(constants.GenLatest),
		PickupWild: uint32(constants.GenLatest),
		MagicGuard: uint32(constants.GenLatest),
		BattleBond: uint32(constants.GenLatest),
		AteMultiplier: uint32(constants.GenLatest),
		DefiantStickyWeb: uint32(constants.GenLatest),
		InfiltratorSubstitute: uint32(constants.GenLatest),

		// Item settings
		ConfuseBerriesHeal: uint32(constants.GenLatest),
		XItemsBuff: uint32(constants.GenLatest),
		MentalHerb: uint32(constants.GenLatest),
		TrainersKnockOffItems: 1,
		ReturnStolenNPCItems: uint32(constants.GenLatest),
		StealWildItems: uint32(constants.GenLatest),
		RestoreHeldBattleItems: uint32(constants.GenLatest),
		SoulDewBoost: uint32(constants.GenLatest),
		NetBallModifier: uint32(constants.GenLatest),
		DiveBallModifier: uint32(constants.GenLatest),
		NestBallModifier: uint32(constants.GenLatest),
		RepeatBallModifier: uint32(constants.GenLatest),
		TimerBallModifier: uint32(constants.GenLatest),
		DuskBallModifier: uint32(constants.GenLatest),
		QuickBallModifier: uint32(constants.GenLatest),
		LureBallModifier: uint32(constants.GenLatest),
		HeavyBallModifier: uint32(constants.GenLatest),
		DreamBallModifier: uint32(constants.GenLatest),
		SportBallModifier: uint32(constants.GenLatest),
		SafariBallModifier: uint32(constants.GenLatest),
		FriendBallModifier: uint32(constants.GenLatest),
		SereneGraceBoost: uint32(constants.GenLatest),
		IronBall: uint32(constants.GenLatest),

		// Weather settings
		AbilityWeather: uint32(constants.GenLatest),
		SandstormSpDefBoost: uint32(constants.GenLatest),
		OverworldFog: uint32(constants.GenLatest),
		OverworldSnow: uint32(constants.GenLatest),
		SnowWarning: uint32(constants.GenLatest),
		PreferredIceWeather: uint32(IceWeatherBoth), // B_ICE_WEATHER_BOTH

		// Terrain settings
		TerrainTypeBoost: uint32(constants.GenLatest),
		SecretPowerEffect: uint32(constants.GenLatest),
		SecretPowerAnimation: uint32(constants.GenLatest),
		NaturePowerMoves: uint32(constants.GenLatest),
		CamouflageTypes: uint32(constants.GenLatest),

		// Catching settings
		SemiInvulnerableCatch: uint32(constants.GenLatest),
		IncapacitatedCatchBonus: uint32(constants.GenLatest),
		LowLevelCatchBonus: uint32(constants.GenLatest),
		MissingBadgeCatchMalus: uint32(constants.GenLatest),
		CriticalCaptureIfOwned: uint32(constants.GenLatest),

		// Other settings
		WildNaturalEnemies: 1,
		AffectionMechanics: 1,
		ObedienceMechanics: uint32(constants.GenLatest),
		UseFrostbite: 0,
		SandstormSolarBeam: uint32(constants.GenLatest),
		CounterMirrorCoatAlly: uint32(constants.GenLatest),
		CounterTryHitPartner: uint32(constants.GenLatest),

		// Pokérus settings
		PokerusEnabled: 1,
		PokerusSpreadAdjacency: uint32(constants.GenLatest),
		PokerusSpreadDaysLeft: uint32(constants.GenLatest),
		PokerusInfectAgain: uint32(constants.GenLatest),
		PokerusInfectEgg: 0,
		PokerusHerdImmunity: 0,
		PokerusWeakVariant: 0,
	}
}

// Clone devuelve una copia independiente de GenChanges.
// Reemplaza a TestInitConfigData / TestFreeConfigData sin memoria global ni Alloc/Free.
func (g GenChanges) Clone() GenChanges {
	return g
}

// GetConfig obtiene el valor de una configuración generacional por su constants.ConfigTag.
// Devuelve 0 si g es nil o si configTag es inválido.
func (g *GenChanges) GetConfig(configTag constants.ConfigTag) uint32 {
	if g == nil {
		return 0
	}
	switch configTag {
	case constants.ConfigBCritChance:
		return g.CritChance
	case constants.ConfigBCritMultiplier:
		return g.CritMultiplier
	case constants.ConfigBParalysisSpeed:
		return g.ParalysisSpeed
	case constants.ConfigBConfusionSelfDmgChance:
		return g.ConfusionSelfDmgChance
	case constants.ConfigBMultiHitChance:
		return g.MultiHitChance
	case constants.ConfigBWhiteoutMoney:
		return g.WhiteoutMoney
	case constants.ConfigBLightBallAttackBoost:
		return g.LightBallAttackBoost
	case constants.ConfigBExpCatch:
		return g.ExpCatch
	case constants.ConfigBTrainerExpMultiplier:
		return g.TrainerExpMultiplier
	case constants.ConfigBSplitExp:
		return g.SplitExp
	case constants.ConfigBScaledExp:
		return g.ScaledExp
	case constants.ConfigBUnevolvedExpMultiplier:
		return g.UnevolvedExpMultiplier
	case constants.ConfigBLevelUpNotification:
		return g.LevelUpNotification
	case constants.ConfigBBadgeBoost:
		return g.BadgeBoost
	case constants.ConfigBFriendshipBoost:
		return g.FriendshipBoost
	case constants.ConfigBMaxLevelEVGains:
		return g.MaxLevelEVGains
	case constants.ConfigBRecalculateStats:
		return g.RecalculateStats
	case constants.ConfigBBurnDamage:
		return g.BurnDamage
	case constants.ConfigBBurnFacadeDmg:
		return g.BurnFacadeDmg
	case constants.ConfigBBindingDamage:
		return g.BindingDamage
	case constants.ConfigBPsywaveDmg:
		return g.PsywaveDmg
	case constants.ConfigBPaybackSwitchBoost:
		return g.PaybackSwitchBoost
	case constants.ConfigBHiddenPowerDmg:
		return g.HiddenPowerDmg
	case constants.ConfigBRoughSkinDmg:
		return g.RoughSkinDmg
	case constants.ConfigBKnockOffDmg:
		return g.KnockOffDmg
	case constants.ConfigBSportDmgReduction:
		return g.SportDmgReduction
	case constants.ConfigBExplosionDefense:
		return g.ExplosionDefense
	case constants.ConfigBParentalBondDmg:
		return g.ParentalBondDmg
	case constants.ConfigBMultipleTargetsDmg:
		return g.MultipleTargetsDmg
	case constants.ConfigBGhostsEscape:
		return g.GhostsEscape
	case constants.ConfigBParalyzeElectric:
		return g.ParalyzeElectric
	case constants.ConfigBPowderGrass:
		return g.PowderGrass
	case constants.ConfigBPowderOvercoat:
		return g.PowderOvercoat
	case constants.ConfigBUpdatedTypeMatchups:
		return g.UpdatedTypeMatchups
	case constants.ConfigBPranksterDarkTypes:
		return g.PranksterDarkTypes
	case constants.ConfigBSheerColdImmunity:
		return g.SheerColdImmunity
	case constants.ConfigBRoostPureFlying:
		return g.RoostPureFlying
	case constants.ConfigBStatusTypeImmunity:
		return g.StatusTypeImmunity
	case constants.ConfigBHiddenPowerCounter:
		return g.HiddenPowerCounter
	case constants.ConfigBBindingTurns:
		return g.BindingTurns
	case constants.ConfigBUproarTurns:
		return g.UproarTurns
	case constants.ConfigBUproarIgnoreSoundproof:
		return g.UproarIgnoreSoundproof
	case constants.ConfigBDisableTurns:
		return g.DisableTurns
	case constants.ConfigBTailwindTurns:
		return g.TailwindTurns
	case constants.ConfigBSleepTurns:
		return g.SleepTurns
	case constants.ConfigBTauntTurns:
		return g.TauntTurns
	case constants.ConfigBSportTurns:
		return g.SportTurns
	case constants.ConfigBMegaEvoTurnOrder:
		return g.MegaEvoTurnOrder
	case constants.ConfigBRecalcTurnAfterActions:
		return g.RecalcTurnAfterActions
	case constants.ConfigBFaintSwitchIn:
		return g.FaintSwitchIn
	case constants.ConfigBUpdatedMoveData:
		return g.UpdatedMoveData
	case constants.ConfigBUpdatedMoveTypes:
		return g.UpdatedMoveTypes
	case constants.ConfigBUpdatedMoveFlags:
		return g.UpdatedMoveFlags
	case constants.ConfigBPhysicalSpecialSplit:
		return g.PhysicalSpecialSplit
	case constants.ConfigBRecoilIfMissDmg:
		return g.RecoilIfMissDmg
	case constants.ConfigBKlutzFlingInteraction:
		return g.KlutzFlingInteraction
	case constants.ConfigBUpdatedConversion:
		return g.UpdatedConversion
	case constants.ConfigBUpdatedConversion2:
		return g.UpdatedConversion2
	case constants.ConfigBPPReducedBySpite:
		return g.PPReducedBySpite
	case constants.ConfigBExtrapolatedMoveFlags:
		return g.ExtrapolatedMoveFlags
	case constants.ConfigBModernTrickChoiceLock:
		return g.ModernTrickChoiceLock
	case constants.ConfigBUpdatedAbilityData:
		return g.UpdatedAbilityData
	case constants.ConfigBToxicNeverMiss:
		return g.ToxicNeverMiss
	case constants.ConfigBMinimizeDmgAcc:
		return g.MinimizeDmgAcc
	case constants.ConfigBBlizzardHail:
		return g.BlizzardHail
	case constants.ConfigBSheerColdAcc:
		return g.SheerColdAcc
	case constants.ConfigBFellStingerStatRaise:
		return g.FellStingerStatRaise
	case constants.ConfigBKingsShieldLowerAtk:
		return g.KingsShieldLowerAtk
	case constants.ConfigBSpeedBuffingRapidSpin:
		return g.SpeedBuffingRapidSpin
	case constants.ConfigBChargeSpDefRaise:
		return g.ChargeSpDefRaise
	case constants.ConfigBMinimizeEvasion:
		return g.MinimizeEvasion
	case constants.ConfigBGrowthStatRaise:
		return g.GrowthStatRaise
	case constants.ConfigBFocusEnergyCritRatio:
		return g.FocusEnergyCritRatio
	case constants.ConfigBPsychUpCritRatio:
		return g.PsychUpCritRatio
	case constants.ConfigBIncinerateGems:
		return g.IncinerateGems
	case constants.ConfigBCanSpiteFail:
		return g.CanSpiteFail
	case constants.ConfigBCrashIfTargetImmune:
		return g.CrashIfTargetImmune
	case constants.ConfigBMementoFail:
		return g.MementoFail
	case constants.ConfigBPartingShotSwitch:
		return g.PartingShotSwitch
	case constants.ConfigBBatonPassTrapping:
		return g.BatonPassTrapping
	case constants.ConfigBGlareGhost:
		return g.GlareGhost
	case constants.ConfigBSkillSwap:
		return g.SkillSwap
	case constants.ConfigBBrickBreak:
		return g.BrickBreak
	case constants.ConfigBWishHPSource:
		return g.WishHPSource
	case constants.ConfigBRampageCancelling:
		return g.RampageCancelling
	case constants.ConfigBHealBlocking:
		return g.HealBlocking
	case constants.ConfigBRootedGrounding:
		return g.RootedGrounding
	case constants.ConfigBMetronomeMoves:
		return g.MetronomeMoves
	case constants.ConfigBTeleportBehavior:
		return g.TeleportBehavior
	case constants.ConfigBBeatUp:
		return g.BeatUp
	case constants.ConfigBDarkVoidFail:
		return g.DarkVoidFail
	case constants.ConfigBHitThaw:
		return g.HitThaw
	case constants.ConfigBHealingWishSwitch:
		return g.HealingWishSwitch
	case constants.ConfigBDefogEffectClearing:
		return g.DefogEffectClearing
	case constants.ConfigBStockpileRaisesDefs:
		return g.StockpileRaisesDefs
	case constants.ConfigBTransformSemiInvFail:
		return g.TransformSemiInvFail
	case constants.ConfigBTransformTargetFail:
		return g.TransformTargetFail
	case constants.ConfigBTransformUserFail:
		return g.TransformUserFail
	case constants.ConfigBTransformSubstituteFail:
		return g.TransformSubstituteFail
	case constants.ConfigBTransformShiny:
		return g.TransformShiny
	case constants.ConfigBTransformFormChanges:
		return g.TransformFormChanges
	case constants.ConfigBWideGuard:
		return g.WideGuard
	case constants.ConfigBQuickGuard:
		return g.QuickGuard
	case constants.ConfigBImprison:
		return g.Imprison
	case constants.ConfigBTauntMeFirst:
		return g.TauntMeFirst
	case constants.ConfigBAllySwitchFailChance:
		return g.AllySwitchFailChance
	case constants.ConfigBSketchBans:
		return g.SketchBans
	case constants.ConfigBKnockOffRemoval:
		return g.KnockOffRemoval
	case constants.ConfigBHealBellSoundproof:
		return g.HealBellSoundproof
	case constants.ConfigBCharge:
		return g.Charge
	case constants.ConfigBPowderStatusHeavyRain:
		return g.PowderStatusHeavyRain
	case constants.ConfigBAfterYouTurnOrder:
		return g.AfterYouTurnOrder
	case constants.ConfigBQuashTurnOrder:
		return g.QuashTurnOrder
	case constants.ConfigBDestinyBondFail:
		return g.DestinyBondFail
	case constants.ConfigBForesightFail:
		return g.ForesightFail
	case constants.ConfigBMiracleEyeFail:
		return g.MiracleEyeFail
	case constants.ConfigBPursuitTarget:
		return g.PursuitTarget
	case constants.ConfigBSkipRecharge:
		return g.SkipRecharge
	case constants.ConfigBEncoreTarget:
		return g.EncoreTarget
	case constants.ConfigBTimeOfDayHealingMoves:
		return g.TimeOfDayHealingMoves
	case constants.ConfigBDreamEaterLiquidOoze:
		return g.DreamEaterLiquidOoze
	case constants.ConfigBFocusPunchFailure:
		return g.FocusPunchFailure
	case constants.ConfigBRageBuilds:
		return g.RageBuilds
	case constants.ConfigBCheckUserFailure:
		return g.CheckUserFailure
	case constants.ConfigBAbsorbMessage:
		return g.AbsorbMessage
	case constants.ConfigBGaleWings:
		return g.GaleWings
	case constants.ConfigBStanceChangeFail:
		return g.StanceChangeFail
	case constants.ConfigBShadowTagEscape:
		return g.ShadowTagEscape
	case constants.ConfigBMoodyAccEvasion:
		return g.MoodyAccEvasion
	case constants.ConfigBFlashFireFrozen:
		return g.FlashFireFrozen
	case constants.ConfigBSynchronizeToxic:
		return g.SynchronizeToxic
	case constants.ConfigBUpdatedIntimidate:
		return g.UpdatedIntimidate
	case constants.ConfigBObliviousTaunt:
		return g.ObliviousTaunt
	case constants.ConfigBSturdy:
		return g.Sturdy
	case constants.ConfigBPlusMinusInteraction:
		return g.PlusMinusInteraction
	case constants.ConfigBWeatherForms:
		return g.WeatherForms
	case constants.ConfigBSymbiosisGems:
		return g.SymbiosisGems
	case constants.ConfigBRedirectAbilityImmunity:
		return g.RedirectAbilityImmunity
	case constants.ConfigBRedirectAbilityAllies:
		return g.RedirectAbilityAllies
	case constants.ConfigBLeafGuardPreventsRest:
		return g.LeafGuardPreventsRest
	case constants.ConfigBTransistorBoost:
		return g.TransistorBoost
	case constants.ConfigBIlluminateEffect:
		return g.IlluminateEffect
	case constants.ConfigBWeakArmorSpeed:
		return g.WeakArmorSpeed
	case constants.ConfigBProteanLibero:
		return g.ProteanLibero
	case constants.ConfigBIntrepidSword:
		return g.IntrepidSword
	case constants.ConfigBDauntlessShield:
		return g.DauntlessShield
	case constants.ConfigBDisguiseHPLoss:
		return g.DisguiseHPLoss
	case constants.ConfigBAbilityTriggerChance:
		return g.AbilityTriggerChance
	case constants.ConfigBPickupWild:
		return g.PickupWild
	case constants.ConfigBMagicGuard:
		return g.MagicGuard
	case constants.ConfigBBattleBond:
		return g.BattleBond
	case constants.ConfigBAteMultiplier:
		return g.AteMultiplier
	case constants.ConfigBDefiantStickyWeb:
		return g.DefiantStickyWeb
	case constants.ConfigBInfiltratorSubstitute:
		return g.InfiltratorSubstitute
	case constants.ConfigBConfuseBerriesHeal:
		return g.ConfuseBerriesHeal
	case constants.ConfigBXItemsBuff:
		return g.XItemsBuff
	case constants.ConfigBMentalHerb:
		return g.MentalHerb
	case constants.ConfigBTrainersKnockOffItems:
		return g.TrainersKnockOffItems
	case constants.ConfigBReturnStolenNPCItems:
		return g.ReturnStolenNPCItems
	case constants.ConfigBStealWildItems:
		return g.StealWildItems
	case constants.ConfigBRestoreHeldBattleItems:
		return g.RestoreHeldBattleItems
	case constants.ConfigBSoulDewBoost:
		return g.SoulDewBoost
	case constants.ConfigBNetBallModifier:
		return g.NetBallModifier
	case constants.ConfigBDiveBallModifier:
		return g.DiveBallModifier
	case constants.ConfigBNestBallModifier:
		return g.NestBallModifier
	case constants.ConfigBRepeatBallModifier:
		return g.RepeatBallModifier
	case constants.ConfigBTimerBallModifier:
		return g.TimerBallModifier
	case constants.ConfigBDuskBallModifier:
		return g.DuskBallModifier
	case constants.ConfigBQuickBallModifier:
		return g.QuickBallModifier
	case constants.ConfigBLureBallModifier:
		return g.LureBallModifier
	case constants.ConfigBHeavyBallModifier:
		return g.HeavyBallModifier
	case constants.ConfigBDreamBallModifier:
		return g.DreamBallModifier
	case constants.ConfigBSportBallModifier:
		return g.SportBallModifier
	case constants.ConfigBSafariBallModifier:
		return g.SafariBallModifier
	case constants.ConfigBFriendBallModifier:
		return g.FriendBallModifier
	case constants.ConfigBSereneGraceBoost:
		return g.SereneGraceBoost
	case constants.ConfigBIronBall:
		return g.IronBall
	case constants.ConfigBAbilityWeather:
		return g.AbilityWeather
	case constants.ConfigBSandstormSpDefBoost:
		return g.SandstormSpDefBoost
	case constants.ConfigBOverworldFog:
		return g.OverworldFog
	case constants.ConfigBOverworldSnow:
		return g.OverworldSnow
	case constants.ConfigBSnowWarning:
		return g.SnowWarning
	case constants.ConfigBPreferredIceWeather:
		return g.PreferredIceWeather
	case constants.ConfigBTerrainTypeBoost:
		return g.TerrainTypeBoost
	case constants.ConfigBSecretPowerEffect:
		return g.SecretPowerEffect
	case constants.ConfigBSecretPowerAnimation:
		return g.SecretPowerAnimation
	case constants.ConfigBNaturePowerMoves:
		return g.NaturePowerMoves
	case constants.ConfigBCamouflageTypes:
		return g.CamouflageTypes
	case constants.ConfigBSemiInvulnerableCatch:
		return g.SemiInvulnerableCatch
	case constants.ConfigBIncapacitatedCatchBonus:
		return g.IncapacitatedCatchBonus
	case constants.ConfigBLowLevelCatchBonus:
		return g.LowLevelCatchBonus
	case constants.ConfigBMissingBadgeCatchMalus:
		return g.MissingBadgeCatchMalus
	case constants.ConfigBCriticalCaptureIfOwned:
		return g.CriticalCaptureIfOwned
	case constants.ConfigBWildNaturalEnemies:
		return g.WildNaturalEnemies
	case constants.ConfigBAffectionMechanics:
		return g.AffectionMechanics
	case constants.ConfigBObedienceMechanics:
		return g.ObedienceMechanics
	case constants.ConfigBUseFrostbite:
		return g.UseFrostbite
	case constants.ConfigBSandstormSolarBeam:
		return g.SandstormSolarBeam
	case constants.ConfigBCounterMirrorCoatAlly:
		return g.CounterMirrorCoatAlly
	case constants.ConfigBCounterTryHitPartner:
		return g.CounterTryHitPartner
	case constants.ConfigPokerusEnabled:
		return g.PokerusEnabled
	case constants.ConfigPokerusSpreadAdjacency:
		return g.PokerusSpreadAdjacency
	case constants.ConfigPokerusSpreadDaysLeft:
		return g.PokerusSpreadDaysLeft
	case constants.ConfigPokerusInfectAgain:
		return g.PokerusInfectAgain
	case constants.ConfigPokerusInfectEgg:
		return g.PokerusInfectEgg
	case constants.ConfigPokerusHerdImmunity:
		return g.PokerusHerdImmunity
	case constants.ConfigPokerusWeakVariant:
		return g.PokerusWeakVariant
	default:
		return 0
	}
}

// GetClampedValue acota newValue al máximo permitido para configTag según PBH.
// Devuelve 0 si configTag es inválido.
func GetClampedValue(configTag constants.ConfigTag, newValue uint32) uint32 {
	switch configTag {
	case constants.ConfigBCritChance, constants.ConfigBCritMultiplier, constants.ConfigBParalysisSpeed, constants.ConfigBConfusionSelfDmgChance,
		constants.ConfigBMultiHitChance, constants.ConfigBWhiteoutMoney, constants.ConfigBLightBallAttackBoost, constants.ConfigBExpCatch,
		constants.ConfigBTrainerExpMultiplier, constants.ConfigBSplitExp, constants.ConfigBScaledExp, constants.ConfigBUnevolvedExpMultiplier,
		constants.ConfigBLevelUpNotification, constants.ConfigBBadgeBoost, constants.ConfigBFriendshipBoost, constants.ConfigBMaxLevelEVGains,
		constants.ConfigBRecalculateStats, constants.ConfigBBurnDamage, constants.ConfigBBurnFacadeDmg, constants.ConfigBBindingDamage,
		constants.ConfigBPsywaveDmg, constants.ConfigBPaybackSwitchBoost, constants.ConfigBHiddenPowerDmg, constants.ConfigBRoughSkinDmg,
		constants.ConfigBKnockOffDmg, constants.ConfigBSportDmgReduction, constants.ConfigBExplosionDefense, constants.ConfigBParentalBondDmg,
		constants.ConfigBMultipleTargetsDmg, constants.ConfigBGhostsEscape, constants.ConfigBParalyzeElectric, constants.ConfigBPowderGrass,
		constants.ConfigBPowderOvercoat, constants.ConfigBUpdatedTypeMatchups, constants.ConfigBPranksterDarkTypes, constants.ConfigBSheerColdImmunity,
		constants.ConfigBRoostPureFlying, constants.ConfigBStatusTypeImmunity, constants.ConfigBHiddenPowerCounter, constants.ConfigBBindingTurns,
		constants.ConfigBUproarTurns, constants.ConfigBUproarIgnoreSoundproof, constants.ConfigBDisableTurns, constants.ConfigBTailwindTurns,
		constants.ConfigBSleepTurns, constants.ConfigBTauntTurns, constants.ConfigBSportTurns, constants.ConfigBMegaEvoTurnOrder,
		constants.ConfigBRecalcTurnAfterActions, constants.ConfigBFaintSwitchIn, constants.ConfigBUpdatedMoveData, constants.ConfigBUpdatedMoveTypes,
		constants.ConfigBUpdatedMoveFlags, constants.ConfigBPhysicalSpecialSplit, constants.ConfigBRecoilIfMissDmg, constants.ConfigBKlutzFlingInteraction,
		constants.ConfigBUpdatedConversion, constants.ConfigBUpdatedConversion2, constants.ConfigBPPReducedBySpite, constants.ConfigBExtrapolatedMoveFlags,
		constants.ConfigBModernTrickChoiceLock, constants.ConfigBUpdatedAbilityData, constants.ConfigBToxicNeverMiss, constants.ConfigBMinimizeDmgAcc,
		constants.ConfigBBlizzardHail, constants.ConfigBSheerColdAcc, constants.ConfigBFellStingerStatRaise, constants.ConfigBKingsShieldLowerAtk,
		constants.ConfigBSpeedBuffingRapidSpin, constants.ConfigBChargeSpDefRaise, constants.ConfigBMinimizeEvasion, constants.ConfigBGrowthStatRaise,
		constants.ConfigBFocusEnergyCritRatio, constants.ConfigBPsychUpCritRatio, constants.ConfigBIncinerateGems, constants.ConfigBCanSpiteFail,
		constants.ConfigBCrashIfTargetImmune, constants.ConfigBMementoFail, constants.ConfigBPartingShotSwitch, constants.ConfigBBatonPassTrapping,
		constants.ConfigBGlareGhost, constants.ConfigBSkillSwap, constants.ConfigBBrickBreak, constants.ConfigBWishHPSource,
		constants.ConfigBRampageCancelling, constants.ConfigBHealBlocking, constants.ConfigBRootedGrounding, constants.ConfigBMetronomeMoves,
		constants.ConfigBTeleportBehavior, constants.ConfigBBeatUp, constants.ConfigBDarkVoidFail, constants.ConfigBHitThaw,
		constants.ConfigBHealingWishSwitch, constants.ConfigBDefogEffectClearing, constants.ConfigBStockpileRaisesDefs, constants.ConfigBTransformSemiInvFail,
		constants.ConfigBTransformTargetFail, constants.ConfigBTransformUserFail, constants.ConfigBTransformSubstituteFail, constants.ConfigBTransformShiny,
		constants.ConfigBTransformFormChanges, constants.ConfigBWideGuard, constants.ConfigBQuickGuard, constants.ConfigBImprison,
		constants.ConfigBTauntMeFirst, constants.ConfigBAllySwitchFailChance, constants.ConfigBSketchBans, constants.ConfigBKnockOffRemoval,
		constants.ConfigBHealBellSoundproof, constants.ConfigBCharge, constants.ConfigBPowderStatusHeavyRain, constants.ConfigBAfterYouTurnOrder,
		constants.ConfigBQuashTurnOrder, constants.ConfigBDestinyBondFail, constants.ConfigBForesightFail, constants.ConfigBMiracleEyeFail,
		constants.ConfigBPursuitTarget, constants.ConfigBSkipRecharge, constants.ConfigBEncoreTarget, constants.ConfigBTimeOfDayHealingMoves,
		constants.ConfigBDreamEaterLiquidOoze, constants.ConfigBFocusPunchFailure, constants.ConfigBRageBuilds, constants.ConfigBCheckUserFailure,
		constants.ConfigBAbsorbMessage, constants.ConfigBGaleWings, constants.ConfigBStanceChangeFail, constants.ConfigBShadowTagEscape,
		constants.ConfigBMoodyAccEvasion, constants.ConfigBFlashFireFrozen, constants.ConfigBSynchronizeToxic, constants.ConfigBUpdatedIntimidate,
		constants.ConfigBObliviousTaunt, constants.ConfigBSturdy, constants.ConfigBPlusMinusInteraction, constants.ConfigBWeatherForms,
		constants.ConfigBSymbiosisGems, constants.ConfigBRedirectAbilityImmunity, constants.ConfigBRedirectAbilityAllies, constants.ConfigBLeafGuardPreventsRest,
		constants.ConfigBTransistorBoost, constants.ConfigBIlluminateEffect, constants.ConfigBWeakArmorSpeed, constants.ConfigBProteanLibero,
		constants.ConfigBIntrepidSword, constants.ConfigBDauntlessShield, constants.ConfigBDisguiseHPLoss, constants.ConfigBAbilityTriggerChance,
		constants.ConfigBPickupWild, constants.ConfigBMagicGuard, constants.ConfigBBattleBond, constants.ConfigBAteMultiplier,
		constants.ConfigBDefiantStickyWeb, constants.ConfigBInfiltratorSubstitute, constants.ConfigBConfuseBerriesHeal, constants.ConfigBXItemsBuff,
		constants.ConfigBMentalHerb, constants.ConfigBTrainersKnockOffItems, constants.ConfigBReturnStolenNPCItems, constants.ConfigBStealWildItems,
		constants.ConfigBRestoreHeldBattleItems, constants.ConfigBSoulDewBoost, constants.ConfigBNetBallModifier, constants.ConfigBDiveBallModifier,
		constants.ConfigBNestBallModifier, constants.ConfigBRepeatBallModifier, constants.ConfigBTimerBallModifier, constants.ConfigBDuskBallModifier,
		constants.ConfigBQuickBallModifier, constants.ConfigBLureBallModifier, constants.ConfigBHeavyBallModifier, constants.ConfigBDreamBallModifier,
		constants.ConfigBSportBallModifier, constants.ConfigBSafariBallModifier, constants.ConfigBFriendBallModifier, constants.ConfigBSereneGraceBoost,
		constants.ConfigBIronBall, constants.ConfigBAbilityWeather, constants.ConfigBSandstormSpDefBoost, constants.ConfigBOverworldFog,
		constants.ConfigBOverworldSnow, constants.ConfigBSnowWarning, constants.ConfigBTerrainTypeBoost, constants.ConfigBSecretPowerEffect,
		constants.ConfigBSecretPowerAnimation, constants.ConfigBNaturePowerMoves, constants.ConfigBCamouflageTypes, constants.ConfigBSemiInvulnerableCatch,
		constants.ConfigBIncapacitatedCatchBonus, constants.ConfigBLowLevelCatchBonus, constants.ConfigBMissingBadgeCatchMalus, constants.ConfigBCriticalCaptureIfOwned,
		constants.ConfigBObedienceMechanics, constants.ConfigBUseFrostbite, constants.ConfigBSandstormSolarBeam, constants.ConfigBCounterMirrorCoatAlly,
		constants.ConfigBCounterTryHitPartner, constants.ConfigPokerusSpreadAdjacency, constants.ConfigPokerusSpreadDaysLeft, constants.ConfigPokerusInfectAgain:
		return min(uint32(constants.GenCount - 1), newValue)
	case constants.ConfigBPreferredIceWeather:
		return min(uint32(IceWeatherSnow), newValue)
	case constants.ConfigBWildNaturalEnemies, constants.ConfigBAffectionMechanics, constants.ConfigPokerusEnabled, constants.ConfigPokerusInfectEgg,
		constants.ConfigPokerusHerdImmunity, constants.ConfigPokerusWeakVariant:
		return min(1, newValue)
	default:
		return 0
	}
}

// SetConfig asigna value (acotado mediante GetClampedValue) al campo correspondiente.
// No hace nada si g es nil o si configTag es inválido.
func (g *GenChanges) SetConfig(configTag constants.ConfigTag, value uint32) {
	if g == nil {
		return
	}
	clampedValue := GetClampedValue(configTag, value)
	switch configTag {
	case constants.ConfigBCritChance:
		g.CritChance = clampedValue
	case constants.ConfigBCritMultiplier:
		g.CritMultiplier = clampedValue
	case constants.ConfigBParalysisSpeed:
		g.ParalysisSpeed = clampedValue
	case constants.ConfigBConfusionSelfDmgChance:
		g.ConfusionSelfDmgChance = clampedValue
	case constants.ConfigBMultiHitChance:
		g.MultiHitChance = clampedValue
	case constants.ConfigBWhiteoutMoney:
		g.WhiteoutMoney = clampedValue
	case constants.ConfigBLightBallAttackBoost:
		g.LightBallAttackBoost = clampedValue
	case constants.ConfigBExpCatch:
		g.ExpCatch = clampedValue
	case constants.ConfigBTrainerExpMultiplier:
		g.TrainerExpMultiplier = clampedValue
	case constants.ConfigBSplitExp:
		g.SplitExp = clampedValue
	case constants.ConfigBScaledExp:
		g.ScaledExp = clampedValue
	case constants.ConfigBUnevolvedExpMultiplier:
		g.UnevolvedExpMultiplier = clampedValue
	case constants.ConfigBLevelUpNotification:
		g.LevelUpNotification = clampedValue
	case constants.ConfigBBadgeBoost:
		g.BadgeBoost = clampedValue
	case constants.ConfigBFriendshipBoost:
		g.FriendshipBoost = clampedValue
	case constants.ConfigBMaxLevelEVGains:
		g.MaxLevelEVGains = clampedValue
	case constants.ConfigBRecalculateStats:
		g.RecalculateStats = clampedValue
	case constants.ConfigBBurnDamage:
		g.BurnDamage = clampedValue
	case constants.ConfigBBurnFacadeDmg:
		g.BurnFacadeDmg = clampedValue
	case constants.ConfigBBindingDamage:
		g.BindingDamage = clampedValue
	case constants.ConfigBPsywaveDmg:
		g.PsywaveDmg = clampedValue
	case constants.ConfigBPaybackSwitchBoost:
		g.PaybackSwitchBoost = clampedValue
	case constants.ConfigBHiddenPowerDmg:
		g.HiddenPowerDmg = clampedValue
	case constants.ConfigBRoughSkinDmg:
		g.RoughSkinDmg = clampedValue
	case constants.ConfigBKnockOffDmg:
		g.KnockOffDmg = clampedValue
	case constants.ConfigBSportDmgReduction:
		g.SportDmgReduction = clampedValue
	case constants.ConfigBExplosionDefense:
		g.ExplosionDefense = clampedValue
	case constants.ConfigBParentalBondDmg:
		g.ParentalBondDmg = clampedValue
	case constants.ConfigBMultipleTargetsDmg:
		g.MultipleTargetsDmg = clampedValue
	case constants.ConfigBGhostsEscape:
		g.GhostsEscape = clampedValue
	case constants.ConfigBParalyzeElectric:
		g.ParalyzeElectric = clampedValue
	case constants.ConfigBPowderGrass:
		g.PowderGrass = clampedValue
	case constants.ConfigBPowderOvercoat:
		g.PowderOvercoat = clampedValue
	case constants.ConfigBUpdatedTypeMatchups:
		g.UpdatedTypeMatchups = clampedValue
	case constants.ConfigBPranksterDarkTypes:
		g.PranksterDarkTypes = clampedValue
	case constants.ConfigBSheerColdImmunity:
		g.SheerColdImmunity = clampedValue
	case constants.ConfigBRoostPureFlying:
		g.RoostPureFlying = clampedValue
	case constants.ConfigBStatusTypeImmunity:
		g.StatusTypeImmunity = clampedValue
	case constants.ConfigBHiddenPowerCounter:
		g.HiddenPowerCounter = clampedValue
	case constants.ConfigBBindingTurns:
		g.BindingTurns = clampedValue
	case constants.ConfigBUproarTurns:
		g.UproarTurns = clampedValue
	case constants.ConfigBUproarIgnoreSoundproof:
		g.UproarIgnoreSoundproof = clampedValue
	case constants.ConfigBDisableTurns:
		g.DisableTurns = clampedValue
	case constants.ConfigBTailwindTurns:
		g.TailwindTurns = clampedValue
	case constants.ConfigBSleepTurns:
		g.SleepTurns = clampedValue
	case constants.ConfigBTauntTurns:
		g.TauntTurns = clampedValue
	case constants.ConfigBSportTurns:
		g.SportTurns = clampedValue
	case constants.ConfigBMegaEvoTurnOrder:
		g.MegaEvoTurnOrder = clampedValue
	case constants.ConfigBRecalcTurnAfterActions:
		g.RecalcTurnAfterActions = clampedValue
	case constants.ConfigBFaintSwitchIn:
		g.FaintSwitchIn = clampedValue
	case constants.ConfigBUpdatedMoveData:
		g.UpdatedMoveData = clampedValue
	case constants.ConfigBUpdatedMoveTypes:
		g.UpdatedMoveTypes = clampedValue
	case constants.ConfigBUpdatedMoveFlags:
		g.UpdatedMoveFlags = clampedValue
	case constants.ConfigBPhysicalSpecialSplit:
		g.PhysicalSpecialSplit = clampedValue
	case constants.ConfigBRecoilIfMissDmg:
		g.RecoilIfMissDmg = clampedValue
	case constants.ConfigBKlutzFlingInteraction:
		g.KlutzFlingInteraction = clampedValue
	case constants.ConfigBUpdatedConversion:
		g.UpdatedConversion = clampedValue
	case constants.ConfigBUpdatedConversion2:
		g.UpdatedConversion2 = clampedValue
	case constants.ConfigBPPReducedBySpite:
		g.PPReducedBySpite = clampedValue
	case constants.ConfigBExtrapolatedMoveFlags:
		g.ExtrapolatedMoveFlags = clampedValue
	case constants.ConfigBModernTrickChoiceLock:
		g.ModernTrickChoiceLock = clampedValue
	case constants.ConfigBUpdatedAbilityData:
		g.UpdatedAbilityData = clampedValue
	case constants.ConfigBToxicNeverMiss:
		g.ToxicNeverMiss = clampedValue
	case constants.ConfigBMinimizeDmgAcc:
		g.MinimizeDmgAcc = clampedValue
	case constants.ConfigBBlizzardHail:
		g.BlizzardHail = clampedValue
	case constants.ConfigBSheerColdAcc:
		g.SheerColdAcc = clampedValue
	case constants.ConfigBFellStingerStatRaise:
		g.FellStingerStatRaise = clampedValue
	case constants.ConfigBKingsShieldLowerAtk:
		g.KingsShieldLowerAtk = clampedValue
	case constants.ConfigBSpeedBuffingRapidSpin:
		g.SpeedBuffingRapidSpin = clampedValue
	case constants.ConfigBChargeSpDefRaise:
		g.ChargeSpDefRaise = clampedValue
	case constants.ConfigBMinimizeEvasion:
		g.MinimizeEvasion = clampedValue
	case constants.ConfigBGrowthStatRaise:
		g.GrowthStatRaise = clampedValue
	case constants.ConfigBFocusEnergyCritRatio:
		g.FocusEnergyCritRatio = clampedValue
	case constants.ConfigBPsychUpCritRatio:
		g.PsychUpCritRatio = clampedValue
	case constants.ConfigBIncinerateGems:
		g.IncinerateGems = clampedValue
	case constants.ConfigBCanSpiteFail:
		g.CanSpiteFail = clampedValue
	case constants.ConfigBCrashIfTargetImmune:
		g.CrashIfTargetImmune = clampedValue
	case constants.ConfigBMementoFail:
		g.MementoFail = clampedValue
	case constants.ConfigBPartingShotSwitch:
		g.PartingShotSwitch = clampedValue
	case constants.ConfigBBatonPassTrapping:
		g.BatonPassTrapping = clampedValue
	case constants.ConfigBGlareGhost:
		g.GlareGhost = clampedValue
	case constants.ConfigBSkillSwap:
		g.SkillSwap = clampedValue
	case constants.ConfigBBrickBreak:
		g.BrickBreak = clampedValue
	case constants.ConfigBWishHPSource:
		g.WishHPSource = clampedValue
	case constants.ConfigBRampageCancelling:
		g.RampageCancelling = clampedValue
	case constants.ConfigBHealBlocking:
		g.HealBlocking = clampedValue
	case constants.ConfigBRootedGrounding:
		g.RootedGrounding = clampedValue
	case constants.ConfigBMetronomeMoves:
		g.MetronomeMoves = clampedValue
	case constants.ConfigBTeleportBehavior:
		g.TeleportBehavior = clampedValue
	case constants.ConfigBBeatUp:
		g.BeatUp = clampedValue
	case constants.ConfigBDarkVoidFail:
		g.DarkVoidFail = clampedValue
	case constants.ConfigBHitThaw:
		g.HitThaw = clampedValue
	case constants.ConfigBHealingWishSwitch:
		g.HealingWishSwitch = clampedValue
	case constants.ConfigBDefogEffectClearing:
		g.DefogEffectClearing = clampedValue
	case constants.ConfigBStockpileRaisesDefs:
		g.StockpileRaisesDefs = clampedValue
	case constants.ConfigBTransformSemiInvFail:
		g.TransformSemiInvFail = clampedValue
	case constants.ConfigBTransformTargetFail:
		g.TransformTargetFail = clampedValue
	case constants.ConfigBTransformUserFail:
		g.TransformUserFail = clampedValue
	case constants.ConfigBTransformSubstituteFail:
		g.TransformSubstituteFail = clampedValue
	case constants.ConfigBTransformShiny:
		g.TransformShiny = clampedValue
	case constants.ConfigBTransformFormChanges:
		g.TransformFormChanges = clampedValue
	case constants.ConfigBWideGuard:
		g.WideGuard = clampedValue
	case constants.ConfigBQuickGuard:
		g.QuickGuard = clampedValue
	case constants.ConfigBImprison:
		g.Imprison = clampedValue
	case constants.ConfigBTauntMeFirst:
		g.TauntMeFirst = clampedValue
	case constants.ConfigBAllySwitchFailChance:
		g.AllySwitchFailChance = clampedValue
	case constants.ConfigBSketchBans:
		g.SketchBans = clampedValue
	case constants.ConfigBKnockOffRemoval:
		g.KnockOffRemoval = clampedValue
	case constants.ConfigBHealBellSoundproof:
		g.HealBellSoundproof = clampedValue
	case constants.ConfigBCharge:
		g.Charge = clampedValue
	case constants.ConfigBPowderStatusHeavyRain:
		g.PowderStatusHeavyRain = clampedValue
	case constants.ConfigBAfterYouTurnOrder:
		g.AfterYouTurnOrder = clampedValue
	case constants.ConfigBQuashTurnOrder:
		g.QuashTurnOrder = clampedValue
	case constants.ConfigBDestinyBondFail:
		g.DestinyBondFail = clampedValue
	case constants.ConfigBForesightFail:
		g.ForesightFail = clampedValue
	case constants.ConfigBMiracleEyeFail:
		g.MiracleEyeFail = clampedValue
	case constants.ConfigBPursuitTarget:
		g.PursuitTarget = clampedValue
	case constants.ConfigBSkipRecharge:
		g.SkipRecharge = clampedValue
	case constants.ConfigBEncoreTarget:
		g.EncoreTarget = clampedValue
	case constants.ConfigBTimeOfDayHealingMoves:
		g.TimeOfDayHealingMoves = clampedValue
	case constants.ConfigBDreamEaterLiquidOoze:
		g.DreamEaterLiquidOoze = clampedValue
	case constants.ConfigBFocusPunchFailure:
		g.FocusPunchFailure = clampedValue
	case constants.ConfigBRageBuilds:
		g.RageBuilds = clampedValue
	case constants.ConfigBCheckUserFailure:
		g.CheckUserFailure = clampedValue
	case constants.ConfigBAbsorbMessage:
		g.AbsorbMessage = clampedValue
	case constants.ConfigBGaleWings:
		g.GaleWings = clampedValue
	case constants.ConfigBStanceChangeFail:
		g.StanceChangeFail = clampedValue
	case constants.ConfigBShadowTagEscape:
		g.ShadowTagEscape = clampedValue
	case constants.ConfigBMoodyAccEvasion:
		g.MoodyAccEvasion = clampedValue
	case constants.ConfigBFlashFireFrozen:
		g.FlashFireFrozen = clampedValue
	case constants.ConfigBSynchronizeToxic:
		g.SynchronizeToxic = clampedValue
	case constants.ConfigBUpdatedIntimidate:
		g.UpdatedIntimidate = clampedValue
	case constants.ConfigBObliviousTaunt:
		g.ObliviousTaunt = clampedValue
	case constants.ConfigBSturdy:
		g.Sturdy = clampedValue
	case constants.ConfigBPlusMinusInteraction:
		g.PlusMinusInteraction = clampedValue
	case constants.ConfigBWeatherForms:
		g.WeatherForms = clampedValue
	case constants.ConfigBSymbiosisGems:
		g.SymbiosisGems = clampedValue
	case constants.ConfigBRedirectAbilityImmunity:
		g.RedirectAbilityImmunity = clampedValue
	case constants.ConfigBRedirectAbilityAllies:
		g.RedirectAbilityAllies = clampedValue
	case constants.ConfigBLeafGuardPreventsRest:
		g.LeafGuardPreventsRest = clampedValue
	case constants.ConfigBTransistorBoost:
		g.TransistorBoost = clampedValue
	case constants.ConfigBIlluminateEffect:
		g.IlluminateEffect = clampedValue
	case constants.ConfigBWeakArmorSpeed:
		g.WeakArmorSpeed = clampedValue
	case constants.ConfigBProteanLibero:
		g.ProteanLibero = clampedValue
	case constants.ConfigBIntrepidSword:
		g.IntrepidSword = clampedValue
	case constants.ConfigBDauntlessShield:
		g.DauntlessShield = clampedValue
	case constants.ConfigBDisguiseHPLoss:
		g.DisguiseHPLoss = clampedValue
	case constants.ConfigBAbilityTriggerChance:
		g.AbilityTriggerChance = clampedValue
	case constants.ConfigBPickupWild:
		g.PickupWild = clampedValue
	case constants.ConfigBMagicGuard:
		g.MagicGuard = clampedValue
	case constants.ConfigBBattleBond:
		g.BattleBond = clampedValue
	case constants.ConfigBAteMultiplier:
		g.AteMultiplier = clampedValue
	case constants.ConfigBDefiantStickyWeb:
		g.DefiantStickyWeb = clampedValue
	case constants.ConfigBInfiltratorSubstitute:
		g.InfiltratorSubstitute = clampedValue
	case constants.ConfigBConfuseBerriesHeal:
		g.ConfuseBerriesHeal = clampedValue
	case constants.ConfigBXItemsBuff:
		g.XItemsBuff = clampedValue
	case constants.ConfigBMentalHerb:
		g.MentalHerb = clampedValue
	case constants.ConfigBTrainersKnockOffItems:
		g.TrainersKnockOffItems = clampedValue
	case constants.ConfigBReturnStolenNPCItems:
		g.ReturnStolenNPCItems = clampedValue
	case constants.ConfigBStealWildItems:
		g.StealWildItems = clampedValue
	case constants.ConfigBRestoreHeldBattleItems:
		g.RestoreHeldBattleItems = clampedValue
	case constants.ConfigBSoulDewBoost:
		g.SoulDewBoost = clampedValue
	case constants.ConfigBNetBallModifier:
		g.NetBallModifier = clampedValue
	case constants.ConfigBDiveBallModifier:
		g.DiveBallModifier = clampedValue
	case constants.ConfigBNestBallModifier:
		g.NestBallModifier = clampedValue
	case constants.ConfigBRepeatBallModifier:
		g.RepeatBallModifier = clampedValue
	case constants.ConfigBTimerBallModifier:
		g.TimerBallModifier = clampedValue
	case constants.ConfigBDuskBallModifier:
		g.DuskBallModifier = clampedValue
	case constants.ConfigBQuickBallModifier:
		g.QuickBallModifier = clampedValue
	case constants.ConfigBLureBallModifier:
		g.LureBallModifier = clampedValue
	case constants.ConfigBHeavyBallModifier:
		g.HeavyBallModifier = clampedValue
	case constants.ConfigBDreamBallModifier:
		g.DreamBallModifier = clampedValue
	case constants.ConfigBSportBallModifier:
		g.SportBallModifier = clampedValue
	case constants.ConfigBSafariBallModifier:
		g.SafariBallModifier = clampedValue
	case constants.ConfigBFriendBallModifier:
		g.FriendBallModifier = clampedValue
	case constants.ConfigBSereneGraceBoost:
		g.SereneGraceBoost = clampedValue
	case constants.ConfigBIronBall:
		g.IronBall = clampedValue
	case constants.ConfigBAbilityWeather:
		g.AbilityWeather = clampedValue
	case constants.ConfigBSandstormSpDefBoost:
		g.SandstormSpDefBoost = clampedValue
	case constants.ConfigBOverworldFog:
		g.OverworldFog = clampedValue
	case constants.ConfigBOverworldSnow:
		g.OverworldSnow = clampedValue
	case constants.ConfigBSnowWarning:
		g.SnowWarning = clampedValue
	case constants.ConfigBPreferredIceWeather:
		g.PreferredIceWeather = clampedValue
	case constants.ConfigBTerrainTypeBoost:
		g.TerrainTypeBoost = clampedValue
	case constants.ConfigBSecretPowerEffect:
		g.SecretPowerEffect = clampedValue
	case constants.ConfigBSecretPowerAnimation:
		g.SecretPowerAnimation = clampedValue
	case constants.ConfigBNaturePowerMoves:
		g.NaturePowerMoves = clampedValue
	case constants.ConfigBCamouflageTypes:
		g.CamouflageTypes = clampedValue
	case constants.ConfigBSemiInvulnerableCatch:
		g.SemiInvulnerableCatch = clampedValue
	case constants.ConfigBIncapacitatedCatchBonus:
		g.IncapacitatedCatchBonus = clampedValue
	case constants.ConfigBLowLevelCatchBonus:
		g.LowLevelCatchBonus = clampedValue
	case constants.ConfigBMissingBadgeCatchMalus:
		g.MissingBadgeCatchMalus = clampedValue
	case constants.ConfigBCriticalCaptureIfOwned:
		g.CriticalCaptureIfOwned = clampedValue
	case constants.ConfigBWildNaturalEnemies:
		g.WildNaturalEnemies = clampedValue
	case constants.ConfigBAffectionMechanics:
		g.AffectionMechanics = clampedValue
	case constants.ConfigBObedienceMechanics:
		g.ObedienceMechanics = clampedValue
	case constants.ConfigBUseFrostbite:
		g.UseFrostbite = clampedValue
	case constants.ConfigBSandstormSolarBeam:
		g.SandstormSolarBeam = clampedValue
	case constants.ConfigBCounterMirrorCoatAlly:
		g.CounterMirrorCoatAlly = clampedValue
	case constants.ConfigBCounterTryHitPartner:
		g.CounterTryHitPartner = clampedValue
	case constants.ConfigPokerusEnabled:
		g.PokerusEnabled = clampedValue
	case constants.ConfigPokerusSpreadAdjacency:
		g.PokerusSpreadAdjacency = clampedValue
	case constants.ConfigPokerusSpreadDaysLeft:
		g.PokerusSpreadDaysLeft = clampedValue
	case constants.ConfigPokerusInfectAgain:
		g.PokerusInfectAgain = clampedValue
	case constants.ConfigPokerusInfectEgg:
		g.PokerusInfectEgg = clampedValue
	case constants.ConfigPokerusHerdImmunity:
		g.PokerusHerdImmunity = clampedValue
	case constants.ConfigPokerusWeakVariant:
		g.PokerusWeakVariant = clampedValue
	}
}