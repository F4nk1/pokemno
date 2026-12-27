// PBH Ref: include/constants/rematches.h
package constants

// RematchID identifica las entradas de la tabla de revanchas (Match Call).
type RematchID uint8

const (
	RematchRose RematchID = iota
	RematchAndres
	RematchDusty
	RematchLola
	RematchRicky
	RematchLilaAndRoy
	RematchCristin
	RematchBrooke
	RematchWilton
	RematchValerie
	RematchCindy
	RematchThalia
	RematchJessica
	RematchWinston
	RematchSteve
	RematchTony
	RematchNob
	RematchKoji
	RematchFernando
	RematchDalton
	RematchBernie
	RematchEthan
	RematchJohnAndJay
	RematchJeffrey
	RematchCameron
	RematchJacki
	RematchWalter
	RematchKaren
	RematchJerry
	RematchAnnaAndMeg
	RematchIsabel
	RematchMiguel
	RematchTimothy
	RematchShelby
	RematchCalvin
	RematchElliot
	RematchIsaiah
	RematchMaria
	RematchAbigail
	RematchDylan
	RematchKatelyn
	RematchBenjamin
	RematchPablo
	RematchNicolas
	RematchRobert
	RematchLao
	RematchCyndy
	RematchMadeline
	RematchJenny
	RematchDiana
	RematchAmyAndLiv
	RematchErnest
	RematchCory
	RematchEdwin
	RematchLydia
	RematchIsaac
	RematchGabrielle
	RematchCatherine
	RematchJackson
	RematchHaley
	RematchJames
	RematchTrent
	RematchSawyer
	RematchKiraAndDan
	RematchWallyVR // Entries above WALLY are considered normal trainers, from Wally below are special trainers
	RematchRoxanne
	RematchBrawly
	RematchWattson
	RematchFlannery
	RematchNorman
	RematchWinona
	RematchTateAndLiza
	RematchJuan
	RematchSidney // Entries from SIDNEY below are considered part of REMATCH_ELITE_FOUR_ENTRIES.
	RematchPhoebe
	RematchGlacia
	RematchDrake
	RematchWallace
	RematchTableEntries // The total number of rematch entries. Must be last in enum
)

const (
	RematchSpecialTrainerStart RematchID = RematchWallyVR
	RematchEliteFourEntries    RematchID = RematchSidney
)