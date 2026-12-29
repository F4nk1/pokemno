// PBH Ref: include/battle_environment.h, src/data/battle_environment.h
package state

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

// ResolveBattleEnvironmentInfo devuelve los parámetros de combate (NaturePower, SecretPowerEffect, CamouflageType)
// del entorno env. Si el CatalogSnapshot incluye un override explícito para env, lo usa; en caso contrario
// calcula la tabla oficial de src/data/battle_environment.h respetando NaturePowerMoves, SecretPowerEffect,
// CamouflageTypes y UseFrostbite (preservando intencionalmente MoveNone en Frontier/Gym/Leader/E4/Champion).
func ResolveBattleEnvironmentInfo(
	snap *catalog.CatalogSnapshot,
	env constants.BattleEnvironments,
	cfg config.BattleConfig,
) model.BattleEnvironmentInfo {
	if snap != nil {
		if info, ok := snap.BattleEnvironments[env]; ok {
			return info
		}
	}

	caveNaturePower := constants.MoveShadowBall
	if cfg.NaturePowerMoves >= constants.Gen6 {
		caveNaturePower = constants.MovePowerGem
	} else if cfg.NaturePowerMoves >= constants.Gen4 {
		caveNaturePower = constants.MoveRockSlide
	}

	buildingNaturePower := constants.MoveSwift
	if cfg.NaturePowerMoves >= constants.Gen4 {
		buildingNaturePower = constants.MoveTriAttack
	}

	plainNaturePower := constants.MoveSwift
	if cfg.NaturePowerMoves >= constants.Gen6 {
		plainNaturePower = constants.MoveTriAttack
	} else if cfg.NaturePowerMoves >= constants.Gen4 {
		plainNaturePower = constants.MoveEarthquake
	}
	plainSecretPower := constants.MoveEffectParalysis
	if cfg.SecretPowerEffect == constants.Gen4 || cfg.SecretPowerEffect == constants.Gen5 {
		plainSecretPower = constants.MoveEffectAccMinus1
	}
	plainCamouflage := constants.TypeNormal
	if cfg.CamouflageTypes == constants.Gen4 || cfg.CamouflageTypes == constants.Gen5 {
		plainCamouflage = constants.TypeGround
	}

	caveInfo := model.BattleEnvironmentInfo{
		NaturePower:       caveNaturePower,
		SecretPowerEffect: constants.MoveEffectFlinch,
		CamouflageType:    constants.TypeRock,
	}
	buildingNoNaturePower := model.BattleEnvironmentInfo{
		NaturePower:       constants.MoveNone, // PBH: intencionalmente 0 en Frontier/Gym/Leader/Magma/Aqua/E4/Champion
		SecretPowerEffect: constants.MoveEffectParalysis,
		CamouflageType:    constants.TypeNormal,
	}

	switch env {
	case constants.BattleEnvironmentGrass:
		np := constants.MoveStunSpore
		if cfg.NaturePowerMoves >= constants.Gen6 {
			np = constants.MoveEnergyBall
		} else if cfg.NaturePowerMoves >= constants.Gen4 {
			np = constants.MoveSeedBomb
		}
		sp := constants.MoveEffectPoison
		if cfg.SecretPowerEffect >= constants.Gen4 {
			sp = constants.MoveEffectSleep
		}
		return model.BattleEnvironmentInfo{Name: "Grass", NaturePower: np, SecretPowerEffect: sp, CamouflageType: constants.TypeGrass}

	case constants.BattleEnvironmentLongGrass:
		np := constants.MoveRazorLeaf
		if cfg.NaturePowerMoves >= constants.Gen6 {
			np = constants.MoveEnergyBall
		} else if cfg.NaturePowerMoves >= constants.Gen4 {
			np = constants.MoveSeedBomb
		}
		return model.BattleEnvironmentInfo{Name: "Long Grass", NaturePower: np, SecretPowerEffect: constants.MoveEffectSleep, CamouflageType: constants.TypeGrass}

	case constants.BattleEnvironmentSand:
		np := constants.MoveEarthquake
		if cfg.NaturePowerMoves >= constants.Gen6 {
			np = constants.MoveEarthPower
		}
		return model.BattleEnvironmentInfo{Name: "Sand", NaturePower: np, SecretPowerEffect: constants.MoveEffectAccMinus1, CamouflageType: constants.TypeGround}

	case constants.BattleEnvironmentUnderwater:
		sp := constants.MoveEffectDefMinus1
		if cfg.SecretPowerEffect >= constants.Gen6 {
			sp = constants.MoveEffectAtkMinus1
		}
		return model.BattleEnvironmentInfo{Name: "Underwater", NaturePower: constants.MoveHydroPump, SecretPowerEffect: sp, CamouflageType: constants.TypeWater}

	case constants.BattleEnvironmentWater:
		np := constants.MoveSurf
		if cfg.NaturePowerMoves >= constants.Gen4 {
			np = constants.MoveHydroPump
		}
		return model.BattleEnvironmentInfo{Name: "Water", NaturePower: np, SecretPowerEffect: constants.MoveEffectAtkMinus1, CamouflageType: constants.TypeWater}

	case constants.BattleEnvironmentPond:
		np := constants.MoveBubbleBeam
		if cfg.NaturePowerMoves >= constants.Gen4 {
			np = constants.MoveHydroPump
		}
		sp := constants.MoveEffectSpdMinus1
		if cfg.SecretPowerEffect >= constants.Gen4 {
			sp = constants.MoveEffectAtkMinus1
		}
		return model.BattleEnvironmentInfo{Name: "Pond", NaturePower: np, SecretPowerEffect: sp, CamouflageType: constants.TypeWater}

	case constants.BattleEnvironmentMountain:
		np := constants.MoveRockSlide
		if cfg.NaturePowerMoves >= constants.Gen6 {
			np = constants.MoveEarthPower
		} else if cfg.NaturePowerMoves >= constants.Gen5 {
			np = constants.MoveEarthquake
		}
		sp := constants.MoveEffectConfusion
		if cfg.SecretPowerEffect >= constants.Gen5 {
			sp = constants.MoveEffectAccMinus1
		} else if cfg.SecretPowerEffect == constants.Gen4 {
			sp = constants.MoveEffectFlinch
		}
		cam := constants.TypeRock
		if cfg.CamouflageTypes >= constants.Gen5 {
			cam = constants.TypeGround
		}
		return model.BattleEnvironmentInfo{Name: "Mountain", NaturePower: np, SecretPowerEffect: sp, CamouflageType: cam}

	case constants.BattleEnvironmentCave:
		caveInfo.Name = "Cave"
		return caveInfo
	case constants.BattleEnvironmentGroudon:
		caveInfo.Name = "Groudon"
		return caveInfo
	case constants.BattleEnvironmentKyogre:
		caveInfo.Name = "Kyogre"
		return caveInfo

	case constants.BattleEnvironmentBuilding:
		return model.BattleEnvironmentInfo{
			Name:              "Building",
			NaturePower:       buildingNaturePower,
			SecretPowerEffect: constants.MoveEffectParalysis,
			CamouflageType:    constants.TypeNormal,
		}

	case constants.BattleEnvironmentPlain:
		return model.BattleEnvironmentInfo{Name: "Plain", NaturePower: plainNaturePower, SecretPowerEffect: plainSecretPower, CamouflageType: plainCamouflage}
	case constants.BattleEnvironmentRayquaza:
		return model.BattleEnvironmentInfo{Name: "Rayquaza", NaturePower: plainNaturePower, SecretPowerEffect: plainSecretPower, CamouflageType: plainCamouflage}

	case constants.BattleEnvironmentFrontier:
		buildingNoNaturePower.Name = "Frontier"
		return buildingNoNaturePower
	case constants.BattleEnvironmentGym:
		buildingNoNaturePower.Name = "Gym"
		return buildingNoNaturePower
	case constants.BattleEnvironmentLeader:
		buildingNoNaturePower.Name = "Leader"
		return buildingNoNaturePower
	case constants.BattleEnvironmentMagma:
		buildingNoNaturePower.Name = "Magma"
		return buildingNoNaturePower
	case constants.BattleEnvironmentAqua:
		buildingNoNaturePower.Name = "Aqua"
		return buildingNoNaturePower
	case constants.BattleEnvironmentSidney:
		buildingNoNaturePower.Name = "Sidney"
		return buildingNoNaturePower
	case constants.BattleEnvironmentPhoebe:
		buildingNoNaturePower.Name = "Phoebe"
		return buildingNoNaturePower
	case constants.BattleEnvironmentGlacia:
		buildingNoNaturePower.Name = "Glacia"
		return buildingNoNaturePower
	case constants.BattleEnvironmentDrake:
		buildingNoNaturePower.Name = "Drake"
		return buildingNoNaturePower
	case constants.BattleEnvironmentChampion:
		buildingNoNaturePower.Name = "Champion"
		return buildingNoNaturePower

	case constants.BattleEnvironmentSoaring:
		return model.BattleEnvironmentInfo{Name: "Soaring", NaturePower: constants.MoveAirSlash, SecretPowerEffect: constants.MoveEffectSpdMinus1, CamouflageType: constants.TypeFlying}
	case constants.BattleEnvironmentSkyPillar:
		return model.BattleEnvironmentInfo{Name: "Sky Pillar", NaturePower: constants.MoveAirSlash, SecretPowerEffect: constants.MoveEffectSpdMinus1, CamouflageType: constants.TypeFlying}
	case constants.BattleEnvironmentBurialGround:
		return model.BattleEnvironmentInfo{Name: "Burial Ground", NaturePower: constants.MoveShadowBall, SecretPowerEffect: constants.MoveEffectFlinch, CamouflageType: constants.TypeGhost}

	case constants.BattleEnvironmentPuddle:
		sp := constants.MoveEffectAccMinus1
		if cfg.SecretPowerEffect >= constants.Gen5 {
			sp = constants.MoveEffectSpdMinus1
		}
		return model.BattleEnvironmentInfo{Name: "Puddle", NaturePower: constants.MoveMudBomb, SecretPowerEffect: sp, CamouflageType: constants.TypeGround}
	case constants.BattleEnvironmentMarsh:
		return model.BattleEnvironmentInfo{Name: "Marsh", NaturePower: constants.MoveMudBomb, SecretPowerEffect: constants.MoveEffectSpdMinus1, CamouflageType: constants.TypeGround}
	case constants.BattleEnvironmentSwamp:
		return model.BattleEnvironmentInfo{Name: "Swamp", NaturePower: constants.MoveMudBomb, SecretPowerEffect: constants.MoveEffectSpdMinus1, CamouflageType: constants.TypeGround}

	case constants.BattleEnvironmentSnow:
		np := constants.MoveBlizzard
		if cfg.NaturePowerMoves >= constants.Gen7 {
			np = constants.MoveIceBeam
		} else if cfg.NaturePowerMoves == constants.Gen6 {
			np = constants.MoveFrostBreath
		}
		return model.BattleEnvironmentInfo{
			Name:              "Snow",
			NaturePower:       np,
			SecretPowerEffect: constants.MoveEffectFreezeOrFrostbite(cfg.UseFrostbite),
			CamouflageType:    constants.TypeIce,
		}
	case constants.BattleEnvironmentIce:
		return model.BattleEnvironmentInfo{
			Name:              "Ice",
			NaturePower:       constants.MoveIceBeam,
			SecretPowerEffect: constants.MoveEffectFreezeOrFrostbite(cfg.UseFrostbite),
			CamouflageType:    constants.TypeIce,
		}
	case constants.BattleEnvironmentVolcano:
		return model.BattleEnvironmentInfo{Name: "Volcano", NaturePower: constants.MoveLavaPlume, SecretPowerEffect: constants.MoveEffectBurn, CamouflageType: constants.TypeFire}
	case constants.BattleEnvironmentDistortionWorld:
		return model.BattleEnvironmentInfo{Name: "Distortion World", NaturePower: constants.MoveTriAttack, SecretPowerEffect: constants.MoveEffectParalysis, CamouflageType: constants.TypeNormal}
	case constants.BattleEnvironmentSpace:
		return model.BattleEnvironmentInfo{Name: "Space", NaturePower: constants.MoveDracoMeteor, SecretPowerEffect: constants.MoveEffectFlinch, CamouflageType: constants.TypeDragon}
	case constants.BattleEnvironmentUltraSpace:
		return model.BattleEnvironmentInfo{Name: "Ultra Space", NaturePower: constants.MovePsyshock, SecretPowerEffect: constants.MoveEffectDefMinus1, CamouflageType: constants.TypePsychic}
	default:
		return buildingNoNaturePower
	}
}
