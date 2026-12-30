// PBH Ref: include/reload_save.h, src/reload_save.c
// Recarga limpia de la sesión del jugador desde el último punto guardado (p. ej. tras error de conexión).
// Nota de portado: se descartan los reinicios de registros hardware GBA (REG_IME, RegisterRamReset,
// ReInitializeEWRAM, DISPCNT, SetPokemonCryStereo, InitHeap, SetMainCallback2).
// --- cuidado revisar por ser implementacion de IA
package persistence

import (
	"context"

	"github.com/F4nk1/pokemno/backend/internal/player"
)

// ReloadSave restablece los temporales de combate/sesión, reinicia los contadores de guardado,
// recarga el último snapshot persistido (SaveNormal) y, si está vacío o corrupto, aplica
// Sav2ClearSetDefault sobre el perfil (PBH: ReloadSave en src/reload_save.c:14-32).
func ReloadSave(ctx context.Context, playerID string, sm *SaveManager, b *SessionBinding) SaveStatus {
	if b != nil {
		if b.Session != nil {
			b.Session.DetachBattle()
			player.ResetMenuAndMonGlobals(b.Profile, b.Session.Party, b.EnemyParty)
		} else {
			player.ResetMenuAndMonGlobals(b.Profile, nil, b.EnemyParty)
		}
	}

	if sm == nil {
		if b != nil {
			player.Sav2ClearSetDefault(b.Profile)
		}
		return SaveStatusError
	}

	sm.ResetSaveCounters()
	status := sm.LoadGameSave(ctx, playerID, SaveNormal, b)
	if sm.SaveFileStatus == SaveStatusEmpty || sm.SaveFileStatus == SaveStatusCorrupt {
		if b != nil {
			player.Sav2ClearSetDefault(b.Profile)
		}
	}
	return status
}
