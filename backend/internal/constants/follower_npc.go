// PBH Ref: include/constants/follower_npc.h
package constants

// FollowerNPCFlag representa banderas de permisos y comportamiento de un NPC acompañante.
type FollowerNPCFlag uint8

// NPC Follower Flags
const (
	FollowerNPCFlagCanBike          FollowerNPCFlag = 0x02 // Player is allowed to use the Bike. Part of FollowerNPCFlagAllLand.
	FollowerNPCFlagCanLeaveRoute    FollowerNPCFlag = 0x04 // Player is allowed to use Fly/Teleport/EscapeRope/etc. Part of FollowerNPCFlagAllLand.
	FollowerNPCFlagCanSurf          FollowerNPCFlag = 0x08 // Player is allowed to Surf. Part of FollowerNPCFlagAllWater.
	FollowerNPCFlagCanWaterfall     FollowerNPCFlag = 0x10 // Player is allowed to use Waterfall. Part of FollowerNPCFlagAllWater.
	FollowerNPCFlagCanDive          FollowerNPCFlag = 0x20 // Player is allowed to use Dive. Part of FollowerNPCFlagAllWater.
	FollowerNPCFlagClearOnWhiteOut  FollowerNPCFlag = 0x80 // The NPC follower will be destroyed if the player whites out.

	FollowerNPCFlagAllLand  FollowerNPCFlag = FollowerNPCFlagCanBike | FollowerNPCFlagCanLeaveRoute
	FollowerNPCFlagAllWater FollowerNPCFlag = FollowerNPCFlagCanSurf | FollowerNPCFlagCanWaterfall | FollowerNPCFlagCanDive
	FollowerNPCFlagAll      FollowerNPCFlag = FollowerNPCFlagAllLand | FollowerNPCFlagAllWater | FollowerNPCFlagClearOnWhiteOut

	// Shorter flag names for ease of use in setfollowernpc script macro
	FNPCBike       = FollowerNPCFlagCanBike
	FNPCLeaveRoute = FollowerNPCFlagCanLeaveRoute
	FNPCSurf       = FollowerNPCFlagCanSurf
	FNPCWaterfall  = FollowerNPCFlagCanWaterfall
	FNPCDive       = FollowerNPCFlagCanDive
	FNPCWhiteOut   = FollowerNPCFlagClearOnWhiteOut

	FNPCAllLand  = FollowerNPCFlagAllLand
	FNPCAllWater = FollowerNPCFlagAllWater
	FNPCAll      = FollowerNPCFlagAll
)