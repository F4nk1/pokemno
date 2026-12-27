// PBH Ref: include/constants/battle_factory.h

package constants

// FactoryStyle identifica el estilo de equipo reportado en la Fábrica Batalla.
type FactoryStyle uint8

const (
	FactoryStyleNone FactoryStyle = iota
	FactoryStylePreparation
	FactoryStyleSlowSteady
	FactoryStyleEndurance
	FactoryStyleHighRisk
	FactoryStyleWeakening
	FactoryStyleUnpredictable
	FactoryStyleWeather
	FactoryNumStyles
)

// BattleFactoryFunc identifica las operaciones de la Fábrica Batalla (BATTLE_FACTORY_FUNC_*).
type BattleFactoryFunc uint8

const (
	BattleFactoryFuncInit                 BattleFactoryFunc = 0
	BattleFactoryFuncGetData              BattleFactoryFunc = 1
	BattleFactoryFuncSetData              BattleFactoryFunc = 2
	BattleFactoryFuncSave                 BattleFactoryFunc = 3
	BattleFactoryFuncNull                 BattleFactoryFunc = 4
	BattleFactoryFuncNull2                BattleFactoryFunc = 5
	BattleFactoryFuncSelectRentMons       BattleFactoryFunc = 6
	BattleFactoryFuncSwapRentMons         BattleFactoryFunc = 7
	BattleFactoryFuncSetSwapped           BattleFactoryFunc = 8
	BattleFactoryFuncSetOpponentMons      BattleFactoryFunc = 9
	BattleFactoryFuncSetParties           BattleFactoryFunc = 10
	BattleFactoryFuncSetOpponentGfx       BattleFactoryFunc = 11
	BattleFactoryFuncGenerateOpponentMons BattleFactoryFunc = 12
	BattleFactoryFuncGenerateRentalMons   BattleFactoryFunc = 13
	BattleFactoryFuncGetOpponentMonType   BattleFactoryFunc = 14
	BattleFactoryFuncGetOpponentStyle     BattleFactoryFunc = 15
	BattleFactoryFuncResetHeldItems       BattleFactoryFunc = 16
)

// FactoryData identifica los campos de datos de la Fábrica Batalla (FACTORY_DATA_*).
type FactoryData uint8

const (
	FactoryDataWinStreak       FactoryData = 1
	FactoryDataWinStreakActive FactoryData = 2
	FactoryDataWinStreakSwaps  FactoryData = 3
)