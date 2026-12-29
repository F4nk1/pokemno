// PBH Ref: src/battle_setup.c (gRematchTable y gestión completa de revanchas Match Call / VS Seeker), include/battle_setup.h
package setup

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
)

const (
	// RematchesCount es el número de niveles de revancha por entrada (PBH: REMATCHES_COUNT = 5).
	RematchesCount = state.RematchesCount
	// RematchStepCounterMax es el tope de pasos para intentar activar revanchas (PBH: STEP_COUNTER_MAX = 255).
	RematchStepCounterMax uint8 = 255
)

// RematchTrainer replica struct RematchTrainer de include/battle_setup.h.
type RematchTrainer struct {
	TrainerIDs [RematchesCount]constants.TrainerID
	MapGroup   uint16
	MapNum     uint16
}

// RematchState encapsula el estado persistible de revanchas por jugador sin globales mutables
// (PBH: gSaveBlock1Ptr->trainerRematches y gSaveBlock1Ptr->trainerRematchStepCounter).
type RematchState struct {
	TrainerRematches [constants.RematchTableEntries]uint8
	StepCounter      uint8
}

// badgeFlags almacena las 8 medallas de Hoenn (PBH: gBadgeFlags en src/battle_setup.c).
var badgeFlags = [constants.NumBadges]constants.FlagID{
	constants.FlagBadge01Get,
	constants.FlagBadge02Get,
	constants.FlagBadge03Get,
	constants.FlagBadge04Get,
	constants.FlagBadge05Get,
	constants.FlagBadge06Get,
	constants.FlagBadge07Get,
	constants.FlagBadge08Get,
}

// rematchTable es la tabla encapsulada (no exportada) de 78 entrenadores con revancha
// extraída 1:1 de gRematchTable en src/battle_setup.c y data/maps/map_groups.json.
var rematchTable = [constants.RematchTableEntries]RematchTrainer{
	constants.RematchRose:        {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerRose1, constants.TrainerRose2, constants.TrainerRose3, constants.TrainerRose4, constants.TrainerRose5}, MapGroup: 0, MapNum: 33},                                   // MAP_ROUTE118
	constants.RematchAndres:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerAndres1, constants.TrainerAndres2, constants.TrainerAndres3, constants.TrainerAndres4, constants.TrainerAndres5}, MapGroup: 0, MapNum: 20},                         // MAP_ROUTE105
	constants.RematchDusty:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerDusty1, constants.TrainerDusty2, constants.TrainerDusty3, constants.TrainerDusty4, constants.TrainerDusty5}, MapGroup: 0, MapNum: 26},                              // MAP_ROUTE111
	constants.RematchLola:        {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerLola1, constants.TrainerLola2, constants.TrainerLola3, constants.TrainerLola4, constants.TrainerLola5}, MapGroup: 0, MapNum: 24},                                   // MAP_ROUTE109
	constants.RematchRicky:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerRicky1, constants.TrainerRicky2, constants.TrainerRicky3, constants.TrainerRicky4, constants.TrainerRicky5}, MapGroup: 0, MapNum: 24},                              // MAP_ROUTE109
	constants.RematchLilaAndRoy:  {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerLilaAndRoy1, constants.TrainerLilaAndRoy2, constants.TrainerLilaAndRoy3, constants.TrainerLilaAndRoy4, constants.TrainerLilaAndRoy5}, MapGroup: 0, MapNum: 39},     // MAP_ROUTE124
	constants.RematchCristin:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerCristin1, constants.TrainerCristin2, constants.TrainerCristin3, constants.TrainerCristin4, constants.TrainerCristin5}, MapGroup: 0, MapNum: 36},                    // MAP_ROUTE121
	constants.RematchBrooke:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerBrooke1, constants.TrainerBrooke2, constants.TrainerBrooke3, constants.TrainerBrooke4, constants.TrainerBrooke5}, MapGroup: 0, MapNum: 26},                         // MAP_ROUTE111
	constants.RematchWilton:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerWilton1, constants.TrainerWilton2, constants.TrainerWilton3, constants.TrainerWilton4, constants.TrainerWilton5}, MapGroup: 0, MapNum: 26},                         // MAP_ROUTE111
	constants.RematchValerie:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerValerie1, constants.TrainerValerie2, constants.TrainerValerie3, constants.TrainerValerie4, constants.TrainerValerie5}, MapGroup: 24, MapNum: 20},                   // MAP_MT_PYRE_6F
	constants.RematchCindy:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerCindy1, constants.TrainerCindy3, constants.TrainerCindy4, constants.TrainerCindy5, constants.TrainerCindy6}, MapGroup: 0, MapNum: 19},                              // MAP_ROUTE104
	constants.RematchThalia:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerThalia1, constants.TrainerThalia2, constants.TrainerThalia3, constants.TrainerThalia4, constants.TrainerThalia5}, MapGroup: 24, MapNum: 53},                        // MAP_ABANDONED_SHIP_ROOMS_1F
	constants.RematchJessica:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerJessica1, constants.TrainerJessica2, constants.TrainerJessica3, constants.TrainerJessica4, constants.TrainerJessica5}, MapGroup: 0, MapNum: 36},                    // MAP_ROUTE121
	constants.RematchWinston:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerWinston1, constants.TrainerWinston2, constants.TrainerWinston3, constants.TrainerWinston4, constants.TrainerWinston5}, MapGroup: 0, MapNum: 19},                    // MAP_ROUTE104
	constants.RematchSteve:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerSteve1, constants.TrainerSteve2, constants.TrainerSteve3, constants.TrainerSteve4, constants.TrainerSteve5}, MapGroup: 0, MapNum: 29},                              // MAP_ROUTE114
	constants.RematchTony:        {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerTony1, constants.TrainerTony2, constants.TrainerTony3, constants.TrainerTony4, constants.TrainerTony5}, MapGroup: 0, MapNum: 22},                                   // MAP_ROUTE107
	constants.RematchNob:         {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerNob1, constants.TrainerNob2, constants.TrainerNob3, constants.TrainerNob4, constants.TrainerNob5}, MapGroup: 0, MapNum: 30},                                        // MAP_ROUTE115
	constants.RematchKoji:        {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerKoji1, constants.TrainerKoji2, constants.TrainerKoji3, constants.TrainerKoji4, constants.TrainerKoji5}, MapGroup: 0, MapNum: 42},                                   // MAP_ROUTE127
	constants.RematchFernando:    {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerFernando1, constants.TrainerFernando2, constants.TrainerFernando3, constants.TrainerFernando4, constants.TrainerFernando5}, MapGroup: 0, MapNum: 38},               // MAP_ROUTE123
	constants.RematchDalton:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerDalton1, constants.TrainerDalton2, constants.TrainerDalton3, constants.TrainerDalton4, constants.TrainerDalton5}, MapGroup: 0, MapNum: 33},                         // MAP_ROUTE118
	constants.RematchBernie:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerBernie1, constants.TrainerBernie2, constants.TrainerBernie3, constants.TrainerBernie4, constants.TrainerBernie5}, MapGroup: 0, MapNum: 29},                         // MAP_ROUTE114
	constants.RematchEthan:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerEthan1, constants.TrainerEthan2, constants.TrainerEthan3, constants.TrainerEthan4, constants.TrainerEthan5}, MapGroup: 24, MapNum: 13},                             // MAP_JAGGED_PASS
	constants.RematchJohnAndJay:  {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerJohnAndJay1, constants.TrainerJohnAndJay2, constants.TrainerJohnAndJay3, constants.TrainerJohnAndJay4, constants.TrainerJohnAndJay5}, MapGroup: 24, MapNum: 1},     // MAP_METEOR_FALLS_1F_2R
	constants.RematchJeffrey:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerJeffrey1, constants.TrainerJeffrey2, constants.TrainerJeffrey3, constants.TrainerJeffrey4, constants.TrainerJeffrey5}, MapGroup: 0, MapNum: 35},                    // MAP_ROUTE120
	constants.RematchCameron:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerCameron1, constants.TrainerCameron2, constants.TrainerCameron3, constants.TrainerCameron4, constants.TrainerCameron5}, MapGroup: 0, MapNum: 38},                    // MAP_ROUTE123
	constants.RematchJacki:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerJacki1, constants.TrainerJacki2, constants.TrainerJacki3, constants.TrainerJacki4, constants.TrainerJacki5}, MapGroup: 0, MapNum: 38},                              // MAP_ROUTE123
	constants.RematchWalter:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerWalter1, constants.TrainerWalter2, constants.TrainerWalter3, constants.TrainerWalter4, constants.TrainerWalter5}, MapGroup: 0, MapNum: 36},                         // MAP_ROUTE121
	constants.RematchKaren:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerKaren1, constants.TrainerKaren2, constants.TrainerKaren3, constants.TrainerKaren4, constants.TrainerKaren5}, MapGroup: 0, MapNum: 31},                              // MAP_ROUTE116
	constants.RematchJerry:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerJerry1, constants.TrainerJerry2, constants.TrainerJerry3, constants.TrainerJerry4, constants.TrainerJerry5}, MapGroup: 0, MapNum: 31},                              // MAP_ROUTE116
	constants.RematchAnnaAndMeg:  {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerAnnaAndMeg1, constants.TrainerAnnaAndMeg2, constants.TrainerAnnaAndMeg3, constants.TrainerAnnaAndMeg4, constants.TrainerAnnaAndMeg5}, MapGroup: 0, MapNum: 32},     // MAP_ROUTE117
	constants.RematchIsabel:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerIsabel1, constants.TrainerIsabel2, constants.TrainerIsabel3, constants.TrainerIsabel4, constants.TrainerIsabel5}, MapGroup: 0, MapNum: 25},                         // MAP_ROUTE110
	constants.RematchMiguel:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerMiguel1, constants.TrainerMiguel2, constants.TrainerMiguel3, constants.TrainerMiguel4, constants.TrainerMiguel5}, MapGroup: 0, MapNum: 18},                         // MAP_ROUTE103
	constants.RematchTimothy:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerTimothy1, constants.TrainerTimothy2, constants.TrainerTimothy3, constants.TrainerTimothy4, constants.TrainerTimothy5}, MapGroup: 0, MapNum: 30},                    // MAP_ROUTE115
	constants.RematchShelby:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerShelby1, constants.TrainerShelby2, constants.TrainerShelby3, constants.TrainerShelby4, constants.TrainerShelby5}, MapGroup: 24, MapNum: 12},                        // MAP_MT_CHIMNEY
	constants.RematchCalvin:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerCalvin1, constants.TrainerCalvin2, constants.TrainerCalvin3, constants.TrainerCalvin4, constants.TrainerCalvin5}, MapGroup: 0, MapNum: 17},                         // MAP_ROUTE102
	constants.RematchElliot:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerElliot1, constants.TrainerElliot2, constants.TrainerElliot3, constants.TrainerElliot4, constants.TrainerElliot5}, MapGroup: 0, MapNum: 21},                         // MAP_ROUTE106
	constants.RematchIsaiah:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerIsaiah1, constants.TrainerIsaiah2, constants.TrainerIsaiah3, constants.TrainerIsaiah4, constants.TrainerIsaiah5}, MapGroup: 0, MapNum: 43},                         // MAP_ROUTE128
	constants.RematchMaria:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerMaria1, constants.TrainerMaria2, constants.TrainerMaria3, constants.TrainerMaria4, constants.TrainerMaria5}, MapGroup: 0, MapNum: 32},                              // MAP_ROUTE117
	constants.RematchAbigail:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerAbigail1, constants.TrainerAbigail2, constants.TrainerAbigail3, constants.TrainerAbigail4, constants.TrainerAbigail5}, MapGroup: 0, MapNum: 25},                    // MAP_ROUTE110
	constants.RematchDylan:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerDylan1, constants.TrainerDylan2, constants.TrainerDylan3, constants.TrainerDylan4, constants.TrainerDylan5}, MapGroup: 0, MapNum: 32},                              // MAP_ROUTE117
	constants.RematchKatelyn:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerKatelyn1, constants.TrainerKatelyn2, constants.TrainerKatelyn3, constants.TrainerKatelyn4, constants.TrainerKatelyn5}, MapGroup: 0, MapNum: 43},                    // MAP_ROUTE128
	constants.RematchBenjamin:    {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerBenjamin1, constants.TrainerBenjamin2, constants.TrainerBenjamin3, constants.TrainerBenjamin4, constants.TrainerBenjamin5}, MapGroup: 0, MapNum: 25},               // MAP_ROUTE110
	constants.RematchPablo:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerPablo1, constants.TrainerPablo2, constants.TrainerPablo3, constants.TrainerPablo4, constants.TrainerPablo5}, MapGroup: 0, MapNum: 41},                              // MAP_ROUTE126
	constants.RematchNicolas:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerNicolas1, constants.TrainerNicolas2, constants.TrainerNicolas3, constants.TrainerNicolas4, constants.TrainerNicolas5}, MapGroup: 24, MapNum: 1},                    // MAP_METEOR_FALLS_1F_2R
	constants.RematchRobert:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerRobert1, constants.TrainerRobert2, constants.TrainerRobert3, constants.TrainerRobert4, constants.TrainerRobert5}, MapGroup: 0, MapNum: 35},                         // MAP_ROUTE120
	constants.RematchLao:         {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerLao1, constants.TrainerLao2, constants.TrainerLao3, constants.TrainerLao4, constants.TrainerLao5}, MapGroup: 0, MapNum: 28},                                        // MAP_ROUTE113
	constants.RematchCyndy:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerCyndy1, constants.TrainerCyndy2, constants.TrainerCyndy3, constants.TrainerCyndy4, constants.TrainerCyndy5}, MapGroup: 0, MapNum: 30},                              // MAP_ROUTE115
	constants.RematchMadeline:    {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerMadeline1, constants.TrainerMadeline2, constants.TrainerMadeline3, constants.TrainerMadeline4, constants.TrainerMadeline5}, MapGroup: 0, MapNum: 28},               // MAP_ROUTE113
	constants.RematchJenny:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerJenny1, constants.TrainerJenny2, constants.TrainerJenny3, constants.TrainerJenny4, constants.TrainerJenny5}, MapGroup: 0, MapNum: 39},                              // MAP_ROUTE124
	constants.RematchDiana:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerDiana1, constants.TrainerDiana2, constants.TrainerDiana3, constants.TrainerDiana4, constants.TrainerDiana5}, MapGroup: 24, MapNum: 13},                             // MAP_JAGGED_PASS
	constants.RematchAmyAndLiv:   {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerAmyAndLiv1, constants.TrainerAmyAndLiv2, constants.TrainerAmyAndLiv4, constants.TrainerAmyAndLiv5, constants.TrainerAmyAndLiv6}, MapGroup: 0, MapNum: 18},          // MAP_ROUTE103
	constants.RematchErnest:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerErnest1, constants.TrainerErnest2, constants.TrainerErnest3, constants.TrainerErnest4, constants.TrainerErnest5}, MapGroup: 0, MapNum: 40},                         // MAP_ROUTE125
	constants.RematchCory:        {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerCory1, constants.TrainerCory2, constants.TrainerCory3, constants.TrainerCory4, constants.TrainerCory5}, MapGroup: 0, MapNum: 23},                                   // MAP_ROUTE108
	constants.RematchEdwin:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerEdwin1, constants.TrainerEdwin2, constants.TrainerEdwin3, constants.TrainerEdwin4, constants.TrainerEdwin5}, MapGroup: 0, MapNum: 25},                              // MAP_ROUTE110
	constants.RematchLydia:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerLydia1, constants.TrainerLydia2, constants.TrainerLydia3, constants.TrainerLydia4, constants.TrainerLydia5}, MapGroup: 0, MapNum: 32},                              // MAP_ROUTE117
	constants.RematchIsaac:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerIsaac1, constants.TrainerIsaac2, constants.TrainerIsaac3, constants.TrainerIsaac4, constants.TrainerIsaac5}, MapGroup: 0, MapNum: 32},                              // MAP_ROUTE117
	constants.RematchGabrielle:   {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerGabrielle1, constants.TrainerGabrielle2, constants.TrainerGabrielle3, constants.TrainerGabrielle4, constants.TrainerGabrielle5}, MapGroup: 24, MapNum: 17},         // MAP_MT_PYRE_3F
	constants.RematchCatherine:   {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerCatherine1, constants.TrainerCatherine2, constants.TrainerCatherine3, constants.TrainerCatherine4, constants.TrainerCatherine5}, MapGroup: 0, MapNum: 34},          // MAP_ROUTE119
	constants.RematchJackson:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerJackson1, constants.TrainerJackson2, constants.TrainerJackson3, constants.TrainerJackson4, constants.TrainerJackson5}, MapGroup: 0, MapNum: 34},                    // MAP_ROUTE119
	constants.RematchHaley:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerHaley1, constants.TrainerHaley2, constants.TrainerHaley3, constants.TrainerHaley4, constants.TrainerHaley5}, MapGroup: 0, MapNum: 19},                              // MAP_ROUTE104
	constants.RematchJames:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerJames1, constants.TrainerJames2, constants.TrainerJames3, constants.TrainerJames4, constants.TrainerJames5}, MapGroup: 24, MapNum: 11},                             // MAP_PETALBURG_WOODS
	constants.RematchTrent:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerTrent1, constants.TrainerTrent2, constants.TrainerTrent3, constants.TrainerTrent4, constants.TrainerTrent5}, MapGroup: 0, MapNum: 27},                              // MAP_ROUTE112
	constants.RematchSawyer:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerSawyer1, constants.TrainerSawyer2, constants.TrainerSawyer3, constants.TrainerSawyer4, constants.TrainerSawyer5}, MapGroup: 24, MapNum: 12},                        // MAP_MT_CHIMNEY
	constants.RematchKiraAndDan:  {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerKiraAndDan1, constants.TrainerKiraAndDan2, constants.TrainerKiraAndDan3, constants.TrainerKiraAndDan4, constants.TrainerKiraAndDan5}, MapGroup: 24, MapNum: 59},    // MAP_ABANDONED_SHIP_ROOMS2_1F
	constants.RematchWallyVR:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerWallyVR2, constants.TrainerWallyVR3, constants.TrainerWallyVR4, constants.TrainerWallyVR5, constants.TrainerWallyVR5}, MapGroup: 24, MapNum: 40},                   // MAP_VICTORY_ROAD_1F
	constants.RematchRoxanne:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerRoxanne1, constants.TrainerRoxanne2, constants.TrainerRoxanne3, constants.TrainerRoxanne4, constants.TrainerRoxanne5}, MapGroup: 0, MapNum: 3},                     // MAP_RUSTBORO_CITY
	constants.RematchBrawly:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerBrawly1, constants.TrainerBrawly2, constants.TrainerBrawly3, constants.TrainerBrawly4, constants.TrainerBrawly5}, MapGroup: 0, MapNum: 11},                         // MAP_DEWFORD_TOWN
	constants.RematchWattson:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerWattson1, constants.TrainerWattson2, constants.TrainerWattson3, constants.TrainerWattson4, constants.TrainerWattson5}, MapGroup: 0, MapNum: 2},                     // MAP_MAUVILLE_CITY
	constants.RematchFlannery:    {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerFlannery1, constants.TrainerFlannery2, constants.TrainerFlannery3, constants.TrainerFlannery4, constants.TrainerFlannery5}, MapGroup: 0, MapNum: 12},               // MAP_LAVARIDGE_TOWN
	constants.RematchNorman:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerNorman1, constants.TrainerNorman2, constants.TrainerNorman3, constants.TrainerNorman4, constants.TrainerNorman5}, MapGroup: 0, MapNum: 0},                          // MAP_PETALBURG_CITY
	constants.RematchWinona:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerWinona1, constants.TrainerWinona2, constants.TrainerWinona3, constants.TrainerWinona4, constants.TrainerWinona5}, MapGroup: 0, MapNum: 4},                          // MAP_FORTREE_CITY
	constants.RematchTateAndLiza: {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerTateAndLiza1, constants.TrainerTateAndLiza2, constants.TrainerTateAndLiza3, constants.TrainerTateAndLiza4, constants.TrainerTateAndLiza5}, MapGroup: 0, MapNum: 6}, // MAP_MOSSDEEP_CITY
	constants.RematchJuan:        {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerJuan1, constants.TrainerJuan2, constants.TrainerJuan3, constants.TrainerJuan4, constants.TrainerJuan5}, MapGroup: 0, MapNum: 7},                                    // MAP_SOOTOPOLIS_CITY
	constants.RematchSidney:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerSidney, constants.TrainerSidney, constants.TrainerSidney, constants.TrainerSidney, constants.TrainerSidney}, MapGroup: 0, MapNum: 8},                               // MAP_EVER_GRANDE_CITY
	constants.RematchPhoebe:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerPhoebe, constants.TrainerPhoebe, constants.TrainerPhoebe, constants.TrainerPhoebe, constants.TrainerPhoebe}, MapGroup: 0, MapNum: 8},                               // MAP_EVER_GRANDE_CITY
	constants.RematchGlacia:      {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerGlacia, constants.TrainerGlacia, constants.TrainerGlacia, constants.TrainerGlacia, constants.TrainerGlacia}, MapGroup: 0, MapNum: 8},                               // MAP_EVER_GRANDE_CITY
	constants.RematchDrake:       {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerDrake, constants.TrainerDrake, constants.TrainerDrake, constants.TrainerDrake, constants.TrainerDrake}, MapGroup: 0, MapNum: 8},                                    // MAP_EVER_GRANDE_CITY
	constants.RematchWallace:     {TrainerIDs: [RematchesCount]constants.TrainerID{constants.TrainerWallace, constants.TrainerWallace, constants.TrainerWallace, constants.TrainerWallace, constants.TrainerWallace}, MapGroup: 0, MapNum: 8},                          // MAP_EVER_GRANDE_CITY
}

// RematchTableCount devuelve el número total de entradas de la tabla de revanchas (78).
func RematchTableCount() int {
	return len(rematchTable)
}

// GetRematchEntry devuelve una copia inmutable de la entrada id de la tabla de revanchas.
func GetRematchEntry(id constants.RematchID) (RematchTrainer, bool) {
	if int(id) >= len(rematchTable) {
		return RematchTrainer{}, false
	}
	return rematchTable[id], true
}

// FirstBattleTrainerIDToRematchTableID busca trainerID en el primer combate (índice 0) de la tabla
// (PBH: FirstBattleTrainerIdToRematchTableId en src/battle_setup.c:1680-1691).
func FirstBattleTrainerIDToRematchTableID(trainerID constants.TrainerID) int {
	for i := range rematchTable {
		if rematchTable[i].TrainerIDs[0] == trainerID {
			return i
		}
	}
	return -1
}

// TrainerIDToRematchTableID busca trainerID en cualquiera de los 5 niveles de revancha
// (PBH: TrainerIdToRematchTableId en src/battle_setup.c:1693-1709).
func TrainerIDToRematchTableID(trainerID constants.TrainerID) int {
	for i := range rematchTable {
		for j := 0; j < RematchesCount; j++ {
			if rematchTable[i].TrainerIDs[j] == 0 {
				break
			}
			if rematchTable[i].TrainerIDs[j] == trainerID {
				return i
			}
		}
	}
	return -1
}

// IsRematchForbidden devuelve true para el Alto Mando o Blasco en Calle Victoria si aún no fue vencido
// (PBH: IsRematchForbidden en src/battle_setup.c:1713-1721).
func IsRematchForbidden(world state.WorldPort, rematchTableID int) bool {
	if rematchTableID >= int(constants.RematchEliteFourEntries) {
		return true
	}
	if rematchTableID == int(constants.RematchWallyVR) {
		if world == nil {
			return true
		}
		return !world.FlagGet(constants.FlagDefeatedWallyVictoryRoad)
	}
	return false
}

// TrainerIsMatchCallRegistered comprueba si la entrada de revancha está registrada en el PokéNav
// (PBH: TrainerIsMatchCallRegistered en src/battle_setup.c:1744-1747).
func TrainerIsMatchCallRegistered(world state.WorldPort, tableID int) bool {
	if world == nil || tableID < 0 || tableID >= len(rematchTable) {
		return false
	}
	return world.FlagGet(constants.TrainerRegisteredFlagsStart + constants.FlagID(tableID))
}

func setRematchIDForTrainer(rs *RematchState, world state.WorldPort, tableID int) {
	if rs == nil || tableID < 0 || tableID >= len(rematchTable) {
		return
	}
	i := 1
	for ; i < RematchesCount; i++ {
		tid := rematchTable[tableID].TrainerIDs[i]
		if tid == 0 {
			break
		}
		if !HasTrainerBeenFought(world, tid) {
			break
		}
	}
	rs.TrainerRematches[tableID] = uint8(i)
}

// UpdateRematchIfDefeated activa el siguiente nivel de revancha si el entrenador ya fue vencido en su primer combate
// (PBH: UpdateRematchIfDefeated en src/battle_setup.c:1777-1781).
func UpdateRematchIfDefeated(rs *RematchState, world state.WorldPort, rematchTableID int) {
	if rs == nil || rematchTableID < 0 || rematchTableID >= len(rematchTable) {
		return
	}
	if HasTrainerBeenFought(world, rematchTable[rematchTableID].TrainerIDs[0]) {
		setRematchIDForTrainer(rs, world, rematchTableID)
	}
}

// HasEnoughBadgesForRematch comprueba si el jugador posee al menos owCfg.RematchBadgeCount medallas
// (PBH: HasEnoughBadgesForRematch en src/battle_setup.c:1933-1947).
func HasEnoughBadgesForRematch(world state.WorldPort, owCfg config.OverworldConfig) bool {
	if world == nil {
		return false
	}
	required := owCfg.RematchBadgeCount
	if required <= 0 {
		return true
	}
	count := 0
	for _, flag := range badgeFlags {
		if world.FlagGet(flag) {
			count++
			if count >= required {
				return true
			}
		}
	}
	return false
}

// IncrementRematchStepCounter incrementa el contador de pasos hasta 255 si se cumplen las medallas
// (PBH: IncrementRematchStepCounter en src/battle_setup.c:1952-1965).
func IncrementRematchStepCounter(rs *RematchState, world state.WorldPort, owCfg config.OverworldConfig, vsSeekerEnabled bool) {
	if rs == nil || !HasEnoughBadgesForRematch(world, owCfg) || vsSeekerEnabled {
		return
	}
	if rs.StepCounter >= RematchStepCounterMax {
		rs.StepCounter = RematchStepCounterMax
	} else {
		rs.StepCounter++
	}
}

// TryUpdateRandomTrainerRematches intenta activar una revancha aleatoria (31% por entrenador registrado en el mapa)
// cuando StepCounter alcanza 255 (PBH: TryUpdateRandomTrainerRematches + UpdateRandomTrainerRematches en src/battle_setup.c:1750-1775, 1976-1980).
func TryUpdateRandomTrainerRematches(
	rs *RematchState,
	world state.WorldPort,
	r *rng.RNG,
	owCfg config.OverworldConfig,
	mapGroup, mapNum uint16,
	hasActiveVsSeeker bool,
) bool {
	if rs == nil || r == nil || !HasEnoughBadgesForRematch(world, owCfg) || rs.StepCounter < RematchStepCounterMax {
		return false
	}
	if hasActiveVsSeeker {
		return false
	}
	for i := 0; i < int(constants.RematchSpecialTrainerStart); i++ {
		if rematchTable[i].MapGroup != mapGroup || rematchTable[i].MapNum != mapNum || IsRematchForbidden(world, i) {
			continue
		}
		if rs.TrainerRematches[i] != 0 {
			rs.StepCounter = 0
			return true
		}
		if TrainerIsMatchCallRegistered(world, i) && (r.Random()%100) <= 30 {
			setRematchIDForTrainer(rs, world, i)
			rs.StepCounter = 0
			return true
		}
	}
	return false
}

// DoesSomeoneWantRematchIn indica si algún entrenador del mapa quiere revancha
// (PBH: DoesSomeoneWantRematchIn en src/battle_setup.c:1783-1795).
func DoesSomeoneWantRematchIn(rs *RematchState, mapGroup, mapNum uint16) bool {
	if rs == nil {
		return false
	}
	for i := range rematchTable {
		if rematchTable[i].MapGroup == mapGroup && rematchTable[i].MapNum == mapNum && rs.TrainerRematches[i] != 0 {
			return true
		}
	}
	return false
}

// IsRematchTrainerIn indica si existe algún entrenador con revancha asignado a ese mapa
// (PBH: IsRematchTrainerIn en src/battle_setup.c:1797-1807).
func IsRematchTrainerIn(mapGroup, mapNum uint16) bool {
	for i := range rematchTable {
		if rematchTable[i].MapGroup == mapGroup && rematchTable[i].MapNum == mapNum {
			return true
		}
	}
	return false
}

// IsFirstTrainerIDReadyForRematch indica si el entrenador identificado por su primer combate quiere revancha
// (PBH: IsFirstTrainerIdReadyForRematch en src/battle_setup.c:1809-1823).
func IsFirstTrainerIDReadyForRematch(rs *RematchState, firstBattleTrainerID constants.TrainerID) bool {
	if rs == nil {
		return false
	}
	tableID := FirstBattleTrainerIDToRematchTableID(firstBattleTrainerID)
	if tableID < 0 || tableID >= len(rs.TrainerRematches) {
		return false
	}
	return rs.TrainerRematches[tableID] != 0
}

// IsTrainerReadyForRematch indica si cualquiera de los IDs de revancha del entrenador está listo para revancha
// (PBH: IsTrainerReadyForRematch_ en src/battle_setup.c:1825-1839).
func IsTrainerReadyForRematch(rs *RematchState, trainerID constants.TrainerID) bool {
	if rs == nil {
		return false
	}
	tableID := TrainerIDToRematchTableID(trainerID)
	if tableID < 0 || tableID >= len(rs.TrainerRematches) {
		return false
	}
	return rs.TrainerRematches[tableID] != 0
}

// GetRematchTrainerIDFromTable devuelve el siguiente TrainerID de revancha aún no derrotado (o el máximo si venció todos)
// (PBH: GetRematchTrainerIdFromTable en src/battle_setup.c:1841-1859).
func GetRematchTrainerIDFromTable(world state.WorldPort, firstBattleTrainerID constants.TrainerID) constants.TrainerID {
	tableID := FirstBattleTrainerIDToRematchTableID(firstBattleTrainerID)
	if tableID < 0 {
		return 0
	}
	entry := &rematchTable[tableID]
	for i := 1; i < RematchesCount; i++ {
		if entry.TrainerIDs[i] == 0 {
			return entry.TrainerIDs[i-1]
		}
		if !HasTrainerBeenFought(world, entry.TrainerIDs[i]) {
			return entry.TrainerIDs[i]
		}
	}
	return entry.TrainerIDs[RematchesCount-1]
}

// GetLastBeatenRematchTrainerID devuelve el último TrainerID de revancha ya derrotado
// (PBH: GetLastBeatenRematchTrainerIdFromTable en src/battle_setup.c:1861-1879).
func GetLastBeatenRematchTrainerID(world state.WorldPort, firstBattleTrainerID constants.TrainerID) constants.TrainerID {
	tableID := FirstBattleTrainerIDToRematchTableID(firstBattleTrainerID)
	if tableID < 0 {
		return 0
	}
	entry := &rematchTable[tableID]
	for i := 1; i < RematchesCount; i++ {
		if entry.TrainerIDs[i] == 0 {
			return entry.TrainerIDs[i-1]
		}
		if !HasTrainerBeenFought(world, entry.TrainerIDs[i]) {
			return entry.TrainerIDs[i-1]
		}
	}
	return entry.TrainerIDs[RematchesCount-1]
}

// ClearTrainerWantRematchState limpia el indicador de revancha del entrenador al finalizar la batalla
// (PBH: ClearTrainerWantRematchState en src/battle_setup.c:1881-1889).
func ClearTrainerWantRematchState(rs *RematchState, trainerID constants.TrainerID) {
	if rs == nil {
		return
	}
	tableID := TrainerIDToRematchTableID(trainerID)
	if tableID >= 0 && tableID < len(rs.TrainerRematches) {
		rs.TrainerRematches[tableID] = 0
	}
}

// ClearCurrentTrainerWantRematchVsSeeker limpia el estado de revancha cuando está activo VS Seeker
// (PBH: ClearCurrentTrainerWantRematchVsSeeker en src/battle_setup.c:1891-1903).
func ClearCurrentTrainerWantRematchVsSeeker(rs *RematchState, s *state.BattleState, vsSeekerChargingFlag constants.FlagID) {
	if rs == nil || s == nil || s.World == nil || vsSeekerChargingFlag == 0 {
		return
	}
	if (s.BattleTypeFlags&constants.BattleTypeTrainer) != 0 && s.World.FlagGet(vsSeekerChargingFlag) {
		for i := range rs.TrainerRematches {
			if uint16(rs.TrainerRematches[i]) == uint16(s.Trainer.OpponentA) {
				rs.TrainerRematches[i] = 0
			}
		}
	}
}

// RegisterTrainerInMatchCall registra al entrenador derrotado en el Match Call si el jugador posee FLAG_HAS_MATCH_CALL
// (PBH: RegisterTrainerInMatchCall en src/battle_setup.c:1917-1925).
func RegisterTrainerInMatchCall(world state.WorldPort, trainerID constants.TrainerID) {
	if world == nil || !world.FlagGet(constants.FlagHasMatchCall) {
		return
	}
	tableID := FirstBattleTrainerIDToRematchTableID(trainerID)
	if tableID >= 0 {
		world.FlagSet(constants.TrainerRegisteredFlagsStart + constants.FlagID(tableID))
	}
}

// ShouldTryRematchBattleForTrainerID evalúa si el diálogo debe intentar iniciar una revancha
// (PBH: ShouldTryRematchBattleForTrainerId + WasSecondRematchWon en src/battle_setup.c:1927-1940, 2005-2013).
func ShouldTryRematchBattleForTrainerID(rs *RematchState, world state.WorldPort, firstBattleTrainerID constants.TrainerID, vsSeekerChargingEnabled bool) bool {
	if IsFirstTrainerIDReadyForRematch(rs, firstBattleTrainerID) {
		return true
	}
	tableID := FirstBattleTrainerIDToRematchTableID(firstBattleTrainerID)
	if tableID < 0 {
		return false
	}
	if !HasTrainerBeenFought(world, rematchTable[tableID].TrainerIDs[1]) {
		return false
	}
	if vsSeekerChargingEnabled && (rs == nil || rs.TrainerRematches[tableID] == 0) {
		return false
	}
	return true
}

// CountMaxPossibleRematch devuelve el máximo número de revanchas configuradas para tableID
// (PBH: CountMaxPossibleRematch en src/battle_setup.c:2038-2046).
func CountMaxPossibleRematch(tableID int) uint16 {
	if tableID < 0 || tableID >= len(rematchTable) {
		return 0
	}
	for i := 1; i < RematchesCount; i++ {
		if rematchTable[tableID].TrainerIDs[i] == 0 {
			return uint16(i)
		}
	}
	return RematchesCount - 1
}

// CountBattledRematchTeams devuelve cuántos equipos de revancha ya fueron derrotados para tableID
// (PBH: CountBattledRematchTeams en src/battle_setup.c:2048-2062).
func CountBattledRematchTeams(world state.WorldPort, tableID int) uint16 {
	if tableID < 0 || tableID >= len(rematchTable) {
		return 0
	}
	if !HasTrainerBeenFought(world, rematchTable[tableID].TrainerIDs[0]) {
		return 0
	}
	for i := 1; i < RematchesCount; i++ {
		if rematchTable[tableID].TrainerIDs[i] == 0 || !HasTrainerBeenFought(world, rematchTable[tableID].TrainerIDs[i]) {
			return uint16(i)
		}
	}
	return RematchesCount - 1
}
