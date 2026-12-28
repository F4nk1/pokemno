// PBH Ref: include/config/battle.h
package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// NoBagSetting controla la restricción de uso de la mochila en batalla (B_VAR_NO_BAG_USE).
// Candidato a promoción a package constants si se referencia desde paquetes de reglas/scripts.
type NoBagSetting uint8

const (
	NoBagRestriction NoBagSetting = iota
	NoBagAgainstTrainer
	NoBagInBattle
)

// IceWeatherMode controla el comportamiento de Granizo/Nieve (B_PREFERRED_ICE_WEATHER).
// Candidato a promoción a package constants si se referencia desde paquetes de batalla.
type IceWeatherMode uint8

const (
	IceWeatherBoth IceWeatherMode = iota
	IceWeatherHail
	IceWeatherSnow
)

// BattleConfig agrupa todas las reglas de gameplay configurables de include/config/battle.h
// sin estado global mutable.
type BattleConfig struct {
	// Configuración de cálculos
	CritChance             constants.Gen // Probabilidades de golpe crítico (CalcCritChanceStage).
	CritMultiplier         constants.Gen // En Gen6+, x1.5 en lugar de x2.
	ParalysisSpeed         constants.Gen // En Gen7+, reduce Velocidad 50% en lugar de 75%.
	ConfusionSelfDmgChance constants.Gen // En Gen7+, 33.3% en lugar de 50%.
	MultiHitChance         constants.Gen // En Gen5+, porcentajes actualizados de golpes múltiples.
	WhiteoutMoney          constants.Gen // En Gen4+, pérdida de dinero basada en medallas.
	LightBallAttackBoost   constants.Gen // En Gen4+, Bola Luz duplica también Ataque físico.

	// Configuración de experiencia
	ExpCatch               constants.Gen // En Gen6+, otorga EXP al capturar.
	TrainerExpMultiplier   constants.Gen // En Gen7+, sin multiplicador x1.5 contra entrenadores.
	SplitExp               constants.Gen // En Gen6+, todos los participantes obtienen EXP completa.
	ScaledExp              constants.Gen // En Gen5 y Gen7+, EXP ponderada por diferencia de nivel.
	UnevolvedExpMultiplier constants.Gen // En Gen6+, multiplicador ~1.2 si puede evolucionar por EVO_LEVEL.
	LevelUpNotification    constants.Gen // En Gen9+, mensaje único al subir varios niveles.

	// Configuración de estadísticas
	BadgeBoost       constants.Gen // En Gen4+, las medallas ya no aumentan estadísticas.
	FriendshipBoost  bool          // Solo LGPE: hasta +10% en estadísticas (salvo HP) por amistad.
	MaxLevelEVGains  constants.Gen // En Gen5+, nivel 100 puede ganar EVs normalmente.
	RecalculateStats constants.Gen // En Gen5+, recalcula estadísticas al final de cada batalla.

	// Configuración de daño
	BurnDamage         constants.Gen // En Gen7+, 1/16 HP máx. en lugar de 1/8 (aplica también a Frostbite).
	BurnFacadeDmg      constants.Gen // En Gen6+, quemadura ya no reduce el ataque de Facade.
	BindingDamage      constants.Gen // En Gen6+, 1/8 HP máx. en lugar de 1/16 (1/6 y 1/8 con Binding Band).
	PsywaveDmg         constants.Gen // Fórmula de daño de Psywave.
	PaybackSwitchBoost constants.Gen // En Gen5+, ya no duplica si el oponente cambia.
	HiddenPowerDmg     constants.Gen // En Gen6+, poder base fijo de 60.
	RoughSkinDmg       constants.Gen // En Gen4+, 1/8 HP máx. en lugar de 1/16 (incluye Iron Barbs).
	KnockOffDmg        constants.Gen // En Gen6+, +50% daño al quitar objeto.
	SportDmgReduction  constants.Gen // En Gen5+, Water/Mud Sport reduce 67% en lugar de 50%.
	ExplosionDefense   constants.Gen // En Gen5+, Self-Destruct/Explosion no reducen a la mitad la Defensa.
	ParentalBondDmg    constants.Gen // En Gen7+, segundo golpe hace 25% en lugar de 50%.
	MultipleTargetsDmg constants.Gen // En Gen4+, daño multiobjetivo 75% en lugar de 50%.

	// Configuración de tipos
	GhostsEscape        constants.Gen // En Gen6+, Fantasmas inmunes a trampas y escapan de salvajes.
	ParalyzeElectric    constants.Gen // En Gen6+, Eléctricos inmunes a parálisis.
	PowderGrass         constants.Gen // En Gen6+, Planta inmunes a polvo y esporas.
	UpdatedTypeMatchups constants.Gen // Actualiza interacciones de tipos.
	PranksterDarkTypes  constants.Gen // En Gen7+, Prankster no afecta a Siniestro.
	SheerColdImmunity   constants.Gen // En Gen7+, Hielo inmunes a Sheer Cold.
	RoostPureFlying     constants.Gen // En Gen5+, Roost convierte Volador puro en Normal.
	StatusTypeImmunity  constants.Gen // En Gen1, inmunidad a estado secundario si comparte tipo.

	// Configuración de turnos
	BindingTurns           constants.Gen // En Gen5+, 4-5 turnos en lugar de 2-5 (7 y 5 con Grip Claw).
	UproarTurns            constants.Gen // En Gen5+, 3 turnos en lugar de 2-5.
	UproarIgnoreSoundproof constants.Gen // En Gen5+, Uproar ignora Soundproof.
	DisableTurns           constants.Gen // Turnos de Disable.
	TailwindTurns          constants.Gen // En Gen5+, 4 turnos en lugar de 3.
	SleepTurns             constants.Gen // En Gen5+, 1-3 turnos en lugar de 2-5.
	TauntTurns             constants.Gen // En Gen5+, 3 o 4 turnos según orden; Gen3=2, Gen4=3-5.
	SportTurns             constants.Gen // En Gen6+, Water/Mud Sport dura 5 turnos incluso al cambiar.
	MegaEvoTurnOrder       constants.Gen // En Gen7+, usa la Velocidad post-Mega Evolución.
	RecalcTurnAfterActions constants.Gen // En Gen8+, velocidad dinámica tras acciones.
	FaintSwitchIn          constants.Gen // En Gen4+, reemplazo por debilitamiento al final del turno.

	// Configuración de datos de movimientos
	UpdatedMoveData       constants.Gen // Actualiza poder, precisión, PP, efectos y objetivos.
	UpdatedMoveTypes      constants.Gen // Actualiza tipos de movimientos.
	UpdatedMoveFlags      constants.Gen // Actualiza flags de movimientos.
	PhysicalSpecialSplit  constants.Gen // En Gen3, la categoría depende del tipo.
	RecoilIfMissDmg       constants.Gen // En Gen5+, daño de choque fijo de 50% HP máx.
	KlutzFlingInteraction constants.Gen // En Gen5+, Klutz impide usar Fling.
	UpdatedConversion     constants.Gen // En Gen6+, cambia al tipo del primer movimiento.
	UpdatedConversion2    constants.Gen // En Gen5+, resiste el último ataque del objetivo.
	PPReducedBySpite      constants.Gen // En Gen4+, reduce 4 PP fijos en lugar de 2-5.
	ExtrapolatedMoveFlags bool          // Agrega flags extrapoladas a movimientos antiguos.
	HiddenPowerCounter    constants.Gen // Antes de Gen4, Counter/Mirror Coat tratan Hidden Power como físico.
	ModernTrickChoiceLock constants.Gen // En Gen5+, al intercambiar Choice por Choice permite elegir movimiento.
	ProtectFailureRate    constants.Gen // En Gen5+, factor 1/3 en lugar de 1/2.

	// Configuración de datos de habilidades
	UpdatedAbilityData constants.Gen // Actualiza flags de habilidades.

	// Configuración de precisión de movimientos
	ToxicNeverMiss constants.Gen // En Gen6+, Tóxico usado por tipo Veneno nunca falla.
	MinimizeDmgAcc constants.Gen // En Gen6+, movimientos x2 a minimizados omiten precisión.
	BlizzardHail   constants.Gen // En Gen4+, Ventisca no falla en granizo/nieve.
	SheerColdAcc   constants.Gen // En Gen7+, 20% precisión base si el usuario no es Hielo.

	// Configuración de cambios de estadísticas de movimientos
	FellStingerStatRaise  constants.Gen // En Gen7+, +3 Atk en lugar de +2 al debilitar.
	KingsShieldLowerAtk   constants.Gen // En Gen8+, -1 Atk en lugar de -2.
	SpeedBuffingRapidSpin constants.Gen // En Gen8+, Giro rápido sube +1 Velocidad.
	ChargeSpDefRaise      constants.Gen // En Gen5+, Charge sube +1 Def. Esp.
	MinimizeEvasion       constants.Gen // En Gen5+, +2 Evasión en lugar de +1.
	GrowthStatRaise       constants.Gen // En Gen5+, +1 Atk/+1 SpAtk (+2 bajo sol).
	FocusEnergyCritRatio  constants.Gen // En Gen3+, +2 etapas de crítico en lugar de +1.
	PsychUpCritRatio      constants.Gen // En Gen6+, copia también el ratio de crítico.

	// Otras configuraciones de movimientos
	IncinerateGems          constants.Gen // En Gen6+, destruye Gemas.
	CanSpiteFail            constants.Gen // En Gen4+, no falla si queda 1 PP.
	CrashIfTargetImmune     constants.Gen // En Gen4+, choca contra objetivo inmune.
	MementoFail             constants.Gen // En Gen4+, falla si objetivo protegido o tras sustituto.
	PartingShotSwitch       constants.Gen // En Gen7+, no cambia si falla al bajar estadísticas.
	BatonPassTrapping       constants.Gen // En Gen5+, no conserva efectos de trampa sobre otros combatientes.
	GlareGhost              constants.Gen // En Gen4+, Deslumbrar afecta a Fantasmas.
	SkillSwap               constants.Gen // En Gen4+, activa habilidades de entrada tras Skill Swap.
	BrickBreak              constants.Gen // En Gen4+, rompe pantallas propias; Gen5+ no si objetivo inmune.
	WishHPSource            constants.Gen // En Gen5+, cura 50% HP máx. del usuario.
	RampageCancelling       constants.Gen // En Gen5+, Thrash fallido se cancela salvo último turno.
	HealBlocking            constants.Gen // En Gen5+/Gen6+, reglas de bloqueo de curación.
	RootedGrounding         constants.Gen // En Gen4+, Ingrain aterriza al Pokémon.
	MetronomeMoves          constants.Gen // Generación máxima de movimientos seleccionables por Metronome.
	TeleportBehavior        constants.Gen // En Gen8+, Teleport cambia de Pokémon en batalla.
	BeatUp                  constants.Gen // En Gen5+, fórmula moderna y daño tipo Siniestro.
	DarkVoidFail            constants.Gen // En Gen7+, solo Darkrai puede usar Dark Void.
	HitThaw                 constants.Gen // En Gen6+, movimientos con prob. de quemadura descongelan.
	HealingWishSwitch       constants.Gen // En Gen5+, entrada al final del turno; Gen8+, efecto diferido.
	DefogEffectClearing     constants.Gen // En Gen6+, limpia trampas de ambos lados; Gen8+, también Campos.
	StockpileRaisesDefs     constants.Gen // En Gen4+, Reserva sube Def y Def. Esp.
	TransformShiny          constants.Gen // En Gen4+, copia estado shiny del objetivo.
	TransformFormChanges    constants.Gen // En Gen5+, transformados no cambian de forma.
	WideGuard               constants.Gen // Solo en Gen5, puede fallar consecutivamente.
	QuickGuard              constants.Gen // Solo en Gen5, puede fallar consecutivamente.
	TransformSemiInvFail    constants.Gen // En Gen2+, falla contra semi-invulnerables.
	TransformTargetFail     constants.Gen // En Gen2+, falla si objetivo ya está transformado.
	TransformUserFail       constants.Gen // En Gen5+, falla si usuario ya está transformado.
	TransformSubstituteFail constants.Gen // En Gen5+, falla contra Sustituto.
	Imprison                constants.Gen // En Gen5+, no falla si rivales no comparten movimientos.
	AllySwitchFailChance    constants.Gen // En Gen9+, uso consecutivo reduce probabilidad de éxito.
	SketchBans              constants.Gen // En Gen9+, lista ampliada de movimientos no copiables.
	KnockOffRemoval         constants.Gen // En Gen5+, elimina el objeto en lugar de deshabilitarlo.
	HealBellSoundproof      constants.Gen // Gen5/Gen6-8/Gen9 interacción con Soundproof.
	TauntMeFirst            constants.Gen // En Gen5+, Taunt no bloquea Me First.
	Charge                  constants.Gen // En Gen8-, Cargado se pierde con cualquier movimiento.
	AfterYouTurnOrder       constants.Gen // En Gen8+, no falla si no cambia el orden del turno.
	QuashTurnOrder          constants.Gen // En Gen8+, ordena por velocidad los afectados por Quash.
	DestinyBondFail         constants.Gen // En Gen7+, falla en usos consecutivos.
	PowderStatusHeavyRain   constants.Gen // En Gen7+, Powder no daña bajo lluvia intensa.
	ForesightFail           constants.Gen // En Gen2 y Gen5+, falla si el objetivo ya está bajo su efecto.
	MiracleEyeFail          constants.Gen // En Gen5+, falla si el objetivo ya está bajo su efecto.
	PursuitTarget           constants.Gen // En Gen4+, golpea al Pokémon que cambia aunque no fuera el objetivo.
	SkipRecharge            constants.Gen // En Gen1, omite recarga al debilitar al oponente.
	EncoreTarget            constants.Gen // En Gen5+, movimientos bajo Encore pueden elegir objetivo.
	TimeOfDayHealingMoves   constants.Gen // En Gen2, curación según hora del día.
	DreamEaterLiquidOoze    constants.Gen // En Gen5+, afectado por Liquid Ooze.
	DreamEaterSubstitute    constants.Gen // En Gen5+, puede golpear y drenar a través de Sustituto.
	Snatch                  constants.Gen // En Gen5+, no roba movimientos ya robados por otro Snatch.
	FocusPunchFailure       constants.Gen // Reglas de pérdida de concentración por generación.
	CounterMirrorCoatAlly   constants.Gen // En Gen5+, ataques de aliados no cuentan.
	CounterTryHitPartner    constants.Gen // En Gen5+, redirige al compañero si el atacante salió del campo.
	RageBuilds              constants.Gen // En Gen4+, Rage solo se activa si acierta.
	CheckUserFailure        constants.Gen // En Gen5+, el usuario no bloquea sus propios movimientos.
	AbsorbMessage           constants.Gen // En Gen5+, sin mensaje de drenaje con HP completo.

	// Configuración de habilidades
	GaleWings               constants.Gen // En Gen7+, requiere HP completo.
	StanceChangeFail        constants.Gen // En Gen7+, falla si no puede ejecutar movimiento.
	ShadowTagEscape         constants.Gen // En Gen4+, si ambos tienen Shadow Tag pueden escapar.
	MoodyAccEvasion         constants.Gen // En Gen8+, Moody no altera Precisión ni Evasión.
	FlashFireFrozen         constants.Gen // En Gen5+, se activa incluso congelado.
	SynchronizeToxic        constants.Gen // En Gen5+, propaga envenenamiento grave.
	UpdatedIntimidate       constants.Gen // En Gen8+, bloqueada por Inner Focus/Scrappy/Own Tempo/Oblivious; activa Rattled.
	ObliviousTaunt          constants.Gen // En Gen6+, inmunidad a Taunt.
	Sturdy                  constants.Gen // En Gen5+, deja 1 HP desde HP completo.
	PlusMinusInteraction    constants.Gen // En Gen5+, se activan entre iguales y opuestas.
	WeatherForms            constants.Gen // En Gen5+, Castform/Cherrim revierten al perder habilidad.
	SymbiosisGems           constants.Gen // En Gen7+, pasa el objeto tras el ataque potenciado por gema.
	RedirectAbilityImmunity constants.Gen // En Gen5+, Lightning Rod/Storm Drain dan inmunidad y +1 SpAtk.
	RedirectAbilityAllies   constants.Gen // En Gen4+, también redirigen ataques de aliados.
	LeafGuardPreventsRest   constants.Gen // En Gen5+, impide usar Rest bajo sol intenso.
	TransistorBoost         constants.Gen // En Gen9+, x1.3 en lugar de x1.5.
	IlluminateEffect        constants.Gen // En Gen9+, evita bajar precisión e ignora evasión.
	WeakArmorSpeed          constants.Gen // En Gen7+, +2 Velocidad en lugar de +1.
	ProteanLibero           constants.Gen // En Gen9+, solo una vez por batalla.
	IntrepidSword           constants.Gen // En Gen9+, solo una vez por batalla.
	DauntlessShield         constants.Gen // En Gen9+, solo una vez por batalla.
	DisguiseHPLoss          constants.Gen // En Gen8+, pierde 1/8 HP máx. al romperse Disguise.
	AbilityTriggerChance    constants.Gen // Probabilidades de activación de habilidades de contacto/estado.
	PickupWild              constants.Gen // En Gen9+, permite recoger objeto usado en batallas salvajes.
	MagicGuard              constants.Gen // En Gen4+, ignora parálisis completa.
	BattleBond              constants.Gen // En Gen9+, +1 Atk/SpAtk/Vel una vez por combate.
	AteMultiplier           constants.Gen // En Gen7+, x1.2 en lugar de x1.3.
	DefiantStickyWeb        constants.Gen // En Gen9+, se activa con Sticky Web sin importar quién la puso.
	PowderOvercoat          constants.Gen // En Gen6+, Overcoat bloquea polvo y esporas.
	InfiltratorSubstitute   constants.Gen // En Gen6+, atraviesa Sustituto (salvo Transform y Sky Drop).

	// Timers volátiles
	ConfusionTurns   uint8
	UproarTurnCount  uint8
	RampageTurns     uint8
	DisableTimer     uint8
	EncoreTimer      uint8
	PerishSongTimer  uint8
	TauntTimer       uint8
	SlowStartTimer   uint8
	EmbargoTimer     uint8
	MagnetRiseTimer  uint8
	TelekinesisTimer uint8
	HealBlockTimer   uint8
	LaserFocusTimer  uint8
	ThroatChopTimer  uint8
	WrapTurns        uint8 // Máximo de turnos con Grip Claw.
	SyrupBombTimer   uint8
	TormentTimer     uint8

	// Configuración de ítems
	ConfuseBerriesHeal     constants.Gen // Gen3-6: 1/8 al 50%; Gen7: 1/2 al 25%; Gen8+: 1/3.
	XItemsBuff             constants.Gen // En Gen7+, +2 etapas en lugar de +1.
	XItemsCrossUse         bool          // Permite usar X Items en cualquier aliado en dobles.
	MentalHerb             constants.Gen // En Gen5+, cura Taunt, Encore, Torment, Heal Block, Disable y Attract.
	TrainersKnockOffItems  bool          // Permite a entrenadores robar/intercambiar objetos.
	ReturnStolenNPCItems   constants.Gen // En Gen5+, Thief/Covet ya no roban objetos de NPCs.
	StealWildItems         constants.Gen // En Gen9+, manda el objeto robado de salvajes a la mochila.
	RestoreHeldBattleItems constants.Gen // En Gen9+, restaura objetos consumidos (no bayas) tras la batalla.
	SoulDewBoost           constants.Gen // Gen3-6: +SpAtk/SpDef; Gen7+: potencia Psíquico/Dragón.
	NetBallModifier        constants.Gen // En Gen7+, x5 en lugar de x3.
	DiveBallModifier       constants.Gen // En Gen4+, aplica al surfear o pescar.
	NestBallModifier       constants.Gen // Fórmula de Nest Ball según generación.
	RepeatBallModifier     constants.Gen // En Gen7+, x3.5 en lugar de x3.
	TimerBallModifier      constants.Gen // En Gen5+, +0.3x por turno en lugar de +0.1x.
	DuskBallModifier       constants.Gen // En Gen7+, x3 en lugar de x3.5.
	QuickBallModifier      constants.Gen // En Gen5+, x5 en lugar de x4.
	LureBallModifier       constants.Gen // Gen8+: x4; Gen7: x5; Gen6-: x3.
	HeavyBallModifier      constants.Gen // En Gen7+, rangos actualizados.
	DreamBallModifier      constants.Gen // En Gen8+, x4 si dormido o Comatose.
	SportBallModifier      constants.Gen // En Gen8+, x1 en lugar de x1.5.
	SafariBallModifier     constants.Gen // En Gen8+, x1 en lugar de x1.5.
	FriendBallModifier     constants.Gen // En Gen8+, amistad 150 en lugar de 200.
	SereneGraceBoost       constants.Gen // En Gen5+, potencia prob. de retroceso de Roca del Rey/Colmillo afilado.
	IronBall               constants.Gen // En Gen5+, daño Tierra neutro a Voladores con Bola férrea.

	// Flags de potenciadores por medallas
	FlagBadgeBoostAttack  constants.FlagID
	FlagBadgeBoostDefense constants.FlagID
	FlagBadgeBoostSpeed   constants.FlagID
	FlagBadgeBoostSpAtk   constants.FlagID
	FlagBadgeBoostSpDef   constants.FlagID

	// Otras flags de batalla (0 = deshabilitada)
	FlagInverseBattle   constants.FlagID
	FlagForceDoubleWild constants.FlagID
	SmartWildAIFlag     constants.FlagID
	FlagNoBagUse        constants.FlagID
	FlagNoCatching      constants.FlagID
	FlagNoRunning       constants.FlagID
	FlagAIVsAIBattle    constants.FlagID
	FlagDynamaxBattle   constants.FlagID
	FlagTeraOrbCharged  constants.FlagID
	FlagTeraOrbNoCost   constants.FlagID
	FlagSleepClause     constants.FlagID
	FlagNoWhiteout      constants.FlagID

	// Variables de batalla (0 = deshabilitada)
	VarStartingStatus      constants.VarID
	VarStartingStatusTimer constants.VarID
	VarWildAIFlags         constants.VarID
	VarDifficulty          constants.VarID
	VarNoBagUse            constants.VarID

	// Batallas en el cielo
	FlagSkyBattle              constants.FlagID
	VarSkyBattle               constants.VarID
	SkyBattleStrictEligibility bool

	// Reset de flags y variables tras whiteout
	ResetFlagsVarsAfterWhiteout bool

	// Clima
	AbilityWeather      constants.Gen  // En Gen6+, dura 5 turnos.
	SandstormSpDefBoost constants.Gen  // En Gen4+, x1.5 SpDef a tipo Roca.
	SandstormSolarBeam  constants.Gen  // En Gen3+, reduce poder de Solar Beam.
	OverworldFog        constants.Gen  // En Gen8+, invoca Misty Terrain; Gen4 invoca niebla.
	OverworldSnow       constants.Gen  // En Gen9+, invoca nieve en lugar de granizo.
	SnowWarning         constants.Gen  // En Gen9+, invoca nieve en lugar de granizo.
	PreferredIceWeather IceWeatherMode // Alterna Granizo/Nieve.

	// Terrenos (solo gameplay)
	ThunderstormTerrain bool          // Tormenta en overworld invoca Lluvia + Campo Eléctrico.
	TerrainTypeBoost    constants.Gen // En Gen8+, +30% en lugar de +50%.
	SecretPowerEffect   constants.Gen // Efecto de Daño secreto según terreno y generación.
	NaturePowerMoves    constants.Gen // Movimiento de Adaptación según terreno y generación.
	CamouflageTypes     constants.Gen // Tipo de Camuflaje según terreno y generación.

	// Reglas de control en batalla (extraídas de la sección de interfaz/UI por ser gameplay)
	RunTrainerBattle          bool          // Permite huir de combates contra entrenadores (cuenta como whiteout).
	MoveRearrangementInBattle constants.Gen // En Gen4+, no se pueden reordenar movimientos en combate.

	// Captura
	SemiInvulnerableCatch   constants.Gen // En Gen4+, no se puede lanzar Poké Ball a semi-invulnerables.
	CatchingCharmBoost      uint8         // % de aumento de Captura Crítica con Catching Charm.
	CriticalCapture         bool          // Habilita Captura Crítica.
	CriticalCaptureLocalDex bool          // Usa Dex local para el cálculo de Captura Crítica.
	CriticalCaptureIfOwned  constants.Gen // En Gen9+, captura crítica garantizada si la especie ya fue capturada.
	IncapacitatedCatchBonus constants.Gen // En Gen5+, x2.5 por sueño/congelación en lugar de x2.
	LowLevelCatchBonus      constants.Gen // Gen8: <Nv20; Gen9: <Nv13.
	MissingBadgeCatchMalus  constants.Gen // En Gen9+, penalización si supera en 5 niveles la obediencia.
	CatchSwapIntoParty      constants.Gen // En Gen7+, permite intercambiar capturado con miembro del equipo.
	CatchSwapCheckHMs       bool          // Evita enviar a la caja Pokémon con MOs al intercambiar.

	// Otras configuraciones
	DoubleWildChance        uint8         // % de probabilidad de combate doble salvaje.
	DoubleWildRequire2Mons  bool          // Convierte dobles salvajes en simples si solo hay 1 Pokémon usable.
	MultiBattleWhiteout     constants.Gen // En Gen4+, termina cuando jugador y compañero se quedan sin Pokémon.
	EvolutionAfterWhiteout  constants.Gen // En Gen6+, evoluciona tras batalla incluso si pierde.
	WildNaturalEnemies      bool          // Especies enemigas naturales se atacan en dobles salvajes.
	AffectionMechanics      bool          // Efectos de afecto/amistad en batalla.
	TrainerClassPokeBalls   constants.Gen // En Gen7+, Poké Balls según clase de entrenador.
	TrainerMonRandomAbility bool          // Genera habilidad legal aleatoria para Pokémon de entrenador.
	ObedienceMechanics      constants.Gen // En Gen8+, obediencia aplica también a Pokémon propios por nivel de encuentro.
	UseFrostbite            bool          // Reemplaza Freeze por Frostbite.
	ToxicReversal           constants.Gen // En Gen5+, veneno grave revierte a veneno normal tras batalla.
	TryCatchTrainerBall     constants.Gen // En Gen4+, no consume la Poké Ball al lanzarla a un entrenador.
	SleepClause             bool          // Activa cláusula de sueño permanentemente.
	PartnerMonsMarkedSeen   bool          // Marca como vistos en Pokédex los Pokémon del compañero.

	// Pool settings y reglas
	PoolSettingConsistentRNG   bool   // Misma semilla por entrenador y partida.
	PoolSettingUseFixedSeed    bool   // Usa PoolSettingFixedSeed como semilla fija.
	PoolSettingFixedSeed       uint32 // 0x1D4127
	PoolRuleSpeciesClause      bool   // Solo un Pokémon por número de Pokédex Nacional.
	PoolRuleExcludeForms       bool   // Excluye formas distintas de la Species Clause.
	PoolRuleItemClause         bool   // Solo un objeto único por equipo.
	PoolRulesUseItemExclusions bool   // Aplica exclusiones de Item Clause.
	PoolRuleMegaStoneClause    bool   // Máximo 1 Pokémon con Mega Piedra.
	PoolRuleZCrystalClause     bool   // Máximo 1 Pokémon con Cristal Z.
}

// DefaultBattleConfig devuelve la configuración de batalla por defecto de PBH.
func DefaultBattleConfig() BattleConfig {
	return BattleConfig{
		// Cálculos
		CritChance:             constants.GenLatest,
		CritMultiplier:         constants.GenLatest,
		ParalysisSpeed:         constants.GenLatest,
		ConfusionSelfDmgChance: constants.GenLatest,
		MultiHitChance:         constants.GenLatest,
		WhiteoutMoney:          constants.GenLatest,
		LightBallAttackBoost:   constants.GenLatest,

		// Experiencia
		ExpCatch:               constants.GenLatest,
		TrainerExpMultiplier:   constants.GenLatest,
		SplitExp:               constants.GenLatest,
		ScaledExp:              constants.GenLatest,
		UnevolvedExpMultiplier: constants.GenLatest,
		LevelUpNotification:    constants.GenLatest,

		// Estadísticas
		BadgeBoost:       constants.GenLatest,
		FriendshipBoost:  false,
		MaxLevelEVGains:  constants.GenLatest,
		RecalculateStats: constants.GenLatest,

		// Daño
		BurnDamage:         constants.GenLatest,
		BurnFacadeDmg:      constants.GenLatest,
		BindingDamage:      constants.GenLatest,
		PsywaveDmg:         constants.GenLatest,
		PaybackSwitchBoost: constants.GenLatest,
		HiddenPowerDmg:     constants.GenLatest,
		RoughSkinDmg:       constants.GenLatest,
		KnockOffDmg:        constants.GenLatest,
		SportDmgReduction:  constants.GenLatest,
		ExplosionDefense:   constants.GenLatest,
		ParentalBondDmg:    constants.GenLatest,
		MultipleTargetsDmg: constants.GenLatest,

		// Tipos
		GhostsEscape:        constants.GenLatest,
		ParalyzeElectric:    constants.GenLatest,
		PowderGrass:         constants.GenLatest,
		UpdatedTypeMatchups: constants.GenLatest,
		PranksterDarkTypes:  constants.GenLatest,
		SheerColdImmunity:   constants.GenLatest,
		RoostPureFlying:     constants.GenLatest,
		StatusTypeImmunity:  constants.GenLatest,

		// Turnos
		BindingTurns:           constants.GenLatest,
		UproarTurns:            constants.GenLatest,
		UproarIgnoreSoundproof: constants.GenLatest,
		DisableTurns:           constants.GenLatest,
		TailwindTurns:          constants.GenLatest,
		SleepTurns:             constants.GenLatest,
		TauntTurns:             constants.GenLatest,
		SportTurns:             constants.GenLatest,
		MegaEvoTurnOrder:       constants.GenLatest,
		RecalcTurnAfterActions: constants.GenLatest,
		FaintSwitchIn:          constants.GenLatest,

		// Datos de movimientos
		UpdatedMoveData:       constants.GenLatest,
		UpdatedMoveTypes:      constants.GenLatest,
		UpdatedMoveFlags:      constants.GenLatest,
		PhysicalSpecialSplit:  constants.GenLatest,
		RecoilIfMissDmg:       constants.GenLatest,
		KlutzFlingInteraction: constants.GenLatest,
		UpdatedConversion:     constants.GenLatest,
		UpdatedConversion2:    constants.GenLatest,
		PPReducedBySpite:      constants.GenLatest,
		ExtrapolatedMoveFlags: true,
		HiddenPowerCounter:    constants.GenLatest,
		ModernTrickChoiceLock: constants.GenLatest,
		ProtectFailureRate:    constants.GenLatest,

		// Datos de habilidades
		UpdatedAbilityData: constants.GenLatest,

		// Precisión
		ToxicNeverMiss: constants.GenLatest,
		MinimizeDmgAcc: constants.GenLatest,
		BlizzardHail:   constants.GenLatest,
		SheerColdAcc:   constants.GenLatest,

		// Cambios de estadísticas
		FellStingerStatRaise:  constants.GenLatest,
		KingsShieldLowerAtk:   constants.GenLatest,
		SpeedBuffingRapidSpin: constants.GenLatest,
		ChargeSpDefRaise:      constants.GenLatest,
		MinimizeEvasion:       constants.GenLatest,
		GrowthStatRaise:       constants.GenLatest,
		FocusEnergyCritRatio:  constants.GenLatest,
		PsychUpCritRatio:      constants.GenLatest,

		// Otras configuraciones de movimientos
		IncinerateGems:          constants.GenLatest,
		CanSpiteFail:            constants.GenLatest,
		CrashIfTargetImmune:     constants.GenLatest,
		MementoFail:             constants.GenLatest,
		PartingShotSwitch:       constants.GenLatest,
		BatonPassTrapping:       constants.GenLatest,
		GlareGhost:              constants.GenLatest,
		SkillSwap:               constants.GenLatest,
		BrickBreak:              constants.GenLatest,
		WishHPSource:            constants.GenLatest,
		RampageCancelling:       constants.GenLatest,
		HealBlocking:            constants.GenLatest,
		RootedGrounding:         constants.GenLatest,
		MetronomeMoves:          constants.GenLatest,
		TeleportBehavior:        constants.GenLatest,
		BeatUp:                  constants.GenLatest,
		DarkVoidFail:            constants.GenLatest,
		HitThaw:                 constants.GenLatest,
		HealingWishSwitch:       constants.GenLatest,
		DefogEffectClearing:     constants.GenLatest,
		StockpileRaisesDefs:     constants.GenLatest,
		TransformShiny:          constants.GenLatest,
		TransformFormChanges:    constants.GenLatest,
		WideGuard:               constants.GenLatest,
		QuickGuard:              constants.GenLatest,
		TransformSemiInvFail:    constants.GenLatest,
		TransformTargetFail:     constants.GenLatest,
		TransformUserFail:       constants.GenLatest,
		TransformSubstituteFail: constants.GenLatest,
		Imprison:                constants.GenLatest,
		AllySwitchFailChance:    constants.GenLatest,
		SketchBans:              constants.GenLatest,
		KnockOffRemoval:         constants.GenLatest,
		HealBellSoundproof:      constants.GenLatest,
		TauntMeFirst:            constants.GenLatest,
		Charge:                  constants.GenLatest,
		AfterYouTurnOrder:       constants.GenLatest,
		QuashTurnOrder:          constants.GenLatest,
		DestinyBondFail:         constants.GenLatest,
		PowderStatusHeavyRain:   constants.GenLatest,
		ForesightFail:           constants.GenLatest,
		MiracleEyeFail:          constants.GenLatest,
		PursuitTarget:           constants.GenLatest,
		SkipRecharge:            constants.GenLatest,
		EncoreTarget:            constants.GenLatest,
		TimeOfDayHealingMoves:   constants.GenLatest,
		DreamEaterLiquidOoze:    constants.GenLatest,
		DreamEaterSubstitute:    constants.GenLatest,
		Snatch:                  constants.GenLatest,
		FocusPunchFailure:       constants.GenLatest,
		CounterMirrorCoatAlly:   constants.GenLatest,
		CounterTryHitPartner:    constants.GenLatest,
		RageBuilds:              constants.GenLatest,
		CheckUserFailure:        constants.GenLatest,
		AbsorbMessage:           constants.GenLatest,

		// Habilidades
		GaleWings:               constants.GenLatest,
		StanceChangeFail:        constants.GenLatest,
		ShadowTagEscape:         constants.GenLatest,
		MoodyAccEvasion:         constants.GenLatest,
		FlashFireFrozen:         constants.GenLatest,
		SynchronizeToxic:        constants.GenLatest,
		UpdatedIntimidate:       constants.GenLatest,
		ObliviousTaunt:          constants.GenLatest,
		Sturdy:                  constants.GenLatest,
		PlusMinusInteraction:    constants.GenLatest,
		WeatherForms:            constants.GenLatest,
		SymbiosisGems:           constants.GenLatest,
		RedirectAbilityImmunity: constants.GenLatest,
		RedirectAbilityAllies:   constants.GenLatest,
		LeafGuardPreventsRest:   constants.GenLatest,
		TransistorBoost:         constants.GenLatest,
		IlluminateEffect:        constants.GenLatest,
		WeakArmorSpeed:          constants.GenLatest,
		ProteanLibero:           constants.GenLatest,
		IntrepidSword:           constants.GenLatest,
		DauntlessShield:         constants.GenLatest,
		DisguiseHPLoss:          constants.GenLatest,
		AbilityTriggerChance:    constants.GenLatest,
		PickupWild:              constants.GenLatest,
		MagicGuard:              constants.GenLatest,
		BattleBond:              constants.GenLatest,
		AteMultiplier:           constants.GenLatest,
		DefiantStickyWeb:        constants.GenLatest,
		PowderOvercoat:          constants.GenLatest,
		InfiltratorSubstitute:   constants.GenLatest,

		// Timers volátiles
		ConfusionTurns:   5,
		UproarTurnCount:  5,
		RampageTurns:     3,
		DisableTimer:     4,
		EncoreTimer:      4,
		PerishSongTimer:  3,
		TauntTimer:       5,
		SlowStartTimer:   5,
		EmbargoTimer:     5,
		MagnetRiseTimer:  5,
		TelekinesisTimer: 3,
		HealBlockTimer:   5,
		LaserFocusTimer:  2,
		ThroatChopTimer:  2,
		WrapTurns:        7,
		SyrupBombTimer:   3,
		TormentTimer:     3,

		// Ítems
		ConfuseBerriesHeal:     constants.GenLatest,
		XItemsBuff:             constants.GenLatest,
		XItemsCrossUse:         true,
		MentalHerb:             constants.GenLatest,
		TrainersKnockOffItems:  true,
		ReturnStolenNPCItems:   constants.GenLatest,
		StealWildItems:         constants.GenLatest,
		RestoreHeldBattleItems: constants.GenLatest,
		SoulDewBoost:           constants.GenLatest,
		NetBallModifier:        constants.GenLatest,
		DiveBallModifier:       constants.GenLatest,
		NestBallModifier:       constants.GenLatest,
		RepeatBallModifier:     constants.GenLatest,
		TimerBallModifier:      constants.GenLatest,
		DuskBallModifier:       constants.GenLatest,
		QuickBallModifier:      constants.GenLatest,
		LureBallModifier:       constants.GenLatest,
		HeavyBallModifier:      constants.GenLatest,
		DreamBallModifier:      constants.GenLatest,
		SportBallModifier:      constants.GenLatest,
		SafariBallModifier:     constants.GenLatest,
		FriendBallModifier:     constants.GenLatest,
		SereneGraceBoost:       constants.GenLatest,
		IronBall:               constants.GenLatest,

		// Flags de medallas
		FlagBadgeBoostAttack:  constants.FlagBadge01Get,
		FlagBadgeBoostDefense: constants.FlagBadge05Get,
		FlagBadgeBoostSpeed:   constants.FlagBadge03Get,
		FlagBadgeBoostSpAtk:   constants.FlagBadge07Get,
		FlagBadgeBoostSpDef:   constants.FlagBadge07Get,

		// Otras flags de batalla
		FlagInverseBattle:   0,
		FlagForceDoubleWild: 0,
		SmartWildAIFlag:     0,
		FlagNoBagUse:        0,
		FlagNoCatching:      0,
		FlagNoRunning:       0,
		FlagAIVsAIBattle:    0,
		FlagDynamaxBattle:   0,
		FlagTeraOrbCharged:  0,
		FlagTeraOrbNoCost:   0,
		FlagSleepClause:     0,
		FlagNoWhiteout:      0,

		// Variables de batalla
		VarStartingStatus:      0,
		VarStartingStatusTimer: 0,
		VarWildAIFlags:         0,
		VarDifficulty:          0,
		VarNoBagUse:            0,

		// Batallas en el cielo
		FlagSkyBattle:              0,
		VarSkyBattle:               0,
		SkyBattleStrictEligibility: false,

		// Reset
		ResetFlagsVarsAfterWhiteout: true,

		// Clima
		AbilityWeather:      constants.GenLatest,
		SandstormSpDefBoost: constants.GenLatest,
		SandstormSolarBeam:  constants.GenLatest,
		OverworldFog:        constants.GenLatest,
		OverworldSnow:       constants.GenLatest,
		SnowWarning:         constants.GenLatest,
		PreferredIceWeather: IceWeatherBoth,

		// Terrenos
		ThunderstormTerrain: true,
		TerrainTypeBoost:    constants.GenLatest,
		SecretPowerEffect:   constants.GenLatest,
		NaturePowerMoves:    constants.GenLatest,
		CamouflageTypes:     constants.GenLatest,

		// Reglas de control en batalla
		RunTrainerBattle:          true,
		MoveRearrangementInBattle: constants.GenLatest,

		// Captura
		SemiInvulnerableCatch:   constants.GenLatest,
		CatchingCharmBoost:      100,
		CriticalCapture:         true,
		CriticalCaptureLocalDex: true,
		CriticalCaptureIfOwned:  constants.GenLatest,
		IncapacitatedCatchBonus: constants.GenLatest,
		LowLevelCatchBonus:      constants.GenLatest,
		MissingBadgeCatchMalus:  constants.GenLatest,
		CatchSwapIntoParty:      constants.GenLatest,
		CatchSwapCheckHMs:       true,

		// Otras configuraciones
		DoubleWildChance:        0,
		DoubleWildRequire2Mons:  false,
		MultiBattleWhiteout:     constants.GenLatest,
		EvolutionAfterWhiteout:  constants.GenLatest,
		WildNaturalEnemies:      true,
		AffectionMechanics:      true,
		TrainerClassPokeBalls:   constants.GenLatest,
		TrainerMonRandomAbility: false,
		ObedienceMechanics:      constants.GenLatest,
		UseFrostbite:            false,
		ToxicReversal:           constants.GenLatest,
		TryCatchTrainerBall:     constants.GenLatest,
		SleepClause:             false,
		PartnerMonsMarkedSeen:   false,

		// Pool settings y reglas
		PoolSettingConsistentRNG:   false,
		PoolSettingUseFixedSeed:    false,
		PoolSettingFixedSeed:       0x1D4127,
		PoolRuleSpeciesClause:      false,
		PoolRuleExcludeForms:       false,
		PoolRuleItemClause:         false,
		PoolRulesUseItemExclusions: false,
		PoolRuleMegaStoneClause:    false,
		PoolRuleZCrystalClause:     false,
	}
}