// PBH Ref: include/constants/map_scripts.h
package constants

/*
IDs for special scripts that can be run for a particular map.
For the functions that handle when they are run, see these constants' uses in src/script.c.

Below describes when a script of this kind will be called, and what it typically does.
They are numbered in the order that they will be called when entering a map (from a warp or camera transition).
NOTE: These descriptions are just of what they generally do, not what they always or have to do.

1. ON_DIVE_WARP: Run after the player chooses to dive/emerge.
   Only used once, to determine whether or not the player should emerge in the Sealed Chamber.

2. ON_TRANSITION: Run during the transition to the map.
   Used to set map-specific flags/vars, update object positions/movement types, set weather, etc.

3. ON_LOAD: Run after the layout is loaded (but not drawn yet).
   Almost exclusively used to set metatiles on the map before it's first drawn.

4. ON_RESUME: Run at the end of map load, and again any time upon returning to field (e.g. exiting the Bag menu, or finishing a battle).
   Used to hide defeated static pokemon, or maintain some map state (e.g. the Trainer Hill timer, or the cycling road challenge).
   In some maps this takes the metatile setting job of ON_LOAD.

5. ON_WARP_INTO_MAP_TABLE: Run after the map's objects are loaded.
   This is a table of scripts; only the first script whose condition is satisfied is run.
   Used to add objects to the scene or update something about the player as they warp in (e.g. their facing dir or visibility).
   Note that ON_TRANSITION may also handle object visibility, but would do so by modifying a flag or var.

6. ON_FRAME_TABLE: Run every frame after the map has faded in, before player input is processed.
   This is a table of scripts; only the first script whose condition is satisfied is run.
   Used to trigger an event, such as the player exiting the cable car or the SS Tidal sailor announcing progress.

x. ON_RETURN_TO_FIELD: Run exclusively upon returning to the field, shortly after ON_RESUME (as opposed to ON_RESUME, which also runs once on entering the map).
   Used rarely, when something must only happen on reload (e.g. making sure Mew is above the grass after battling it on Faraway Island).
*/

// MapScriptType identifica el tipo de script especial asociado a un mapa.
type MapScriptType uint8

const (
	MapScriptOnLoad MapScriptType = iota + 1
	MapScriptOnFrameTable
	MapScriptOnTransition
	MapScriptOnWarpIntoMapTable
	MapScriptOnResume
	MapScriptOnDiveWarp
	MapScriptOnReturnToField
)