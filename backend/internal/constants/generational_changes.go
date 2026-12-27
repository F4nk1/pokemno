// PBH Ref: include/constants/generational_changes.h
package constants

// ConfigTag identifica cada parámetro de cambio generacional (battle y pokemon).
// Expansión de BATTLE_CONFIG_DEFINITIONS y POKEMON_CONFIG_DEFINITIONS sin acoplar a [P02] config.
type ConfigTag uint16

const (
	// Battle config definitions
	// Calculation settings
	ConfigBCritChance ConfigTag = iota
	ConfigBCritMultiplier
	ConfigBParalysisSpeed
	ConfigBConfusionSelfDmgChance
	ConfigBMultiHitChance
	ConfigBWhiteoutMoney // TODO: use in tests
	ConfigBLightBallAttackBoost
	// Experience settings
	ConfigBExpCatch
	ConfigBTrainerExpMultiplier // TODO: use in tests
	ConfigBSplitExp // TODO: use in tests
	ConfigBScaledExp // TODO: use in tests
	ConfigBUnevolvedExpMultiplier // TODO: use in tests
	ConfigBLevelUpNotification // TODO: use in tests
	// Stat settings
	ConfigBBadgeBoost
	ConfigBFriendshipBoost // TODO: use in tests
	ConfigBMaxLevelEvGains // TODO: use in tests
	ConfigBRecalculateStats // TODO: use in tests
	// Damage settings
	ConfigBBurnDamage
	ConfigBBurnFacadeDmg
	ConfigBBindingDamage // TODO: use in tests
	ConfigBPsywaveDmg // TODO: use in tests
	ConfigBPaybackSwitchBoost // TODO: use in tests
	ConfigBHiddenPowerDmg // TODO: use in tests
	ConfigBRoughSkinDmg // TODO: use in tests
	ConfigBKnockOffDmg // TODO: use in tests
	ConfigBSportDmgReduction
	ConfigBExplosionDefense // TODO: use in tests
	ConfigBParentalBondDmg // TODO: use in tests
	ConfigBMultipleTargetsDmg // TODO: use in tests
	// Type settings
	ConfigBGhostsEscape // TODO: use in tests
	ConfigBParalyzeElectric
	ConfigBPowderGrass
	ConfigBPowderOvercoat
	ConfigBUpdatedTypeMatchups // TODO: use in tests
	ConfigBPranksterDarkTypes
	ConfigBSheerColdImmunity
	ConfigBRoostPureFlying // TODO: use in tests
	ConfigBStatusTypeImmunity // TODO: use in tests
	ConfigBHiddenPowerCounter
	// Turn settings
	ConfigBBindingTurns
	ConfigBUproarTurns // TODO: use in tests
	ConfigBUproarIgnoreSoundproof // TODO: use in tests
	ConfigBDisableTurns // TODO: use in tests
	ConfigBTailwindTurns
	ConfigBSleepTurns // TODO: use in tests
	ConfigBTauntTurns // TODO: use in tests
	ConfigBSportTurns // TODO: use in tests
	ConfigBMegaEvoTurnOrder
	ConfigBRecalcTurnAfterActions
	ConfigBFaintSwitchIn // TODO: use in tests
	// Move data settings
	ConfigBUpdatedMoveData // TODO: use in tests
	ConfigBUpdatedMoveTypes // TODO: use in tests
	ConfigBUpdatedMoveFlags // TODO: use in tests
	ConfigBPhysicalSpecialSplit // TODO: use in tests
	ConfigBRecoilIfMissDmg // TODO: use in tests
	ConfigBKlutzFlingInteraction
	ConfigBUpdatedConversion // TODO: use in tests
	ConfigBUpdatedConversion2
	ConfigBPPReducedBySpite // TODO: use in tests
	ConfigBExtrapolatedMoveFlags // TODO: use in tests
	ConfigBModernTrickChoiceLock
	// Ability data settings
	ConfigBUpdatedAbilityData // TODO: use in tests
	// Move accuracy settings
	ConfigBToxicNeverMiss
	ConfigBMinimizeDmgAcc // TODO: use in tests
	ConfigBBlizzardHail // TODO: use in tests
	ConfigBSheerColdAcc // TODO: use in tests
	// Move stat change settings
	ConfigBFellStingerStatRaise
	ConfigBKingsShieldLowerAtk // TODO: use in tests
	ConfigBSpeedBuffingRapidSpin // TODO: use in tests
	ConfigBChargeSpdefRaise // TODO: use in tests
	ConfigBMinimizeEvasion
	ConfigBGrowthStatRaise // TODO: use in tests
	ConfigBFocusEnergyCritRatio
	ConfigBPsychUpCritRatio
	// Other move settings
	ConfigBIncinerateGems // TODO: use in tests
	ConfigBCanSpiteFail // TODO: use in tests
	ConfigBCrashIfTargetImmune // TODO: use in tests
	ConfigBMementoFail // TODO: use in tests
	ConfigBPartingShotSwitch
	ConfigBBatonPassTrapping
	ConfigBGlareGhost // TODO: use in tests
	ConfigBSkillSwap // TODO: use in tests
	ConfigBBrickBreak // TODO: use in tests
	ConfigBWishHPSource
	ConfigBRampageCancelling // TODO: use in tests
	ConfigBHealBlocking // TODO: use in tests
	ConfigBRootedGrounding // TODO: use in tests
	ConfigBMetronomeMoves // TODO: use in tests
	ConfigBTeleportBehavior
	ConfigBBeatUp
	ConfigBDarkVoidFail // TODO: use in tests
	ConfigBHitThaw
	ConfigBHealingWishSwitch
	ConfigBDefogEffectClearing
	ConfigBStockpileRaisesDefs // TODO: use in tests
	ConfigBTransformSemiInvFail
	ConfigBTransformTargetFail
	ConfigBTransformUserFail
	ConfigBTransformSubstituteFail
	ConfigBTransformShiny // TODO: use in tests
	ConfigBTransformFormChanges
	ConfigBWideGuard
	ConfigBQuickGuard
	ConfigBImprison // TODO: use in tests
	ConfigBTauntMeFirst
	ConfigBAllySwitchFailChance
	ConfigBSketchBans // TODO: use in tests
	ConfigBKnockOffRemoval // TODO: use in tests
	ConfigBHealBellSoundproof
	ConfigBCharge // TODO: use in tests
	ConfigBPowderStatusHeavyRain
	ConfigBAfterYouTurnOrder
	ConfigBQuashTurnOrder // TODO: use in tests
	ConfigBDestinyBondFail
	ConfigBForesightFail
	ConfigBMiracleEyeFail
	ConfigBPursuitTarget // TODO: use in tests
	ConfigBSkipRecharge // TODO: use in tests
	ConfigBEncoreTarget
	ConfigBTimeOfDayHealingMoves
	ConfigBDreamEaterLiquidOoze
	ConfigBFocusPunchFailure
	ConfigBRageBuilds
	ConfigBCheckUserFailure
	ConfigBAbsorbMessage
	// Ability settings
	ConfigBGaleWings
	ConfigBStanceChangeFail // TODO: use in tests
	ConfigBShadowTagEscape // TODO: use in tests
	ConfigBMoodyAccEvasion
	ConfigBFlashFireFrozen // TODO: use in tests
	ConfigBSynchronizeToxic
	ConfigBUpdatedIntimidate
	ConfigBObliviousTaunt
	ConfigBSturdy
	ConfigBPlusMinusInteraction // TODO: use in tests
	ConfigBWeatherForms // TODO: use in tests
	ConfigBSymbiosisGems
	ConfigBRedirectAbilityImmunity
	ConfigBRedirectAbilityAllies // TODO: use in tests
	ConfigBLeafGuardPreventsRest
	ConfigBTransistorBoost
	ConfigBIlluminateEffect
	ConfigBWeakArmorSpeed
	ConfigBProteanLibero
	ConfigBIntrepidSword
	ConfigBDauntlessShield
	ConfigBDisguiseHPLoss
	ConfigBAbilityTriggerChance
	ConfigBPickupWild
	ConfigBMagicGuard // TODO: use in tests
	ConfigBBattleBond
	ConfigBAteMultiplier
	ConfigBDefiantStickyWeb
	ConfigBInfiltratorSubstitute
	// Item settings
	ConfigBConfuseBerriesHeal // TODO: use in tests
	ConfigBXItemsBuff // TODO: use in tests
	ConfigBMentalHerb // TODO: use in tests
	ConfigBTrainersKnockOffItems // TODO: use in tests
	ConfigBReturnStolenNPCItems // TODO: use in tests
	ConfigBStealWildItems
	ConfigBRestoreHeldBattleItems // TODO: use in tests
	ConfigBSoulDewBoost // TODO: use in tests
	ConfigBNetBallModifier // TODO: use in tests
	ConfigBDiveBallModifier // TODO: use in tests
	ConfigBNestBallModifier // TODO: use in tests
	ConfigBRepeatBallModifier // TODO: use in tests
	ConfigBTimerBallModifier // TODO: use in tests
	ConfigBDuskBallModifier // TODO: use in tests
	ConfigBQuickBallModifier // TODO: use in tests
	ConfigBLureBallModifier // TODO: use in tests
	ConfigBHeavyBallModifier // TODO: use in tests
	ConfigBDreamBallModifier // TODO: use in tests
	ConfigBSportBallModifier // TODO: use in tests
	ConfigBSafariBallModifier // TODO: use in tests
	ConfigBFriendBallModifier // TODO: use in tests
	ConfigBSereneGraceBoost // TODO: use in tests
	ConfigBIronBall
	// Weather settings
	ConfigBAbilityWeather
	ConfigBSandstormSpdefBoost
	ConfigBOverworldFog // TODO: use in tests
	ConfigBOverworldSnow // TODO: use in tests
	ConfigBSnowWarning
	ConfigBPreferredIceWeather // TODO: use in tests
	// Terrain settings
	ConfigBTerrainTypeBoost // TODO: use in tests
	ConfigBSecretPowerEffect // TODO: use in tests
	ConfigBSecretPowerAnimation // TODO: use in tests
	ConfigBNaturePowerMoves // TODO: use in tests
	ConfigBCamouflageTypes // TODO: use in tests
	// Catching settings
	ConfigBSemiInvulnerableCatch // TODO: use in tests
	ConfigBIncapacitatedCatchBonus
	ConfigBLowLevelCatchBonus
	ConfigBMissingBadgeCatchMalus
	ConfigBCriticalCaptureIfOwned
	// Other settings
	ConfigBWildNaturalEnemies // TODO: use in tests
	ConfigBAffectionMechanics // TODO: use in tests
	ConfigBObedienceMechanics // TODO: use in tests
	ConfigBUseFrostbite // TODO: use in tests
	ConfigBSandstormSolarBeam
	ConfigBCounterMirrorCoatAlly
	ConfigBCounterTryHitPartner

	// Pokemon config definitions
	ConfigPokerusEnabled
	ConfigPokerusSpreadAdjacency
	ConfigPokerusSpreadDaysLeft
	ConfigPokerusInfectAgain
	ConfigPokerusInfectEgg
	ConfigPokerusHerdImmunity
	ConfigPokerusWeakVariant

	ConfigCount
)