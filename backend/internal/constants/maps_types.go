// PBH Ref: include/constants/map_types.h
package constants

type MapType uint8

const (
	MapTypeNone MapType = iota
	MapTypeTown
	MapTypeCity
	MapTypeRoute
	MapTypeUnderground
	MapTypeUnderwater
	MapTypeOceanRoute
	MapTypeUnknown // Not used by any map.
	MapTypeIndoor
	MapTypeSecretBase
)

type MapBattleScene uint8

const (
	MapBattleSceneNormal MapBattleScene = iota
	MapBattleSceneGym
	MapBattleSceneMagma
	MapBattleSceneAqua
	MapBattleSceneSidney
	MapBattleScenePhoebe
	MapBattleSceneGlacia
	MapBattleSceneDrake
	MapBattleSceneFrontier

	MapBattleSceneIndoor1 = MapBattleSceneNormal
	MapBattleSceneIndoor2 = MapBattleSceneNormal
	MapBattleSceneLorelei = MapBattleSceneNormal
	MapBattleSceneBruno   = MapBattleSceneNormal
	MapBattleSceneAgatha  = MapBattleSceneNormal
	MapBattleSceneLance   = MapBattleSceneNormal
	MapBattleSceneLink    = MapBattleSceneNormal
)