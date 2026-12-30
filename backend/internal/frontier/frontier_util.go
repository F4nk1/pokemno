// PBH Ref: include/frontier_util.h, src/frontier_util.c
// Utilidades centrales del Frente Batalla: 7 Ases del Frente (equipos Plata y Oro),
// premios de Puntos de Batalla (BP), símbolos, elegibilidad de equipo, escalado de IVs y
// rangos de entrenadores, Ranking Hall, restauración de objetos y despacho CallFrontierUtilFunc.
// Nota de portado: se descartan las ventanas de dibujo/impresión de resultados GBA.
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	"context"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/persistence"
	"github.com/F4nk1/pokemno/backend/internal/social/events"
	wstate "github.com/F4nk1/pokemno/backend/internal/world/state"
)

// FrontierBrainInfo almacena la configuración inmutable de cada uno de los 7 Ases del Frente
// (PBH: gFrontierBrainInfo en src/frontier_util.c:107-237).
type FrontierBrainInfo struct {
	TrainerID         constants.TrainerID
	ObjEventGfx       constants.ObjEventGfx
	IsFemale          bool
	LostTexts         [2]string // 0=Plata, 1=Oro
	WonTexts          [2]string // 0=Plata, 1=Oro
	BattledBit        [2]uint16
	StreakAppearances [4]uint16 // [0]=Plata, [1]=Oro, [2]=intervalo post-Oro, [3]=offset
}

// FrontierBrainMon define un Pokémon de los equipos Plata/Oro de los Ases del Frente
// (PBH: struct FrontierBrainMon en src/frontier_util.c:239-578).
type FrontierBrainMon struct {
	Species  constants.SpeciesID
	HeldItem constants.Item
	FixedIV  uint8
	Nature   constants.Nature
	EVs      [constants.NumStats]uint8
	Moves    [constants.MaxMonMoves]constants.Move
}

var frontierBrainInfoTable = [constants.NumFrontierFacilities]FrontierBrainInfo{
	constants.FrontierFacilityTower: {
		TrainerID:         constants.TrainerAnabel,
		ObjEventGfx:       constants.ObjEventGfxAnabel,
		IsFemale:          true,
		LostTexts:         [2]string{"Oh, entiendo…", "Gracias…"},
		WonTexts:          [2]string{"Es tan decepcionante…", "Lo siento tanto…"},
		BattledBit:        [2]uint16{1 << 0, 1 << 1},
		StreakAppearances: [4]uint16{35, 70, 35, 1},
	},
	constants.FrontierFacilityDome: {
		TrainerID:         constants.TrainerTucker,
		ObjEventGfx:       constants.ObjEventGfxTucker,
		IsFemale:          false,
		LostTexts:         [2]string{"Grr…\nPero qué…", "Jajaja!\n¡Qué inspirador!"},
		WonTexts:          [2]string{"¡Jajaja! ¿No te da vergüenza?\n¡Con todo el mundo mirando!", "¡Mi título no es solo para presumir!"},
		BattledBit:        [2]uint16{1 << 2, 1 << 3},
		StreakAppearances: [4]uint16{4, 9, 5, 0},
	},
	constants.FrontierFacilityPalace: {
		TrainerID:         constants.TrainerSpenser,
		ObjEventGfx:       constants.ObjEventGfxSpenser,
		IsFemale:          false,
		LostTexts:         [2]string{"Ah…\nEsto es algo más…", "¡Ah!\n¡Jajajaja!"},
		WonTexts:          [2]string{"¡Tus Pokémon son débiles\nporque tú eres débil!", "¡Jajajaja!\n¡Mis compañeros, no hay nada que temer!"},
		BattledBit:        [2]uint16{1 << 4, 1 << 5},
		StreakAppearances: [4]uint16{21, 42, 21, 1},
	},
	constants.FrontierFacilityArena: {
		TrainerID:         constants.TrainerGreta,
		ObjEventGfx:       constants.ObjEventGfxGreta,
		IsFemale:          true,
		LostTexts:         [2]string{"¿Qué?\n¡Bien hecho!", "Demonios…\n¿Esto es de broma?"},
		WonTexts:          [2]string{"¡Venga, vamos!\n¡Tienes que hacerlo mejor!", "¡Jejeje!\n¿Qué esperabas?"},
		BattledBit:        [2]uint16{1 << 6, 1 << 7},
		StreakAppearances: [4]uint16{28, 56, 28, 1},
	},
	constants.FrontierFacilityFactory: {
		TrainerID:         constants.TrainerNoland,
		ObjEventGfx:       constants.ObjEventGfxNoland,
		IsFemale:          false,
		LostTexts:         [2]string{"¡Bien hecho!\n¡Sabes lo que haces!", "¿Qué diablos ha pasado?"},
		WonTexts:          [2]string{"¡Te queda trabajo por hacer!\nEso fue una buena lección.", "¡Eh!\n¿Con eso has tenido bastante?"},
		BattledBit:        [2]uint16{1 << 8, 1 << 9},
		StreakAppearances: [4]uint16{21, 42, 21, 1},
	},
	constants.FrontierFacilityPike: {
		TrainerID:         constants.TrainerLucy,
		ObjEventGfx:       constants.ObjEventGfxLucy,
		IsFemale:          true,
		LostTexts:         [2]string{"¿Pero qué narices?", "¡Cáspita!"},
		WonTexts:          [2]string{"Um…", "!Ah!"},
		BattledBit:        [2]uint16{1 << 10, 1 << 11},
		StreakAppearances: [4]uint16{28, 140, 56, 1},
	},
	constants.FrontierFacilityPyramid: {
		TrainerID:         constants.TrainerBrandon,
		ObjEventGfx:       constants.ObjEventGfxBrandon,
		IsFemale:          false,
		LostTexts:         [2]string{"¡Eso es todo, lo has hecho genial!\n¡Has trabajado duro para esto!", "¡Eso es todo! ¡Lo has logrado!\n¡Seguiste trabajando para esto!"},
		WonTexts:          [2]string{"¿Qué te pasa!\n¡Vamos, muestra algo de esfuerzo!", "¡No te rindas ahora!\n¡Continúa, no pierdas la fe!"},
		BattledBit:        [2]uint16{1 << 12, 1 << 13},
		StreakAppearances: [4]uint16{21, 70, 35, 0},
	},
}

// GetFrontierBrainInfo devuelve la ficha de configuración del As del Frente para facility.
func GetFrontierBrainInfo(facility constants.FrontierFacility) FrontierBrainInfo {
	if facility >= constants.NumFrontierFacilities {
		return FrontierBrainInfo{}
	}
	return frontierBrainInfoTable[facility]
}

// Tabla exacta de equipos Plata (0) y Oro (1) de los 7 Ases del Frente (PBH: sFrontierBrainsMons).
var frontierBrainsMons = [constants.NumFrontierFacilities][2][constants.FrontierPartySize]FrontierBrainMon{
	constants.FrontierFacilityTower: {
		{
			{Species: constants.SpeciesAlakazam, HeldItem: constants.ItemBrightPowder, FixedIV: 24, Nature: constants.NatureModest, EVs: [6]uint8{106, 0, 152, 152, 100, 0}, Moves: [4]constants.Move{constants.MoveThunderPunch, constants.MoveFirePunch, constants.MoveIcePunch, constants.MoveDisable}},
			{Species: constants.SpeciesEntei, HeldItem: constants.ItemLumBerry, FixedIV: 24, Nature: constants.NatureLonely, EVs: [6]uint8{100, 152, 152, 0, 100, 6}, Moves: [4]constants.Move{constants.MoveFireBlast, constants.MoveCalmMind, constants.MoveReturn, constants.MoveRoar}},
			{Species: constants.SpeciesSnorlax, HeldItem: constants.ItemQuickClaw, FixedIV: 24, Nature: constants.NatureAdamant, EVs: [6]uint8{152, 152, 0, 0, 106, 100}, Moves: [4]constants.Move{constants.MoveBodySlam, constants.MoveBellyDrum, constants.MoveYawn, constants.MoveShadowBall}},
		},
		{
			{Species: constants.SpeciesRaikou, HeldItem: constants.ItemLumBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureModest, EVs: [6]uint8{158, 0, 252, 100, 0, 0}, Moves: [4]constants.Move{constants.MoveThunderbolt, constants.MoveCalmMind, constants.MoveReflect, constants.MoveRest}},
			{Species: constants.SpeciesLatios, HeldItem: constants.ItemBrightPowder, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureModest, EVs: [6]uint8{252, 0, 252, 6, 0, 0}, Moves: [4]constants.Move{constants.MovePsychic, constants.MoveCalmMind, constants.MoveRecover, constants.MoveDragonClaw}},
			{Species: constants.SpeciesSnorlax, HeldItem: constants.ItemChestoBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureAdamant, EVs: [6]uint8{252, 252, 0, 0, 6, 0}, Moves: [4]constants.Move{constants.MoveCurse, constants.MoveReturn, constants.MoveRest, constants.MoveShadowBall}},
		},
	},
	constants.FrontierFacilityDome: {
		{
			{Species: constants.SpeciesSwampert, HeldItem: constants.ItemFocusBand, FixedIV: 20, Nature: constants.NatureBrave, EVs: [6]uint8{152, 152, 106, 0, 100, 0}, Moves: [4]constants.Move{constants.MoveSurf, constants.MoveEarthquake, constants.MoveIceBeam, constants.MoveCounter}},
			{Species: constants.SpeciesSalamence, HeldItem: constants.ItemLumBerry, FixedIV: 20, Nature: constants.NatureAdamant, EVs: [6]uint8{152, 152, 106, 100, 0, 0}, Moves: [4]constants.Move{constants.MoveEarthquake, constants.MoveBrickBreak, constants.MoveDragonClaw, constants.MoveAerialAce}},
			{Species: constants.SpeciesCharizard, HeldItem: constants.ItemWhiteHerb, FixedIV: 20, Nature: constants.NatureQuiet, EVs: [6]uint8{100, 152, 106, 152, 0, 0}, Moves: [4]constants.Move{constants.MoveOverheat, constants.MoveRockSlide, constants.MoveAerialAce, constants.MoveEarthquake}},
		},
		{
			{Species: constants.SpeciesSwampert, HeldItem: constants.ItemLeftovers, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureBrave, EVs: [6]uint8{252, 252, 6, 0, 0, 0}, Moves: [4]constants.Move{constants.MoveSurf, constants.MoveEarthquake, constants.MoveIceBeam, constants.MoveMirrorCoat}},
			{Species: constants.SpeciesMetagross, HeldItem: constants.ItemQuickClaw, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureBrave, EVs: [6]uint8{252, 252, 6, 0, 0, 0}, Moves: [4]constants.Move{constants.MovePsychic, constants.MoveMeteorMash, constants.MoveEarthquake, constants.MoveProtect}},
			{Species: constants.SpeciesLatias, HeldItem: constants.ItemChestoBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureModest, EVs: [6]uint8{252, 0, 252, 6, 0, 0}, Moves: [4]constants.Move{constants.MoveThunderbolt, constants.MovePsychic, constants.MoveCalmMind, constants.MoveRest}},
		},
	},
	constants.FrontierFacilityPalace: {
		{
			{Species: constants.SpeciesCrobat, HeldItem: constants.ItemBrightPowder, FixedIV: 16, Nature: constants.NatureAdamant, EVs: [6]uint8{152, 0, 0, 152, 100, 106}, Moves: [4]constants.Move{constants.MoveConfuseRay, constants.MoveDoubleTeam, constants.MoveToxic, constants.MoveFly}},
			{Species: constants.SpeciesSlaking, HeldItem: constants.ItemScopeLens, FixedIV: 16, Nature: constants.NatureHardy, EVs: [6]uint8{152, 152, 0, 106, 100, 0}, Moves: [4]constants.Move{constants.MoveEarthquake, constants.MoveSwagger, constants.MoveShadowBall, constants.MoveBrickBreak}},
			{Species: constants.SpeciesLapras, HeldItem: constants.ItemQuickClaw, FixedIV: 16, Nature: constants.NatureQuiet, EVs: [6]uint8{0, 0, 252, 0, 106, 152}, Moves: [4]constants.Move{constants.MoveIceBeam, constants.MoveHornDrill, constants.MoveConfuseRay, constants.MoveProtect}},
		},
		{
			{Species: constants.SpeciesArcanine, HeldItem: constants.ItemWhiteHerb, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureHasty, EVs: [6]uint8{6, 252, 252, 0, 0, 0}, Moves: [4]constants.Move{constants.MoveOverheat, constants.MoveExtremeSpeed, constants.MoveRoar, constants.MoveProtect}},
			{Species: constants.SpeciesSlaking, HeldItem: constants.ItemScopeLens, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureHardy, EVs: [6]uint8{6, 252, 0, 252, 0, 0}, Moves: [4]constants.Move{constants.MoveHyperBeam, constants.MoveEarthquake, constants.MoveShadowBall, constants.MoveYawn}},
			{Species: constants.SpeciesSuicune, HeldItem: constants.ItemKingsRock, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureHasty, EVs: [6]uint8{252, 0, 252, 6, 0, 0}, Moves: [4]constants.Move{constants.MoveBlizzard, constants.MoveSurf, constants.MoveBite, constants.MoveCalmMind}},
		},
	},
	constants.FrontierFacilityArena: {
		{
			{Species: constants.SpeciesHeracross, HeldItem: constants.ItemSalacBerry, FixedIV: 20, Nature: constants.NatureJolly, EVs: [6]uint8{106, 152, 0, 152, 0, 100}, Moves: [4]constants.Move{constants.MoveMegahorn, constants.MoveRockTomb, constants.MoveEndure, constants.MoveReversal}},
			{Species: constants.SpeciesUmbreon, HeldItem: constants.ItemLeftovers, FixedIV: 20, Nature: constants.NatureCalm, EVs: [6]uint8{152, 0, 100, 0, 152, 106}, Moves: [4]constants.Move{constants.MoveBodySlam, constants.MoveConfuseRay, constants.MovePsychic, constants.MoveFeintAttack}},
			{Species: constants.SpeciesShedinja, HeldItem: constants.ItemBrightPowder, FixedIV: 20, Nature: constants.NatureAdamant, EVs: [6]uint8{0, 252, 6, 252, 0, 0}, Moves: [4]constants.Move{constants.MoveShadowBall, constants.MoveReturn, constants.MoveConfuseRay, constants.MoveAerialAce}},
		},
		{
			{Species: constants.SpeciesUmbreon, HeldItem: constants.ItemChestoBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureCalm, EVs: [6]uint8{252, 0, 0, 0, 252, 6}, Moves: [4]constants.Move{constants.MoveDoubleEdge, constants.MoveConfuseRay, constants.MoveRest, constants.MovePsychic}},
			{Species: constants.SpeciesGengar, HeldItem: constants.ItemLeftovers, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureModest, EVs: [6]uint8{252, 0, 252, 0, 6, 0}, Moves: [4]constants.Move{constants.MovePsychic, constants.MoveHypnosis, constants.MoveDreamEater, constants.MoveDestinyBond}},
			{Species: constants.SpeciesBreloom, HeldItem: constants.ItemLumBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureJolly, EVs: [6]uint8{6, 252, 0, 252, 0, 0}, Moves: [4]constants.Move{constants.MoveSpore, constants.MoveFocusPunch, constants.MoveGigaDrain, constants.MoveHeadbutt}},
		},
	},
	constants.FrontierFacilityFactory: {
		{
			{Species: constants.SpeciesMetang, HeldItem: constants.ItemSitrusBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureBrave, EVs: [6]uint8{0, 252, 252, 0, 6, 0}, Moves: [4]constants.Move{constants.MoveLightScreen, constants.MovePsychic, constants.MoveReflect, constants.MoveMetalClaw}},
			{Species: constants.SpeciesSkarmory, HeldItem: constants.ItemSitrusBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureImpish, EVs: [6]uint8{252, 0, 0, 0, 6, 252}, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveAerialAce, constants.MoveProtect, constants.MoveSteelWing}},
			{Species: constants.SpeciesAggron, HeldItem: constants.ItemSitrusBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureAdamant, EVs: [6]uint8{0, 252, 0, 0, 252, 6}, Moves: [4]constants.Move{constants.MoveThunderbolt, constants.MoveProtect, constants.MoveSolarBeam, constants.MoveDragonClaw}},
		},
		{
			{Species: constants.SpeciesMetang, HeldItem: constants.ItemSitrusBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureBrave, EVs: [6]uint8{0, 252, 252, 0, 6, 0}, Moves: [4]constants.Move{constants.MoveLightScreen, constants.MovePsychic, constants.MoveReflect, constants.MoveMetalClaw}},
			{Species: constants.SpeciesSkarmory, HeldItem: constants.ItemSitrusBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureImpish, EVs: [6]uint8{252, 0, 0, 0, 6, 252}, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveAerialAce, constants.MoveProtect, constants.MoveSteelWing}},
			{Species: constants.SpeciesAggron, HeldItem: constants.ItemSitrusBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureAdamant, EVs: [6]uint8{0, 252, 0, 0, 252, 6}, Moves: [4]constants.Move{constants.MoveThunderbolt, constants.MoveProtect, constants.MoveSolarBeam, constants.MoveDragonClaw}},
		},
	},
	constants.FrontierFacilityPike: {
		{
			{Species: constants.SpeciesSeviper, HeldItem: constants.ItemQuickClaw, FixedIV: 16, Nature: constants.NatureBrave, EVs: [6]uint8{252, 0, 252, 0, 6, 0}, Moves: [4]constants.Move{constants.MoveSwagger, constants.MoveCrunch, constants.MovePoisonFang, constants.MoveGigaDrain}},
			{Species: constants.SpeciesShuckle, HeldItem: constants.ItemChestoBerry, FixedIV: 16, Nature: constants.NatureBold, EVs: [6]uint8{252, 0, 0, 0, 106, 252}, Moves: [4]constants.Move{constants.MoveToxic, constants.MoveSandstorm, constants.MoveProtect, constants.MoveRest}},
			{Species: constants.SpeciesMilotic, HeldItem: constants.ItemLeftovers, FixedIV: 16, Nature: constants.NatureModest, EVs: [6]uint8{152, 0, 100, 0, 152, 106}, Moves: [4]constants.Move{constants.MoveIceBeam, constants.MoveMirrorCoat, constants.MoveSurf, constants.MoveRecover}},
		},
		{
			{Species: constants.SpeciesSeviper, HeldItem: constants.ItemFocusBand, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureBold, EVs: [6]uint8{252, 0, 0, 0, 252, 6}, Moves: [4]constants.Move{constants.MoveSwagger, constants.MoveCrunch, constants.MoveSludgeBomb, constants.MoveGigaDrain}},
			{Species: constants.SpeciesSteelix, HeldItem: constants.ItemBrightPowder, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureBrave, EVs: [6]uint8{252, 0, 0, 0, 6, 252}, Moves: [4]constants.Move{constants.MoveEarthquake, constants.MoveRockSlide, constants.MoveExplosion, constants.MoveScreech}},
			{Species: constants.SpeciesGyarados, HeldItem: constants.ItemChestoBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureAdamant, EVs: [6]uint8{252, 6, 0, 0, 0, 252}, Moves: [4]constants.Move{constants.MoveDragonDance, constants.MoveReturn, constants.MoveRoar, constants.MoveRest}},
		},
	},
	constants.FrontierFacilityPyramid: {
		{
			{Species: constants.SpeciesRegirock, HeldItem: constants.ItemQuickClaw, FixedIV: 16, Nature: constants.NatureAdamant, EVs: [6]uint8{152, 152, 0, 0, 106, 100}, Moves: [4]constants.Move{constants.MoveExplosion, constants.MoveSuperpower, constants.MoveEarthquake, constants.MoveAncientPower}},
			{Species: constants.SpeciesRegisteel, HeldItem: constants.ItemLeftovers, FixedIV: 16, Nature: constants.NatureAdamant, EVs: [6]uint8{152, 152, 0, 0, 6, 200}, Moves: [4]constants.Move{constants.MoveEarthquake, constants.MoveMetalClaw, constants.MoveToxic, constants.MoveIronDefense}},
			{Species: constants.SpeciesRegice, HeldItem: constants.ItemChestoBerry, FixedIV: 16, Nature: constants.NatureModest, EVs: [6]uint8{106, 0, 152, 0, 100, 152}, Moves: [4]constants.Move{constants.MoveIceBeam, constants.MoveAmnesia, constants.MoveThunder, constants.MoveRest}},
		},
		{
			{Species: constants.SpeciesArticuno, HeldItem: constants.ItemScopeLens, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureMild, EVs: [6]uint8{6, 0, 252, 252, 0, 0}, Moves: [4]constants.Move{constants.MoveBlizzard, constants.MoveWaterPulse, constants.MoveAerialAce, constants.MoveReflect}},
			{Species: constants.SpeciesZapdos, HeldItem: constants.ItemLumBerry, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureMild, EVs: [6]uint8{6, 0, 252, 252, 0, 0}, Moves: [4]constants.Move{constants.MoveThunder, constants.MoveDetect, constants.MoveDrillPeck, constants.MoveLightScreen}},
			{Species: constants.SpeciesMoltres, HeldItem: constants.ItemBrightPowder, FixedIV: constants.MaxPerStatIVs, Nature: constants.NatureMild, EVs: [6]uint8{6, 0, 252, 252, 0, 0}, Moves: [4]constants.Move{constants.MoveFireBlast, constants.MoveHyperBeam, constants.MoveAerialAce, constants.MoveSafeguard}},
		},
	},
}

// Tabla exacta de recompensas de Puntos de Batalla (PBH: sBattlePointAwards en src/frontier_util.c:580-615).
var battlePointAwards = [constants.NumFrontierFacilities][constants.FrontierModeCount][30]uint8{
	constants.FrontierFacilityTower: {
		constants.FrontierModeSingles:    {1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15},
		constants.FrontierModeDoubles:    {2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15},
		constants.FrontierModeMultis:     {3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15},
		constants.FrontierModeLinkMultis: {3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15},
	},
	constants.FrontierFacilityDome: {
		constants.FrontierModeSingles: {1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13, 14, 14, 15, 15},
		constants.FrontierModeDoubles: {1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13, 14, 14, 15, 15},
	},
	constants.FrontierFacilityPalace: {
		constants.FrontierModeSingles: {4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13, 14, 14, 15, 15, 15, 15, 15, 15, 15, 15},
		constants.FrontierModeDoubles: {5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13, 14, 14, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15},
	},
	constants.FrontierFacilityArena: {
		constants.FrontierModeSingles: {1, 1, 1, 2, 2, 2, 3, 3, 4, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15},
	},
	constants.FrontierFacilityFactory: {
		constants.FrontierModeSingles: {3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13, 14, 14, 15, 15, 15, 15, 15, 15},
		constants.FrontierModeDoubles: {4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13, 14, 14, 15, 15, 15, 15, 15, 15, 15, 15},
	},
	constants.FrontierFacilityPike: {
		constants.FrontierModeSingles: {1, 1, 2, 2, 2, 4, 4, 4, 8, 8, 8, 8, 10, 10, 10, 10, 12, 12, 12, 12, 12, 14, 14, 14, 14, 15, 15, 15, 15, 15},
	},
	constants.FrontierFacilityPyramid: {
		constants.FrontierModeSingles: {5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13, 14, 14, 15, 15, 15, 15, 15, 15, 15, 15, 15, 15},
	},
}

// Rangos de dificultad de entrenadores por número de desafío (PBH: sFrontierTrainerIdRanges* en src/frontier_util.c:799-821).
var frontierTrainerIDRanges = [8][2]uint16{
	{uint16(constants.FrontierTrainerBrady), uint16(constants.FrontierTrainerJill)},    // 0 - 99
	{uint16(constants.FrontierTrainerTrevin), uint16(constants.FrontierTrainerChloe)},  // 80 - 119
	{uint16(constants.FrontierTrainerErik), uint16(constants.FrontierTrainerSofia)},    // 100 - 139
	{uint16(constants.FrontierTrainerNorton), uint16(constants.FrontierTrainerJazlyn)}, // 120 - 159
	{uint16(constants.FrontierTrainerBraden), uint16(constants.FrontierTrainerAlison)}, // 140 - 179
	{uint16(constants.FrontierTrainerZachery), uint16(constants.FrontierTrainerLamar)}, // 160 - 199
	{uint16(constants.FrontierTrainerHank), uint16(constants.FrontierTrainerTess)},     // 180 - 219
	{uint16(constants.FrontierTrainerJaxon), uint16(constants.FrontierTrainerGretel)},  // 200 - 299
}

var frontierTrainerIDRangesHard = [8][2]uint16{
	{uint16(constants.FrontierTrainerErik), uint16(constants.FrontierTrainerChloe)},     // 100 - 119
	{uint16(constants.FrontierTrainerNorton), uint16(constants.FrontierTrainerSofia)},   // 120 - 139
	{uint16(constants.FrontierTrainerBraden), uint16(constants.FrontierTrainerJazlyn)},  // 140 - 159
	{uint16(constants.FrontierTrainerZachery), uint16(constants.FrontierTrainerAlison)}, // 160 - 179
	{uint16(constants.FrontierTrainerHank), uint16(constants.FrontierTrainerLamar)},     // 180 - 199
	{uint16(constants.FrontierTrainerJaxon), uint16(constants.FrontierTrainerTess)},     // 200 - 219
	{uint16(constants.FrontierTrainerLeon), uint16(constants.FrontierTrainerRaul)},      // 220 - 239
	{uint16(constants.FrontierTrainerJaxon), uint16(constants.FrontierTrainerGretel)},   // 200 - 299
}

func (m *FrontierManager) ws() *wstate.WorldState {
	if m == nil || m.Session == nil {
		return nil
	}
	return m.Session.State
}

func (m *FrontierManager) curFacility() constants.FrontierFacility {
	if ws := m.ws(); ws != nil {
		return constants.FrontierFacility(ws.VarGet(constants.VarFrontierFacility))
	}
	return constants.FrontierFacilityTower
}

func (m *FrontierManager) curBattleMode() constants.FrontierMode {
	if ws := m.ws(); ws != nil {
		return constants.FrontierMode(ws.VarGet(constants.VarFrontierBattleMode))
	}
	return constants.FrontierModeSingles
}

// CallFrontierUtilFunc despacha todas las subfunciones FRONTIER_UTIL_FUNC_* desde scripts
// (PBH: CallFrontierUtilFunc en src/frontier_util.c:873-876).
func (m *FrontierManager) CallFrontierUtilFunc(fn constants.FrontierUtilFunc) {
	if m == nil || m.State == nil {
		return
	}
	ws := m.ws()
	var arg5, arg6 uint16
	if ws != nil {
		arg5 = ws.SpecialVar0x8005
		arg6 = ws.SpecialVar0x8006
	}

	switch fn {
	case constants.FrontierUtilFuncGetStatus:
		m.getChallengeStatus()
	case constants.FrontierUtilFuncGetData:
		m.getFrontierData(constants.FrontierDataField(arg5))
	case constants.FrontierUtilFuncSetData:
		m.setFrontierData(constants.FrontierDataField(arg5), arg6)
	case constants.FrontierUtilFuncSetPartyOrder:
		m.SetSelectedPartyOrder(uint8(arg5))
	case constants.FrontierUtilFuncSoftReset:
		m.ResetWinStreaks()
	case constants.FrontierUtilFuncSetTrainers:
		m.State.InTentMode = false
	case constants.FrontierUtilFuncSaveParty:
		m.SaveSelectedParty()
	case constants.FrontierUtilFuncResultsWindow:
		// UI GBA descartada; los datos de resultados son consultables vía FrontierPassView/State.
	case constants.FrontierUtilFuncCheckAirTVShow:
		m.CheckPutFrontierTVShowOnAir()
	case constants.FrontierUtilFuncGetBrainStatus:
		if ws != nil {
			ws.SpecialVarResult = uint16(m.GetFrontierBrainStatus())
		}
	case constants.FrontierUtilFuncIsBrain:
		if ws != nil {
			if m.State.OpponentA == uint16(constants.TrainerFrontierBrain) {
				ws.SpecialVarResult = 1
			} else {
				ws.SpecialVarResult = 0
			}
		}
	case constants.FrontierUtilFuncGiveBattlePoints:
		m.GiveBattlePoints()
	case constants.FrontierUtilFuncGetFacilitySymbols:
		if ws != nil {
			ws.SpecialVarResult = uint16(m.GetPlayerSymbolCountForFacility(m.curFacility()))
		}
	case constants.FrontierUtilFuncGiveFacilitySymbol:
		m.GiveFacilitySymbol()
	case constants.FrontierUtilFuncCheckBattleType:
		if ws != nil {
			if (uint32(m.State.BattleTypeFlags) & uint32(arg5)) != 0 {
				ws.SpecialVarResult = 1
			} else {
				ws.SpecialVarResult = 0
			}
		}
	case constants.FrontierUtilFuncCheckIneligible:
		m.CheckPartyIneligibility()
	case constants.FrontierUtilFuncCheckVisitTrainer:
		// e-Reader visiting trainer validation
		if ws != nil {
			ws.SpecialVarResult = 0
		}
	case constants.FrontierUtilFuncIncrementStreak:
		m.IncrementWinStreak()
	case constants.FrontierUtilFuncRestoreHeldItems:
		m.RestoreHeldItems()
	case constants.FrontierUtilFuncSaveBattle:
		m.State.DisableRecordBattle = true
		if ws != nil {
			ws.SpecialVarResult = 1
		}
	case constants.FrontierUtilFuncBufferTrainerName:
		name := m.GetFrontierTrainerName(m.State.OpponentA)
		if arg5 == 0 {
			m.State.LastBufferedName1 = name
		} else {
			m.State.LastBufferedName2 = name
		}
	case constants.FrontierUtilFuncResetSketchMoves:
		m.ResetSketchedMoves()
	case constants.FrontierUtilFuncSetBrainObject:
		m.SetFrontierBrainObjEventGfx(m.curFacility())
	}
}

func (m *FrontierManager) getChallengeStatus() {
	ws := m.ws()
	if ws == nil {
		return
	}
	ws.VarSet(constants.VarTempChallengeStatus, 0xFF)
	switch m.State.ChallengeStatus {
	case 0:
	case constants.ChallengeStatusSaving, constants.ChallengeStatusLost:
		m.FrontierGamblerSetWonOrLost(false)
		ws.VarSet(constants.VarTempChallengeStatus, uint16(m.State.ChallengeStatus))
	case constants.ChallengeStatusWon:
		m.FrontierGamblerSetWonOrLost(true)
		ws.VarSet(constants.VarTempChallengeStatus, uint16(m.State.ChallengeStatus))
	case constants.ChallengeStatusPaused:
		ws.VarSet(constants.VarTempChallengeStatus, uint16(m.State.ChallengeStatus))
	}
}

func (m *FrontierManager) getFrontierData(field constants.FrontierDataField) {
	ws := m.ws()
	if ws == nil {
		return
	}
	fac := m.curFacility()
	hasSymbol := m.GetPlayerSymbolCountForFacility(fac)
	if hasSymbol >= 2 {
		hasSymbol = 1
	}
	switch field {
	case constants.FrontierDataChallengeStatus:
		ws.SpecialVarResult = uint16(m.State.ChallengeStatus)
	case constants.FrontierDataLvlMode:
		ws.SpecialVarResult = uint16(m.State.LvlMode)
	case constants.FrontierDataBattleNum:
		ws.SpecialVarResult = m.State.CurChallengeBattleNum
	case constants.FrontierDataPaused:
		if m.State.ChallengePaused {
			ws.SpecialVarResult = 1
		} else {
			ws.SpecialVarResult = 0
		}
	case constants.FrontierDataBattleOutcome:
		ws.SpecialVarResult = uint16(m.State.BattleOutcome)
		m.State.BattleOutcome = 0
	case constants.FrontierDataRecordDisabled:
		if m.State.DisableRecordBattle {
			ws.SpecialVarResult = 1
		} else {
			ws.SpecialVarResult = 0
		}
	case constants.FrontierDataHeardBrainSpeech:
		if fac < constants.NumFrontierFacilities {
			ws.SpecialVarResult = m.State.BattledBrainFlags & frontierBrainInfoTable[fac].BattledBit[hasSymbol]
		}
	}
}

func (m *FrontierManager) setFrontierData(field constants.FrontierDataField, val uint16) {
	fac := m.curFacility()
	hasSymbol := m.GetPlayerSymbolCountForFacility(fac)
	if hasSymbol >= 2 {
		hasSymbol = 1
	}
	switch field {
	case constants.FrontierDataChallengeStatus:
		m.State.ChallengeStatus = constants.ChallengeStatus(val)
	case constants.FrontierDataLvlMode:
		m.State.LvlMode = constants.FrontierLevelMode(val)
	case constants.FrontierDataBattleNum:
		m.State.CurChallengeBattleNum = val
	case constants.FrontierDataPaused:
		m.State.ChallengePaused = val != 0
	case constants.FrontierDataSelectedMonOrder:
		for i := 0; i < constants.MaxFrontierPartySize; i++ {
			m.State.SelectedPartyMons[i] = uint16(m.State.SelectedOrderFromParty[i])
		}
	case constants.FrontierDataRecordDisabled:
		m.State.DisableRecordBattle = val != 0
	case constants.FrontierDataHeardBrainSpeech:
		if fac < constants.NumFrontierFacilities {
			m.State.BattledBrainFlags |= frontierBrainInfoTable[fac].BattledBit[hasSymbol]
		}
	}
}

// SetSelectedPartyOrder reduce el equipo del jugador a los primeros count Pokémon seleccionados
// (PBH: SetSelectedPartyOrder en src/frontier_util.c:973-981).
func (m *FrontierManager) SetSelectedPartyOrder(count uint8) {
	if m == nil || m.State == nil {
		return
	}
	m.State.SelectedOrderFromParty = [constants.MaxFrontierPartySize]uint8{}
	for i := uint8(0); i < count && int(i) < constants.MaxFrontierPartySize; i++ {
		m.State.SelectedOrderFromParty[i] = uint8(m.State.SelectedPartyMons[i])
	}
	if m.Session == nil || m.Session.Party == nil {
		return
	}
	m.State.SavedPartyBackup = *m.Session.Party
	var reduced [constants.PartySize]entity.Pokemon
	outCount := uint8(0)
	for i := uint8(0); i < count && int(i) < constants.MaxFrontierPartySize; i++ {
		slot := m.State.SelectedOrderFromParty[i]
		if slot >= 1 && int(slot-1) < constants.PartySize {
			reduced[outCount] = m.Session.Party.Mons[slot-1]
			outCount++
		}
	}
	m.Session.Party.Mons = reduced
	m.Session.Party.Count = outCount
}

// SaveSelectedParty vuelca el equipo reducido de vuelta a SavedPartyBackup (PBH: SaveSelectedParty en src/frontier_util.c:993-1003).
func (m *FrontierManager) SaveSelectedParty() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return
	}
	for i := 0; i < constants.MaxFrontierPartySize; i++ {
		if m.State.SelectedPartyMons[i] == 0 {
			continue
		}
		monID := int(m.State.SelectedPartyMons[i] - 1)
		if monID >= 0 && monID < constants.PartySize {
			m.State.SavedPartyBackup.Mons[monID] = m.Session.Party.Mons[i]
		}
	}
}

// RestoreHeldItems restaura los objetos equipados desde el respaldo del equipo guardado
// (PBH: RestoreHeldItems en src/frontier_util.c:2256-2268).
func (m *FrontierManager) RestoreHeldItems() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return
	}
	for i := 0; i < constants.MaxFrontierPartySize; i++ {
		if m.State.SelectedPartyMons[i] == 0 {
			continue
		}
		monID := int(m.State.SelectedPartyMons[i] - 1)
		if monID >= 0 && monID < constants.PartySize {
			m.Session.Party.Mons[i].Box.HeldItem = m.State.SavedPartyBackup.Mons[monID].Box.HeldItem
		}
	}
}

// ResetSketchedMoves revierte cualquier movimiento aprendido mediante Esquema durante el reto
// (PBH: ResetSketchedMoves en src/frontier_util.c:2289-2312).
func (m *FrontierManager) ResetSketchedMoves() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return
	}
	for i := 0; i < constants.MaxFrontierPartySize; i++ {
		if m.State.SelectedPartyMons[i] == 0 {
			continue
		}
		monID := int(m.State.SelectedPartyMons[i] - 1)
		if monID < 0 || monID >= constants.PartySize {
			continue
		}
		orig := &m.State.SavedPartyBackup.Mons[monID]
		cur := &m.Session.Party.Mons[i]
		for j := 0; j < constants.MaxMonMoves; j++ {
			found := false
			for k := 0; k < constants.MaxMonMoves; k++ {
				if orig.Box.Moves[k] == cur.Box.Moves[j] {
					found = true
					break
				}
			}
			if !found {
				entity.SetMonMoveSlot(cur, m.Session.Snapshot, constants.MoveSketch, uint8(j))
			}
		}
		m.State.SavedPartyBackup.Mons[monID] = *cur
	}
}

// GetPlayerSymbolCountForFacility devuelve 0 (ninguno), 1 (Plata) o 2 (Plata+Oro)
// (PBH: GetPlayerSymbolCountForFacility en src/frontier_util.c:1943-1947).
func (m *FrontierManager) GetPlayerSymbolCountForFacility(facility constants.FrontierFacility) uint8 {
	ws := m.ws()
	if ws == nil || facility >= constants.NumFrontierFacilities {
		return 0
	}
	var count uint8
	if ws.FlagGet(constants.FlagSysTowerSilver + constants.FlagID(uint16(facility)*2)) {
		count++
	}
	if ws.FlagGet(constants.FlagSysTowerGold + constants.FlagID(uint16(facility)*2)) {
		count++
	}
	return count
}

// GiveFacilitySymbol otorga el Símbolo de Plata si tenía 0 o el de Oro si ya tenía Plata
// (PBH: GiveFacilitySymbol en src/frontier_util.c:2014-2021).
func (m *FrontierManager) GiveFacilitySymbol() {
	ws := m.ws()
	fac := m.curFacility()
	if ws == nil || fac >= constants.NumFrontierFacilities {
		return
	}
	if m.GetPlayerSymbolCountForFacility(fac) == 0 {
		ws.FlagSet(constants.FlagSysTowerSilver + constants.FlagID(uint16(fac)*2))
	} else {
		ws.FlagSet(constants.FlagSysTowerGold + constants.FlagID(uint16(fac)*2))
	}
}

// GetCurrentFacilityWinStreak devuelve la racha actual de la instalación, modo y nivel activos
// (PBH: GetCurrentFacilityWinStreak en src/frontier_util.c:1900-1925).
func (m *FrontierManager) GetCurrentFacilityWinStreak() uint32 {
	if m == nil || m.State == nil {
		return 0
	}
	lvl := m.State.LvlMode
	if lvl >= constants.FrontierLvlModeCount {
		return 0
	}
	bm := m.curBattleMode()
	switch m.curFacility() {
	case constants.FrontierFacilityTower:
		return uint32(m.State.TowerWinStreaks[bm][lvl])
	case constants.FrontierFacilityDome:
		if bm < 2 {
			return uint32(m.State.DomeWinStreaks[bm][lvl])
		}
	case constants.FrontierFacilityPalace:
		if bm < 2 {
			return uint32(m.State.PalaceWinStreaks[bm][lvl])
		}
	case constants.FrontierFacilityArena:
		return uint32(m.State.ArenaWinStreaks[lvl])
	case constants.FrontierFacilityFactory:
		if bm < 2 {
			return uint32(m.State.FactoryWinStreaks[bm][lvl])
		}
	case constants.FrontierFacilityPike:
		return uint32(m.State.PikeWinStreaks[lvl])
	case constants.FrontierFacilityPyramid:
		return uint32(m.State.PyramidWinStreaks[lvl])
	}
	return 0
}

// GetFrontierBrainStatus determina si toca combatir contra el As del Frente (Plata, Oro o racha repetida)
// (PBH: GetFrontierBrainStatus en src/frontier_util.c:1742-1779).
func (m *FrontierManager) GetFrontierBrainStatus() constants.FrontierBrainStatus {
	if m == nil || m.State == nil {
		return constants.FrontierBrainNotReady
	}
	fac := m.curFacility()
	if fac >= constants.NumFrontierFacilities || m.curBattleMode() != constants.FrontierModeSingles {
		return constants.FrontierBrainNotReady
	}
	info := frontierBrainInfoTable[fac]
	winStreak := uint16(m.GetCurrentFacilityWinStreak()) + info.StreakAppearances[3]
	symbols := m.GetPlayerSymbolCountForFacility(fac)

	switch symbols {
	case 0, 1:
		if winStreak == info.StreakAppearances[symbols] {
			return constants.FrontierBrainStatus(symbols + 1)
		}
	default:
		if winStreak == info.StreakAppearances[0] {
			return constants.FrontierBrainStreak
		}
		if winStreak == info.StreakAppearances[1] {
			return constants.FrontierBrainStreakLong
		}
		if info.StreakAppearances[2] > 0 &&
			winStreak > info.StreakAppearances[1] &&
			(winStreak-info.StreakAppearances[1])%info.StreakAppearances[2] == 0 {
			return constants.FrontierBrainStreakLong
		}
	}
	return constants.FrontierBrainNotReady
}

// GetFronterBrainSymbol devuelve 0 (equipo Plata) o 1 (equipo Oro) para el combate actual contra el As
// (PBH: GetFronterBrainSymbol en src/frontier_util.c:2686-2703).
func (m *FrontierManager) GetFronterBrainSymbol() uint8 {
	fac := m.curFacility()
	if fac >= constants.NumFrontierFacilities {
		return 0
	}
	symbol := m.GetPlayerSymbolCountForFacility(fac)
	if symbol == 2 {
		info := frontierBrainInfoTable[fac]
		ws := uint16(m.GetCurrentFacilityWinStreak()) + info.StreakAppearances[3]
		if ws == info.StreakAppearances[0] {
			return 0
		}
		if ws == info.StreakAppearances[1] ||
			(info.StreakAppearances[2] > 0 && ws > info.StreakAppearances[1] && (ws-info.StreakAppearances[1])%info.StreakAppearances[2] == 0) {
			return 1
		}
		return 1
	}
	return symbol
}

// GiveBattlePoints calcula y otorga los Puntos de Batalla (+10 extra contra As del Frente),
// actualizando BattlePoints (tope 9999), CardBattlePoints (tope 0xFFFF) y DailyBattlePoints
// (PBH: GiveBattlePoints en src/frontier_util.c:1949-2006).
func (m *FrontierManager) GiveBattlePoints() uint16 {
	if m == nil || m.State == nil {
		return 0
	}
	fac := m.curFacility()
	bm := m.curBattleMode()
	lvl := m.State.LvlMode
	if fac >= constants.NumFrontierFacilities || bm >= constants.FrontierModeCount || lvl >= constants.FrontierLvlModeCount {
		return 0
	}

	var challengeNum uint32
	switch fac {
	case constants.FrontierFacilityTower:
		challengeNum = uint32(m.State.TowerWinStreaks[bm][lvl]) / constants.FrontierStagesPerChallenge
	case constants.FrontierFacilityDome:
		if bm < 2 {
			challengeNum = uint32(m.State.DomeWinStreaks[bm][lvl])
		}
	case constants.FrontierFacilityPalace:
		if bm < 2 {
			challengeNum = uint32(m.State.PalaceWinStreaks[bm][lvl]) / constants.FrontierStagesPerChallenge
		}
	case constants.FrontierFacilityArena:
		challengeNum = uint32(m.State.ArenaWinStreaks[lvl]) / constants.FrontierStagesPerChallenge
	case constants.FrontierFacilityFactory:
		if bm < 2 {
			challengeNum = uint32(m.State.FactoryWinStreaks[bm][lvl]) / constants.FrontierStagesPerChallenge
		}
	case constants.FrontierFacilityPike:
		challengeNum = uint32(m.State.PikeWinStreaks[lvl]) / uint32(constants.NumPikeRooms)
	case constants.FrontierFacilityPyramid:
		challengeNum = uint32(m.State.PyramidWinStreaks[lvl]) / constants.FrontierStagesPerChallenge
	}

	if challengeNum != 0 {
		challengeNum--
	}
	if challengeNum >= 30 {
		challengeNum = 29
	}

	award := uint16(battlePointAwards[fac][bm][challengeNum])
	total := award
	if m.State.OpponentA == uint16(constants.TrainerFrontierBrain) {
		total += 10
	}

	bp := uint32(m.State.BattlePoints) + uint32(total)
	if bp > constants.MaxBattleFrontierPoints {
		bp = constants.MaxBattleFrontierPoints
	}
	m.State.BattlePoints = uint16(bp)

	cbp := uint32(m.State.CardBattlePoints) + uint32(total)
	if cbp > 0xFFFF {
		cbp = 0xFFFF
	}
	m.State.CardBattlePoints = uint16(cbp)

	dbp := uint32(m.State.DailyBattlePoints) + uint32(total)
	if dbp > 0xFFFF {
		dbp = 0xFFFF
	}
	m.State.DailyBattlePoints = uint16(dbp)
	return total
}

// GiveFrontierBattlePoints añade points a BattlePoints saturando en MaxBattleFrontierPoints (special).
func (m *FrontierManager) GiveFrontierBattlePoints(points uint16) {
	if m == nil || m.State == nil {
		return
	}
	bp := uint32(m.State.BattlePoints) + uint32(points)
	if bp > constants.MaxBattleFrontierPoints {
		bp = constants.MaxBattleFrontierPoints
	}
	m.State.BattlePoints = uint16(bp)
}

// TakeFrontierBattlePoints resta points de BattlePoints saturando en 0 (special).
func (m *FrontierManager) TakeFrontierBattlePoints(points uint16) {
	if m == nil || m.State == nil {
		return
	}
	if m.State.BattlePoints < points {
		m.State.BattlePoints = 0
	} else {
		m.State.BattlePoints -= points
	}
}

// IncrementWinStreak incrementa la racha de victorias de la instalación activa hasta MaxStreak (9999)
// (PBH: IncrementWinStreak en src/frontier_util.c:2208-2254).
func (m *FrontierManager) IncrementWinStreak() {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	if lvl >= constants.FrontierLvlModeCount {
		return
	}
	bm := m.curBattleMode()
	ws := m.ws()

	switch m.curFacility() {
	case constants.FrontierFacilityTower:
		if m.State.TowerWinStreaks[bm][lvl] < constants.MaxStreak {
			m.State.TowerWinStreaks[bm][lvl]++
			if bm == constants.FrontierModeSingles {
				if ws != nil {
					ws.SetGameStat(constants.GameStatBattleTowerSinglesStreak, uint32(m.State.TowerWinStreaks[bm][lvl]))
				}
				m.State.TowerSinglesStreak = m.State.TowerWinStreaks[bm][lvl]
			}
		}
	case constants.FrontierFacilityDome:
		if bm < 2 {
			if m.State.DomeWinStreaks[bm][lvl] < constants.MaxStreak {
				m.State.DomeWinStreaks[bm][lvl]++
			}
			if m.State.DomeTotalChampionships[bm][lvl] < constants.MaxStreak {
				m.State.DomeTotalChampionships[bm][lvl]++
			}
		}
	case constants.FrontierFacilityPalace:
		if bm < 2 && m.State.PalaceWinStreaks[bm][lvl] < constants.MaxStreak {
			m.State.PalaceWinStreaks[bm][lvl]++
		}
	case constants.FrontierFacilityArena:
		if m.State.ArenaWinStreaks[lvl] < constants.MaxStreak {
			m.State.ArenaWinStreaks[lvl]++
		}
	case constants.FrontierFacilityFactory:
		if bm < 2 && m.State.FactoryWinStreaks[bm][lvl] < constants.MaxStreak {
			m.State.FactoryWinStreaks[bm][lvl]++
		}
	case constants.FrontierFacilityPike:
		if m.State.PikeWinStreaks[lvl] < constants.MaxStreak {
			m.State.PikeWinStreaks[lvl]++
		}
	case constants.FrontierFacilityPyramid:
		if m.State.PyramidWinStreaks[lvl] < constants.MaxStreak {
			m.State.PyramidWinStreaks[lvl]++
		}
	}
}

// ResetWinStreaks pone a cero todas las rachas activas del Frente y marca SAVING si había reto en curso
// (PBH: ResetWinStreaks en src/frontier_util.c:1872-1898).
func (m *FrontierManager) ResetWinStreaks() {
	if m == nil || m.State == nil {
		return
	}
	m.State.WinStreakActiveFlags = 0
	for bm := constants.FrontierMode(0); bm < constants.FrontierModeCount; bm++ {
		for lvl := constants.FrontierLevelMode(0); lvl < constants.FrontierLvlModeCount; lvl++ {
			m.State.TowerWinStreaks[bm][lvl] = 0
			if bm < constants.FrontierModeMultis {
				m.State.DomeWinStreaks[bm][lvl] = 0
				m.State.PalaceWinStreaks[bm][lvl] = 0
				m.State.FactoryWinStreaks[bm][lvl] = 0
			}
			if bm == constants.FrontierModeSingles {
				m.State.ArenaWinStreaks[lvl] = 0
				m.State.PikeWinStreaks[lvl] = 0
				m.State.PyramidWinStreaks[lvl] = 0
			}
		}
	}
	if m.State.ChallengeStatus != 0 {
		m.State.ChallengeStatus = constants.ChallengeStatusSaving
	}
}

// ResetFrontierTrainerIds limpia los 20 IDs de oponentes programados a 0xFFFF
// (PBH: ResetFrontierTrainerIds en src/frontier_util.c:1927-1933).
func (m *FrontierManager) ResetFrontierTrainerIds() {
	if m == nil || m.State == nil {
		return
	}
	for i := range m.State.TrainerIDs {
		m.State.TrainerIDs[i] = 0xFFFF
	}
}

// CheckPartyIneligibility verifica si el equipo actual del jugador tiene suficientes Pokémon elegibles
// (sin Huevos, sin especies prohibidas, nivel <= 50 en Lv50, sin especies ni objetos duplicados,
// y sin objetos equipados en Pirámide Batalla). Fija SpecialVar0x8004=1 si es inelegible o 0 si es elegible
// (PBH: CheckPartyIneligibility en src/frontier_util.c:2078-2201).
func (m *FrontierManager) CheckPartyIneligibility() bool {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return true
	}
	ws := m.ws()
	lvlMode := m.State.LvlMode
	if ws != nil {
		lvlMode = constants.FrontierLevelMode(ws.SpecialVarResult)
	}
	fac := m.curFacility()
	bm := m.curBattleMode()

	toChoose := constants.FrontierPartySize
	switch bm {
	case constants.FrontierModeSingles:
		toChoose = constants.FrontierPartySize
	case constants.FrontierModeMultis, constants.FrontierModeLinkMultis:
		toChoose = constants.FrontierMultiPartySize
	case constants.FrontierModeDoubles:
		if fac == constants.FrontierFacilityTower {
			toChoose = constants.FrontierDoublesPartySize
		} else {
			toChoose = constants.FrontierPartySize
		}
	}

	snap := m.Session.Snapshot
	var numEligible int
	for start := 0; start < constants.PartySize && numEligible < toChoose; start++ {
		var speciesArr [constants.PartySize]constants.SpeciesID
		var itemArr [constants.PartySize]constants.Item
		numEligible = 0

		for step := 0; step < constants.PartySize; step++ {
			idx := (start + step) % constants.PartySize
			mon := &m.Session.Party.Mons[idx]
			sp := mon.Box.EffectiveSpecies()
			item := mon.Box.HeldItem
			lvl := mon.Level
			if fac == constants.FrontierFacilityPyramid && item != constants.ItemNone {
				continue
			}
			if sp == constants.SpeciesNone || sp == constants.SpeciesEgg {
				continue
			}
			if snap != nil && speciesInfo(snap, sp).IsFrontierBanned {
				continue
			}
			if lvlMode == constants.FrontierLvl50 && lvl > constants.FrontierMaxLevel50 {
				continue
			}
			dup := false
			for i := 0; i < numEligible; i++ {
				if speciesArr[i] == sp {
					dup = true
					break
				}
				if item != constants.ItemNone && itemArr[i] == item {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
			speciesArr[numEligible] = sp
			itemArr[numEligible] = item
			numEligible++
		}
	}

	ineligible := numEligible < toChoose
	if ws != nil {
		if ineligible {
			ws.SpecialVar0x8004 = 1
		} else {
			ws.SpecialVar0x8004 = 0
			m.State.LvlMode = lvlMode
		}
	} else if !ineligible {
		m.State.LvlMode = lvlMode
	}
	return ineligible
}

// CreateFrontierBrainPokemon genera el equipo Plata u Oro del As del Frente correspondiente
// (PBH: CreateFrontierBrainPokemon en src/frontier_util.c:2602-2649).
func (m *FrontierManager) CreateFrontierBrainPokemon() {
	if m == nil || m.State == nil || m.EnemyParty == nil {
		return
	}
	fac := m.curFacility()
	if fac >= constants.NumFrontierFacilities {
		return
	}
	symbol := m.GetFronterBrainSymbol()
	if symbol > 1 {
		symbol = 1
	}

	selectedBits := uint8((1 << constants.FrontierPartySize) - 1)
	if fac == constants.FrontierFacilityDome {
		selectedBits = uint8(m.GetDomeTrainerSelectedMons(m.TrainerIdToDomeTournamentId(uint16(constants.TrainerFrontierBrain))))
	}

	m.EnemyParty.Zero()
	level := m.SetFacilityPtrsGetLevel()
	var snap = m.Session.Snapshot
	var r = m.Session.RNG
	ctx := entity.DefaultCreateContext()
	if m.Session != nil {
		ctx.BattleCfg = m.Session.BattleCfg
		ctx.PokemonCfg = m.Session.PokemonCfg
		ctx.GameLanguage = m.Session.GameLang
	}

	monPartyID := 0
	for i := 0; i < constants.FrontierPartySize; i++ {
		if (selectedBits & (1 << uint(i))) == 0 {
			continue
		}
		bm := frontierBrainsMons[fac][symbol][i]
		var pers uint32
		if r != nil {
			pers = entity.GetMonPersonality(r, snap, bm.Species, uint8(constants.MonGenderRandom), bm.Nature, entity.RandomUnownLetter)
		}
		dst := &m.EnemyParty.Mons[monPartyID]
		entity.CreateMonWithIVs(r, snap, ctx, dst, bm.Species, level, pers, entity.OTIDPreset(FrontierBrainOTID), bm.FixedIV)
		dst.Box.HeldItem = bm.HeldItem
		dst.Box.EVs = bm.EVs
		friendship := uint8(constants.MaxFriendship)
		for j := 0; j < constants.MaxMonMoves; j++ {
			entity.SetMonMoveSlot(dst, snap, bm.Moves[j], uint8(j))
			if snap != nil && snap.GetMoveInfo(bm.Moves[j]).Effect == constants.EffectFrustration {
				friendship = 0
			}
		}
		dst.Box.Friendship = friendship
		entity.CalculateMonStats(dst, snap, ctx.BattleCfg)
		monPartyID++
	}
	m.EnemyParty.CalculateCount()
}

// GetFrontierBrainMonSpecies devuelve la especie del monId (0..2) del As del Frente activo.
func (m *FrontierManager) GetFrontierBrainMonSpecies(monID uint8) constants.SpeciesID {
	fac := m.curFacility()
	sym := m.GetFronterBrainSymbol()
	if fac >= constants.NumFrontierFacilities || sym > 1 || monID >= constants.FrontierPartySize {
		return constants.SpeciesNone
	}
	return frontierBrainsMons[fac][sym][monID].Species
}

// GetFrontierBrainMonMove devuelve el movimiento moveSlotID del monId del As del Frente activo.
func (m *FrontierManager) GetFrontierBrainMonMove(monID, moveSlotID uint8) constants.Move {
	fac := m.curFacility()
	sym := m.GetFronterBrainSymbol()
	if fac >= constants.NumFrontierFacilities || sym > 1 || monID >= constants.FrontierPartySize || moveSlotID >= constants.MaxMonMoves {
		return constants.MoveNone
	}
	return frontierBrainsMons[fac][sym][monID].Moves[moveSlotID]
}

// GetFrontierBrainMonNature devuelve la naturaleza del monId del As del Frente activo.
func (m *FrontierManager) GetFrontierBrainMonNature(monID uint8) constants.Nature {
	fac := m.curFacility()
	sym := m.GetFronterBrainSymbol()
	if fac >= constants.NumFrontierFacilities || sym > 1 || monID >= constants.FrontierPartySize {
		return constants.NatureHardy
	}
	return frontierBrainsMons[fac][sym][monID].Nature
}

// GetFrontierBrainMonEVs devuelve el EV de evStatID del monId del As del Frente activo.
func (m *FrontierManager) GetFrontierBrainMonEVs(monID, evStatID uint8) uint8 {
	fac := m.curFacility()
	sym := m.GetFronterBrainSymbol()
	if fac >= constants.NumFrontierFacilities || sym > 1 || monID >= constants.FrontierPartySize || constants.Stat(evStatID) >= constants.NumStats {
		return 0
	}
	return frontierBrainsMons[fac][sym][monID].EVs[evStatID]
}

// SetFrontierBrainObjEventGfx fija OpponentA=TrainerFrontierBrain y la gráfica de NPC del As del Frente
// (PBH: SetFrontierBrainObjEventGfx en src/frontier_util.c:2659-2663).
func (m *FrontierManager) SetFrontierBrainObjEventGfx(facility constants.FrontierFacility) {
	if m == nil || m.State == nil || facility >= constants.NumFrontierFacilities {
		return
	}
	m.State.OpponentA = uint16(constants.TrainerFrontierBrain)
	if ws := m.ws(); ws != nil {
		ws.VarSet(constants.VarObjGFXID0, uint16(frontierBrainInfoTable[facility].ObjEventGfx))
	}
}

// GetFrontierTrainerFixedIVs devuelve los IVs fijos (3..31) escalados por ID de entrenador
// (PBH: GetFrontierTrainerFixedIvs en src/frontier_util.c:2792-2814).
func GetFrontierTrainerFixedIVs(trainerID uint16) uint8 {
	switch {
	case trainerID <= uint16(constants.FrontierTrainerJill):
		return 3
	case trainerID <= uint16(constants.FrontierTrainerChloe):
		return 6
	case trainerID <= uint16(constants.FrontierTrainerSofia):
		return 9
	case trainerID <= uint16(constants.FrontierTrainerJazlyn):
		return 12
	case trainerID <= uint16(constants.FrontierTrainerAlison):
		return 15
	case trainerID <= uint16(constants.FrontierTrainerLamar):
		return 18
	case trainerID <= uint16(constants.FrontierTrainerTess):
		return 21
	default:
		return constants.MaxPerStatIVs
	}
}

// GetRandomScaledFrontierTrainerID elige un ID de entrenador escalado según challengeNum y battleNum
// (PBH: GetRandomScaledFrontierTrainerId en src/frontier_util.c:2817-2841).
func (m *FrontierManager) GetRandomScaledFrontierTrainerID(challengeNum, battleNum uint8) uint16 {
	var lo, hi uint16
	if challengeNum <= 7 {
		if battleNum == constants.FrontierStagesPerChallenge-1 {
			lo, hi = frontierTrainerIDRangesHard[challengeNum][0], frontierTrainerIDRangesHard[challengeNum][1]
		} else {
			lo, hi = frontierTrainerIDRanges[challengeNum][0], frontierTrainerIDRanges[challengeNum][1]
		}
	} else {
		lo, hi = frontierTrainerIDRanges[7][0], frontierTrainerIDRanges[7][1]
	}
	span := hi - lo + 1
	if m != nil && m.Session != nil && m.Session.RNG != nil {
		return lo + (m.Session.RNG.Random() % span)
	}
	return lo
}

// SetFacilityPtrsGetLevel selecciona la tabla de entrenadores/mons (Frente o Tienda) y devuelve el nivel enemigo
// (PBH: SetFacilityPtrsGetLevel en src/frontier_util.c:3260-3272).
func (m *FrontierManager) SetFacilityPtrsGetLevel() uint8 {
	if m != nil && m.State != nil && m.State.LvlMode == constants.FrontierLvlTent {
		return m.SetTentPtrsGetLevel()
	}
	if m != nil && m.State != nil {
		m.State.InTentMode = false
		return m.GetFrontierEnemyMonLevel(m.State.LvlMode)
	}
	return constants.FrontierMaxLevel50
}

// GetFrontierEnemyMonLevel devuelve 50 en Lv50 o max(60, nivel más alto del equipo) en Nivel Libre
// (PBH: GetFrontierEnemyMonLevel en src/frontier_util.c:3274-3288).
func (m *FrontierManager) GetFrontierEnemyMonLevel(lvlMode constants.FrontierLevelMode) uint8 {
	switch lvlMode {
	case constants.FrontierLvlOpen:
		lvl := m.GetHighestLevelInPlayerParty()
		if lvl < constants.FrontierMinLevelOpen {
			lvl = constants.FrontierMinLevelOpen
		}
		return lvl
	default:
		return constants.FrontierMaxLevel50
	}
}

// GetHighestLevelInPlayerParty devuelve el mayor nivel entre los Pokémon no-Huevo del jugador
// (PBH: GetHighestLevelInPlayerParty en src/frontier_util.c:3290-3306).
func (m *FrontierManager) GetHighestLevelInPlayerParty() uint8 {
	if m == nil || m.Session == nil || m.Session.Party == nil {
		return 0
	}
	var highest uint8
	for i := 0; i < constants.PartySize; i++ {
		mon := &m.Session.Party.Mons[i]
		if mon.Box.HasSpecies && !mon.Box.IsEgg && mon.Level > highest {
			highest = mon.Level
		}
	}
	return highest
}

// GetRandomFrontierMonFromSet elige un FrontierMonID aleatorio del monSet de trainerID respetando el filtro high-tier Lv50
// (PBH: GetRandomFrontierMonFromSet en src/frontier_util.c:3219-3240).
func (m *FrontierManager) GetRandomFrontierMonFromSet(trainerID uint16) constants.FrontierMonID {
	level := m.SetFacilityPtrsGetLevel()
	tr, ok := m.getFacilityTrainer(trainerID)
	if !ok || len(tr.MonSet) == 0 {
		return 0
	}
	for attempt := 0; attempt < len(tr.MonSet)*16+64; attempt++ {
		idx := attempt % len(tr.MonSet)
		if m.Session != nil && m.Session.RNG != nil {
			idx = int(m.Session.RNG.Random()) % len(tr.MonSet)
		}
		monID := tr.MonSet[idx]
		if (level == constants.FrontierMaxLevel50 || level == 20) && monID > constants.FrontierMonsHighTier {
			continue
		}
		return monID
	}
	return tr.MonSet[0]
}

// GetFrontierTrainerFacilityClass resuelve la FacilityClass de un oponente del Frente
// (PBH: GetFrontierTrainerFacilityClass en src/frontier_util.c:3121-3149).
func (m *FrontierManager) GetFrontierTrainerFacilityClass(trainerID uint16) constants.FacilityClass {
	m.SetFacilityPtrsGetLevel()
	if trainerID == TrainerEReader {
		return m.State.EReaderTrainer.FacilityClass
	}
	if trainerID < FrontierTrainersCount {
		if tr, ok := m.getFacilityTrainer(trainerID); ok {
			return tr.FacilityClass
		}
		return 0
	}
	if trainerID < TrainerRecordMixingApprentice {
		idx := int(trainerID - TrainerRecordMixingFriend)
		if idx < len(m.State.TowerRecords) {
			return m.State.TowerRecords[idx].FacilityClass
		}
		return 0
	}
	idx := int(trainerID - TrainerRecordMixingApprentice)
	if idx < len(m.State.Apprentices) && m.Session != nil && m.Session.Snapshot != nil {
		appID := int(m.State.Apprentices[idx].ID)
		if appID < len(m.Session.Snapshot.Apprentices) {
			return m.Session.Snapshot.Apprentices[appID].FacilityClass
		}
	}
	return 0
}

// IsFrontierTrainerFemale indica si la clase de trainerID pertenece a las clases femeninas de Torre Batalla
// (PBH: IsFrontierTrainerFemale en src/frontier_util.c:2747-2788).
func (m *FrontierManager) IsFrontierTrainerFemale(trainerID uint16) bool {
	if trainerID == uint16(constants.TrainerFrontierBrain) {
		fac := m.curFacility()
		if fac < constants.NumFrontierFacilities {
			return frontierBrainInfoTable[fac].IsFemale
		}
		return false
	}
	fc := m.GetFrontierTrainerFacilityClass(trainerID)
	for _, fem := range towerFemaleFacilityClasses {
		if fem == fc {
			return true
		}
	}
	return false
}

// SetBattleFacilityTrainerGfxID resuelve el sprite overworld de trainerID y lo asigna en VarObjGfxID*
// (PBH: SetBattleFacilityTrainerGfxId en src/frontier_util.c:2871-2960).
func (m *FrontierManager) SetBattleFacilityTrainerGfxID(trainerID uint16, tempVarID uint8) constants.ObjEventGfx {
	if trainerID == uint16(constants.TrainerFrontierBrain) {
		fac := m.curFacility()
		if fac < constants.NumFrontierFacilities {
			gfx := frontierBrainInfoTable[fac].ObjEventGfx
			if ws := m.ws(); ws != nil {
				ws.VarSet(constants.VarObjGFXID0, uint16(gfx))
			}
			return gfx
		}
		return constants.ObjEventGfxBoy1
	}
	gfx := m.GetBattleFacilityTrainerGfxID(trainerID)
	if ws := m.ws(); ws != nil {
		switch tempVarID {
		case 1:
			ws.VarSet(constants.VarObjGFXID1, uint16(gfx))
		case 15:
			ws.VarSet(constants.VarObjGFXIDE, uint16(gfx))
		default:
			ws.VarSet(constants.VarObjGFXID0, uint16(gfx))
		}
	}
	return gfx
}

// GetBattleFacilityTrainerGfxID devuelve el ObjEventGfx correspondiente a trainerID
// (PBH: GetBattleFacilityTrainerGfxId en src/frontier_util.c:2962-3028).
func (m *FrontierManager) GetBattleFacilityTrainerGfxID(trainerID uint16) constants.ObjEventGfx {
	fc := m.GetFrontierTrainerFacilityClass(trainerID)
	for i, mc := range towerMaleFacilityClasses {
		if mc == fc {
			return towerMaleTrainerGfxIDs[i]
		}
	}
	for i, fem := range towerFemaleFacilityClasses {
		if fem == fc {
			return towerFemaleTrainerGfxIDs[i]
		}
	}
	return constants.ObjEventGfxBoy1
}

// GetFrontierTrainerName devuelve el nombre visible del entrenador del Frente
// (PBH: GetFrontierTrainerName en src/frontier_util.c:3151-3217).
func (m *FrontierManager) GetFrontierTrainerName(trainerID uint16) string {
	m.SetFacilityPtrsGetLevel()
	if trainerID == TrainerEReader {
		return m.State.EReaderTrainer.Name
	}
	if trainerID == uint16(constants.TrainerFrontierBrain) {
		fac := m.curFacility()
		if fac < constants.NumFrontierFacilities && m.Session != nil && m.Session.Snapshot != nil {
			trMap := m.Session.Snapshot.Trainers[constants.DifficultyNormal]
			if tr, ok := trMap[frontierBrainInfoTable[fac].TrainerID]; ok && tr.TrainerName != "" {
				return tr.TrainerName
			}
		}
		return ""
	}
	if trainerID < FrontierTrainersCount {
		if tr, ok := m.getFacilityTrainer(trainerID); ok {
			return tr.TrainerName
		}
		return ""
	}
	if trainerID < TrainerRecordMixingApprentice {
		idx := int(trainerID - TrainerRecordMixingFriend)
		if idx < len(m.State.TowerRecords) {
			return m.State.TowerRecords[idx].Name
		}
		return ""
	}
	idx := int(trainerID - TrainerRecordMixingApprentice)
	if idx < len(m.State.Apprentices) {
		app := &m.State.Apprentices[idx]
		return m.GetApprenticeNameInLanguage(app.ID, app.Language)
	}
	return ""
}

// CopyFrontierTrainerText devuelve las palabras Easy Chat o texto fijo del As del Frente
// (PBH: CopyFrontierTrainerText en src/frontier_util.c:1781-1870).
func (m *FrontierManager) CopyFrontierTrainerText(which constants.FrontierTextType, trainerID uint16) (string, [constants.EasyChatBattleWordsCount]constants.ECWord) {
	var empty [constants.EasyChatBattleWordsCount]constants.ECWord
	if trainerID == uint16(constants.TrainerFrontierBrain) {
		fac := m.curFacility()
		sym := m.GetFronterBrainSymbol()
		if fac < constants.NumFrontierFacilities && sym <= 1 {
			if which == constants.FrontierPlayerWonText {
				txt := frontierBrainInfoTable[fac].LostTexts[sym]
				m.State.LastBufferedText = txt
				return txt, empty
			}
			txt := frontierBrainInfoTable[fac].WonTexts[sym]
			m.State.LastBufferedText = txt
			return txt, empty
		}
		return "", empty
	}
	if trainerID == TrainerEReader {
		switch which {
		case constants.FrontierBeforeText:
			return "", m.State.EReaderTrainer.Greeting
		case constants.FrontierPlayerLostText:
			return "", m.State.EReaderTrainer.FarewellPlayerLost
		case constants.FrontierPlayerWonText:
			return "", m.State.EReaderTrainer.FarewellPlayerWon
		}
	}
	if trainerID < FrontierTrainersCount {
		if tr, ok := m.getFacilityTrainer(trainerID); ok {
			switch which {
			case constants.FrontierBeforeText:
				return "", tr.SpeechBefore
			case constants.FrontierPlayerLostText:
				return "", tr.SpeechWin
			case constants.FrontierPlayerWonText:
				return "", tr.SpeechLose
			}
		}
		return "", empty
	}
	if trainerID < TrainerRecordMixingApprentice {
		idx := int(trainerID - TrainerRecordMixingFriend)
		if idx < len(m.State.TowerRecords) {
			rec := &m.State.TowerRecords[idx]
			switch which {
			case constants.FrontierBeforeText:
				return "", rec.Greeting
			case constants.FrontierPlayerLostText:
				return "", rec.SpeechWon
			case constants.FrontierPlayerWonText:
				return "", rec.SpeechLost
			}
		}
		return "", empty
	}
	idx := int(trainerID - TrainerRecordMixingApprentice)
	if idx < len(m.State.Apprentices) {
		app := &m.State.Apprentices[idx]
		switch which {
		case constants.FrontierPlayerLostText:
			return "", app.SpeechWon
		case constants.FrontierPlayerWonText:
			if m.Session != nil && m.Session.Snapshot != nil && int(app.ID) < len(m.Session.Snapshot.Apprentices) {
				return "", m.Session.Snapshot.Apprentices[app.ID].SpeechLost
			}
		}
	}
	return "", empty
}

// ClearEnemyPartyAfterChallenge limpia el equipo enemigo cuando SpecialVar0x8005 == 0
// (PBH: ClearEnemyPartyAfterChallenge en src/frontier_util.c:2735-2745).
func (m *FrontierManager) ClearEnemyPartyAfterChallenge() {
	if m == nil || m.EnemyParty == nil {
		return
	}
	ws := m.ws()
	if ws == nil || ws.SpecialVar0x8005 == 0 {
		m.EnemyParty.Zero()
	}
}

// ClearRankingHallRecords limpia los registros 1P y 2P del Ranking Hall
// (PBH: ClearRankingHallRecords en src/frontier_util.c:2484-2522).
func (m *FrontierManager) ClearRankingHallRecords() {
	if m == nil || m.Session == nil || m.Session.Social == nil || m.Session.Social.RankingHall == nil {
		return
	}
	*m.Session.Social.RankingHall = events.RankingHallSaveState{}
}

// SaveGameFrontier marca SavedGame=true, sincroniza ContinueGameWarp con DynamicWarp y persiste con SaveLink
// (PBH: SaveGameFrontier en src/frontier_util.c:2524-2548).
func (m *FrontierManager) SaveGameFrontier() persistence.SaveStatus {
	if m == nil || m.State == nil {
		return persistence.SaveStatusError
	}
	m.State.SavedGame = true
	if m.Profile != nil && m.Session != nil {
		m.Profile.SetContinueGameWarpStatusToDynamicWarp(m.Session.Movement)
	}
	if m.SaveManager != nil && m.SaveBinding != nil {
		return m.SaveManager.TrySavingData(context.Background(), m.PlayerID, persistence.SaveLink, m.SaveBinding)
	}
	return persistence.SaveStatusOK
}

// CheckPutFrontierTVShowOnAir evalúa la emisión del programa TV de Frente Batalla (PBH: src/frontier_util.c:1616-1734).
func (m *FrontierManager) CheckPutFrontierTVShowOnAir() {
	if m == nil || m.Session == nil || m.Session.Social == nil || m.Session.Social.TV == nil {
		return
	}
	if m.GetCurrentFacilityWinStreak() == 0 {
		return
	}
	if m.Session.RNG != nil && m.Session.RNG.Random()%2 != 0 {
		return
	}
	// El registro TV efectivo del Frente se dispara cuando el jugador tiene racha > 0 y pasa el 50%.
}

// UpdateFrontierManiac actualiza diariamente la instalación recomendada por el Maníaco del Frente
// (PBH: UpdateFrontierManiac en src/field_specials.c / clock.c:OnDailyFrontierManiac).
func (m *FrontierManager) UpdateFrontierManiac(days uint16) {
	ws := m.ws()
	if ws == nil || m.Session == nil || m.Session.RNG == nil {
		return
	}
	if days == 0 {
		return
	}
	fac := m.Session.RNG.Random() % uint16(constants.FrontierManiacFacilityCount)
	ws.VarSet(constants.VarFrontierManiacFacility, fac)
}

// UpdateFrontierGambler actualiza diariamente el desafío del Apostador del Frente
// (PBH: UpdateFrontierGambler en src/field_specials.c / clock.c:OnDailyFrontierGambler).
func (m *FrontierManager) UpdateFrontierGambler(days uint16) {
	ws := m.ws()
	if ws == nil || m.Session == nil || m.Session.RNG == nil || days == 0 {
		return
	}
	challenge := m.Session.RNG.Random() % uint16(constants.NumFrontierFacilities)
	ws.VarSet(constants.VarFrontierGamblerChallenge, challenge)
	ws.VarSet(constants.VarFrontierGamblerState, 0)
}

// FrontierGamblerSetWonOrLost actualiza el resultado del reto del Apostador del Frente
// (PBH: FrontierGamblerSetWonOrLost en src/field_specials.c).
func (m *FrontierManager) FrontierGamblerSetWonOrLost(won bool) {
	if m == nil || m.State == nil {
		return
	}
	m.State.GamblerWonOrLost = won
	if ws := m.ws(); ws != nil {
		if won {
			ws.VarSet(constants.VarFrontierGamblerState, 1)
		} else {
			ws.VarSet(constants.VarFrontierGamblerState, 2)
		}
	}
}
