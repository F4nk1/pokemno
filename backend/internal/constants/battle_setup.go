// PBH Ref: include/constants/battle_setup.h

package constants

// TrainerBattleMode identifica los modos de configuración de combate contra entrenadores.
// Nota: se preserva el hueco original entre 8 y 13.
type TrainerBattleMode uint8

const (
	TrainerBattleSingle                      TrainerBattleMode = 0
	TrainerBattleContinueScriptNoMusic       TrainerBattleMode = 1
	TrainerBattleContinueScript              TrainerBattleMode = 2
	TrainerBattleSingleNoIntroText           TrainerBattleMode = 3
	TrainerBattleDouble                      TrainerBattleMode = 4
	TrainerBattleRematch                     TrainerBattleMode = 5
	TrainerBattleContinueScriptDouble        TrainerBattleMode = 6
	TrainerBattleRematchDouble               TrainerBattleMode = 7
	TrainerBattleContinueScriptDoubleNoMusic TrainerBattleMode = 8
	TrainerBattleTwoTrainersNoIntro          TrainerBattleMode = 13
	TrainerBattleEarlyRival                  TrainerBattleMode = 14
)