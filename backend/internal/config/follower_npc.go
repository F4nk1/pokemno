// PBH Ref: include/config/follower_npc.h
package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// FollowerNPCConfig agrupa la configuración de NPCs acompañantes (estilo DPP)
// de include/config/follower_npc.h.
type FollowerNPCConfig struct {
	EnableNPCFollowers          bool             // Habilita macros de script para NPCs seguidores.
	FlagHealAfterFollowerBattle constants.FlagID // Flag para curar tras combate con compañero (0 = desactivado; FNPC_ALWAYS para siempre).
	FlagPartnerWildBattles      constants.FlagID // Flag para que el compañero se una a combates salvajes (0 = desactivado; FNPC_ALWAYS para siempre).
	WildBattleVs2               bool             // Si es true, aparecen dos Pokémon salvajes en combates con compañero.
	PartyPreview                bool             // Si es true, muestra vista previa de equipos antes de combates contra entrenadores.
	FaceOnDoorExit              bool             // Si es true, el jugador gira hacia el seguidor al salir por una puerta.
	ShowAfterLeaveRoute         bool             // Si es true, el seguidor reaparece tras usar Vuelo, Cuerda Huida o Teletransporte.
}

// DefaultFollowerNPCConfig devuelve la configuración de NPCs seguidores por defecto de PBH.
func DefaultFollowerNPCConfig() FollowerNPCConfig {
	return FollowerNPCConfig{
		EnableNPCFollowers:          false,
		FlagHealAfterFollowerBattle: 0,
		FlagPartnerWildBattles:      0,
		WildBattleVs2:               true,
		PartyPreview:                true,
		FaceOnDoorExit:              true,
		ShowAfterLeaveRoute:         true,
	}
}