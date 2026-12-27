// PBH Ref: include/config/species_enabled.h
package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// SpeciesFamily identifica cada familia evolutiva configurable en include/config/species_enabled.h.
// Las generaciones se asignan según el primer miembro introducido (ej. Pikachu pertenece a Gen 1).
// Candidato a promoción a package constants si gamedata/mon indexan especies por familia.
type SpeciesFamily uint16

const (
	// Generación 1 (77 familias)
	FamilyBulbasaur SpeciesFamily = iota
	FamilyCharmander
	FamilySquirtle
	FamilyCaterpie
	FamilyWeedle
	FamilyPidgey
	FamilyRattata
	FamilySpearow
	FamilyEkans
	FamilyPikachu
	FamilySandshrew
	FamilyNidoran
	FamilyClefairy
	FamilyVulpix
	FamilyJigglypuff
	FamilyZubat
	FamilyOddish
	FamilyParas
	FamilyVenonat
	FamilyDiglett
	FamilyMeowth
	FamilyPsyduck
	FamilyMankey
	FamilyGrowlithe
	FamilyPoliwag
	FamilyAbra
	FamilyMachop
	FamilyBellsprout
	FamilyTentacool
	FamilyGeodude
	FamilyPonyta
	FamilySlowpoke
	FamilyMagnemite
	FamilyFarfetchd
	FamilyDoduo
	FamilySeel
	FamilyGrimer
	FamilyShellder
	FamilyGastly
	FamilyOnix
	FamilyDrowzee
	FamilyKrabby
	FamilyVoltorb
	FamilyExeggcute
	FamilyCubone
	FamilyHitmons
	FamilyLickitung
	FamilyKoffing
	FamilyRhyhorn
	FamilyChansey
	FamilyTangela
	FamilyKangaskhan
	FamilyHorsea
	FamilyGoldeen
	FamilyStaryu
	FamilyMrMime
	FamilyScyther
	FamilyJynx
	FamilyElectabuzz
	FamilyMagmar
	FamilyPinsir
	FamilyTauros
	FamilyMagikarp
	FamilyLapras
	FamilyDitto
	FamilyEevee
	FamilyPorygon
	FamilyOmanyte
	FamilyKabuto
	FamilyAerodactyl
	FamilySnorlax
	FamilyArticuno
	FamilyZapdos
	FamilyMoltres
	FamilyDratini
	FamilyMewtwo
	FamilyMew

	// Generación 2 (51 familias)
	FamilyChikorita
	FamilyCyndaquil
	FamilyTotodile
	FamilySentret
	FamilyHoothoot
	FamilyLedyba
	FamilySpinarak
	FamilyChinchou
	FamilyTogepi
	FamilyNatu
	FamilyMareep
	FamilyMarill
	FamilySudowoodo
	FamilyHoppip
	FamilyAipom
	FamilySunkern
	FamilyYanma
	FamilyWooper
	FamilyMurkrow
	FamilyMisdreavus
	FamilyUnown
	FamilyWobbuffet
	FamilyGirafarig
	FamilyPineco
	FamilyDunsparce
	FamilyGligar
	FamilySnubbull
	FamilyQwilfish
	FamilyShuckle
	FamilyHeracross
	FamilySneasel
	FamilyTeddiursa
	FamilySlugma
	FamilySwinub
	FamilyCorsola
	FamilyRemoraid
	FamilyDelibird
	FamilyMantine
	FamilySkarmory
	FamilyHoundour
	FamilyPhanpy
	FamilyStantler
	FamilySmeargle
	FamilyMiltank
	FamilyRaikou
	FamilyEntei
	FamilySuicune
	FamilyLarvitar
	FamilyLugia
	FamilyHoOh
	FamilyCelebi

	// Generación 3 (72 familias)
	FamilyTreecko
	FamilyTorchic
	FamilyMudkip
	FamilyPoochyena
	FamilyZigzagoon
	FamilyWurmple
	FamilyLotad
	FamilySeedot
	FamilyTaillow
	FamilyWingull
	FamilyRalts
	FamilySurskit
	FamilyShroomish
	FamilySlakoth
	FamilyNincada
	FamilyWhismur
	FamilyMakuhita
	FamilyNosepass
	FamilySkitty
	FamilySableye
	FamilyMawile
	FamilyAron
	FamilyMeditite
	FamilyElectrike
	FamilyPlusle
	FamilyMinun
	FamilyVolbeatIllumise
	FamilyRoselia
	FamilyGulpin
	FamilyCarvanha
	FamilyWailmer
	FamilyNumel
	FamilyTorkoal
	FamilySpoink
	FamilySpinda
	FamilyTrapinch
	FamilyCacnea
	FamilySwablu
	FamilyZangoose
	FamilySeviper
	FamilyLunatone
	FamilySolrock
	FamilyBarboach
	FamilyCorphish
	FamilyBaltoy
	FamilyLileep
	FamilyAnorith
	FamilyFeebas
	FamilyCastform
	FamilyKecleon
	FamilyShuppet
	FamilyDuskull
	FamilyTropius
	FamilyChimecho
	FamilyAbsol
	FamilySnorunt
	FamilySpheal
	FamilyClamperl
	FamilyRelicanth
	FamilyLuvdisc
	FamilyBagon
	FamilyBeldum
	FamilyRegirock
	FamilyRegice
	FamilyRegisteel
	FamilyLatias
	FamilyLatios
	FamilyKyogre
	FamilyGroudon
	FamilyRayquaza
	FamilyJirachi
	FamilyDeoxys

	// Generación 4 (44 familias)
	FamilyTurtwig
	FamilyChimchar
	FamilyPiplup
	FamilyStarly
	FamilyBidoof
	FamilyKricketot
	FamilyShinx
	FamilyCranidos
	FamilyShieldon
	FamilyBurmy
	FamilyCombee
	FamilyPachirisu
	FamilyBuizel
	FamilyCherubi
	FamilyShellos
	FamilyDrifloon
	FamilyBuneary
	FamilyGlameow
	FamilyStunky
	FamilyBronzor
	FamilyChatot
	FamilySpiritomb
	FamilyGible
	FamilyRiolu
	FamilyHippopotas
	FamilySkorupi
	FamilyCroagunk
	FamilyCarnivine
	FamilyFinneon
	FamilySnover
	FamilyRotom
	FamilyUxie
	FamilyMesprit
	FamilyAzelf
	FamilyDialga
	FamilyPalkia
	FamilyHeatran
	FamilyRegigigas
	FamilyGiratina
	FamilyCresselia
	FamilyManaphy
	FamilyDarkrai
	FamilyShaymin
	FamilyArceus

	// Generación 5 (82 familias)
	FamilyVictini
	FamilySnivy
	FamilyTepig
	FamilyOshawott
	FamilyPatrat
	FamilyLillipup
	FamilyPurrloin
	FamilyPansage
	FamilyPansear
	FamilyPanpour
	FamilyMunna
	FamilyPidove
	FamilyBlitzle
	FamilyRoggenrola
	FamilyWoobat
	FamilyDrilbur
	FamilyAudino
	FamilyTimburr
	FamilyTympole
	FamilyThroh
	FamilySawk
	FamilySewaddle
	FamilyVenipede
	FamilyCottonee
	FamilyPetilil
	FamilyBasculin
	FamilySandile
	FamilyDarumaka
	FamilyMaractus
	FamilyDwebble
	FamilyScraggy
	FamilySigilyph
	FamilyYamask
	FamilyTirtouga
	FamilyArchen
	FamilyTrubbish
	FamilyZorua
	FamilyMinccino
	FamilyGothita
	FamilySolosis
	FamilyDucklett
	FamilyVanillite
	FamilyDeerling
	FamilyEmolga
	FamilyKarrablast
	FamilyFoongus
	FamilyFrillish
	FamilyAlomomola
	FamilyJoltik
	FamilyFerroseed
	FamilyKlink
	FamilyTynamo
	FamilyElgyem
	FamilyLitwick
	FamilyAxew
	FamilyCubchoo
	FamilyCryogonal
	FamilyShelmet
	FamilyStunfisk
	FamilyMienfoo
	FamilyDruddigon
	FamilyGolett
	FamilyPawniard
	FamilyBouffalant
	FamilyRufflet
	FamilyVullaby
	FamilyHeatmor
	FamilyDurant
	FamilyDeino
	FamilyLarvesta
	FamilyCobalion
	FamilyTerrakion
	FamilyVirizion
	FamilyTornadus
	FamilyThundurus
	FamilyReshiram
	FamilyZekrom
	FamilyLandorus
	FamilyKyurem
	FamilyKeldeo
	FamilyMeloetta
	FamilyGenesect

	// Generación 6 (37 familias)
	FamilyChespin
	FamilyFennekin
	FamilyFroakie
	FamilyBunnelby
	FamilyFletchling
	FamilyScatterbug
	FamilyLitleo
	FamilyFlabebe
	FamilySkiddo
	FamilyPancham
	FamilyFurfrou
	FamilyEspurr
	FamilyHonedge
	FamilySpritzee
	FamilySwirlix
	FamilyInkay
	FamilyBinacle
	FamilySkrelp
	FamilyClauncher
	FamilyHelioptile
	FamilyTyrunt
	FamilyAmaura
	FamilyHawlucha
	FamilyDedenne
	FamilyCarbink
	FamilyGoomy
	FamilyKlefki
	FamilyPhantump
	FamilyPumpkaboo
	FamilyBergmite
	FamilyNoibat
	FamilyXerneas
	FamilyYveltal
	FamilyZygarde
	FamilyDiancie
	FamilyHoopa
	FamilyVolcanion

	// Generación 7 (55 familias)
	FamilyRowlet
	FamilyLitten
	FamilyPopplio
	FamilyPikipek
	FamilyYungoos
	FamilyGrubbin
	FamilyCrabrawler
	FamilyOricorio
	FamilyCutiefly
	FamilyRockruff
	FamilyWishiwashi
	FamilyMareanie
	FamilyMudbray
	FamilyDewpider
	FamilyFomantis
	FamilyMorelull
	FamilySalandit
	FamilyStufful
	FamilyBounsweet
	FamilyComfey
	FamilyOranguru
	FamilyPassimian
	FamilyWimpod
	FamilySandygast
	FamilyPyukumuku
	FamilyTypeNull
	FamilyMinior
	FamilyKomala
	FamilyTurtonator
	FamilyTogedemaru
	FamilyMimikyu
	FamilyBruxish
	FamilyDrampa
	FamilyDhelmise
	FamilyJangmoO
	FamilyTapuKoko
	FamilyTapuLele
	FamilyTapuBulu
	FamilyTapuFini
	FamilyCosmog
	FamilyNihilego
	FamilyBuzzwole
	FamilyPheromosa
	FamilyXurkitree
	FamilyCelesteela
	FamilyKartana
	FamilyGuzzlord
	FamilyNecrozma
	FamilyMagearna
	FamilyMarshadow
	FamilyPoipole
	FamilyStakataka
	FamilyBlacephalon
	FamilyZeraora
	FamilyMeltan

	// Generación 8 (48 familias)
	FamilyGrookey
	FamilyScorbunny
	FamilySobble
	FamilySkwovet
	FamilyRookidee
	FamilyBlipbug
	FamilyNickit
	FamilyGossifleur
	FamilyWooloo
	FamilyChewtle
	FamilyYamper
	FamilyRolycoly
	FamilyApplin
	FamilySilicobra
	FamilyCramorant
	FamilyArrokuda
	FamilyToxel
	FamilySizzlipede
	FamilyClobbopus
	FamilySinistea
	FamilyHatenna
	FamilyImpidimp
	FamilyMilcery
	FamilyFalinks
	FamilyPincurchin
	FamilySnom
	FamilyStonjourner
	FamilyEiscue
	FamilyIndeedee
	FamilyMorpeko
	FamilyCufant
	FamilyDracozolt
	FamilyArctozolt
	FamilyDracovish
	FamilyArctovish
	FamilyDuraludon
	FamilyDreepy
	FamilyZacian
	FamilyZamazenta
	FamilyEternatus
	FamilyKubfu
	FamilyZarude
	FamilyRegieleki
	FamilyRegidrago
	FamilyGlastrier
	FamilySpectrier
	FamilyCalyrex
	FamilyEnamorus

	// Generación 9 (73 familias)
	FamilySprigatito
	FamilyFuecoco
	FamilyQuaxly
	FamilyLechonk
	FamilyTarountula
	FamilyNymble
	FamilyPawmi
	FamilyTandemaus
	FamilyFidough
	FamilySmoliv
	FamilySquawkabilly
	FamilyNacli
	FamilyCharcadet
	FamilyTadbulb
	FamilyWattrel
	FamilyMaschiff
	FamilyShroodle
	FamilyBramblin
	FamilyToedscool
	FamilyKlawf
	FamilyCapsakid
	FamilyRellor
	FamilyFlittle
	FamilyTinkatink
	FamilyWiglett
	FamilyBombirdier
	FamilyFinizen
	FamilyVaroom
	FamilyCyclizar
	FamilyOrthworm
	FamilyGlimmet
	FamilyGreavard
	FamilyFlamigo
	FamilyCetoddle
	FamilyVeluza
	FamilyDondozo
	FamilyTatsugiri
	FamilyGreatTusk
	FamilyScreamTail
	FamilyBruteBonnet
	FamilyFlutterMane
	FamilySlitherWing
	FamilySandyShocks
	FamilyIronTreads
	FamilyIronBundle
	FamilyIronHands
	FamilyIronJugulis
	FamilyIronMoth
	FamilyIronThorns
	FamilyFrigibax
	FamilyGimmighoul
	FamilyWoChien
	FamilyChienPao
	FamilyTingLu
	FamilyChiYu
	FamilyRoaringMoon
	FamilyIronValiant
	FamilyKoraidon
	FamilyMiraidon
	FamilyWalkingWake
	FamilyIronLeaves
	FamilyPoltchageist
	FamilySinistcha
	FamilyOkidogi
	FamilyMunkidori
	FamilyFezandipiti
	FamilyOgerpon
	FamilyGougingFire
	FamilyRagingBolt
	FamilyIronBoulder
	FamilyIronCrown
	FamilyTerapagos
	FamilyPecharunt

	NumSpeciesFamilies
)

// FamilyOriginGen devuelve la generación base de una familia evolutiva.
func FamilyOriginGen(f SpeciesFamily) constants.Gen {
	switch {
	case f <= FamilyMew:
		return constants.Gen1
	case f <= FamilyCelebi:
		return constants.Gen2
	case f <= FamilyDeoxys:
		return constants.Gen3
	case f <= FamilyArceus:
		return constants.Gen4
	case f <= FamilyGenesect:
		return constants.Gen5
	case f <= FamilyVolcanion:
		return constants.Gen6
	case f <= FamilyMeltan:
		return constants.Gen7
	case f <= FamilyEnamorus:
		return constants.Gen8
	default:
		return constants.Gen9
	}
}

// SpeciesEnabledConfig agrupa todos los toggles de generaciones, gimmicks, formas
// y familias evolutivas de include/config/species_enabled.h sin estado global mutable.
type SpeciesEnabledConfig struct {
	// Generaciones habilitadas (indexadas por constants.Gen: Gen1..Gen9)
	GenPokemon [constants.GenCount]bool

	// Añadir evoluciones nuevas al Dex Regional
	NewEvosInRegionalDex bool

	// Formas específicas de gimmicks de batalla
	MegaEvolutions     bool
	PrimalReversions   bool // Solo Groudon y Kyogre
	UltraBurstForms    bool // Solo Ultra Necrozma
	GigantamaxForms    bool
	TeraForms          bool
	Gen9MegaEvolutions bool // Mega Evolutions introducidas en Legends Z-A y su DLC

	// Formas de fusión
	FusionForms bool

	// Formas regionales (incluye evoluciones regionales como Sirfetch'd)
	RegionalForms bool
	AlolanForms   bool
	GalarianForms bool
	HisuianForms  bool
	PaldeanForms  bool

	// Formas extra de Pikachu
	PikachuExtraForms   bool
	CosplayPikachuForms bool
	CapPikachuForms     bool

	// Evoluciones intergeneracionales (incluye pre-evoluciones; Gen 5 y Gen 7 no tienen flag propio)
	CrossGenerationEvos bool
	Gen2CrossEvos       bool
	Gen3CrossEvos       bool
	Gen4CrossEvos       bool
	Gen6CrossEvos       bool // Solo Sylveon
	Gen8CrossEvos       bool // Regionales manejadas por GalarianForms/HisuianForms
	Gen9CrossEvos       bool // Clodsire manejado por PaldeanForms

	// Toggles individuales por familia evolutiva (539 familias)
	Families [NumSpeciesFamilies]bool
}

// DefaultSpeciesEnabledConfig devuelve la configuración de especies habilitadas por defecto de PBH.
func DefaultSpeciesEnabledConfig() SpeciesEnabledConfig {
	cfg := SpeciesEnabledConfig{
		GenPokemon: [constants.GenCount]bool{
			constants.Gen1: true,
			constants.Gen2: true,
			constants.Gen3: true,
			constants.Gen4: true,
			constants.Gen5: true,
			constants.Gen6: true,
			constants.Gen7: true,
			constants.Gen8: true,
			constants.Gen9: true,
		},

		NewEvosInRegionalDex: true,

		MegaEvolutions:     true,
		PrimalReversions:   true,
		UltraBurstForms:    true,
		GigantamaxForms:    true,
		TeraForms:          true,
		Gen9MegaEvolutions: true,

		FusionForms: true,

		RegionalForms: true,
		AlolanForms:   true,
		GalarianForms: true,
		HisuianForms:  true,
		PaldeanForms:  true,

		PikachuExtraForms:   true,
		CosplayPikachuForms: true,
		CapPikachuForms:     true,

		CrossGenerationEvos: true,
		Gen2CrossEvos:       true,
		Gen3CrossEvos:       true,
		Gen4CrossEvos:       true,
		Gen6CrossEvos:       true,
		Gen8CrossEvos:       true,
		Gen9CrossEvos:       true,
	}

	for f := SpeciesFamily(0); f < NumSpeciesFamilies; f++ {
		cfg.Families[f] = cfg.GenPokemon[FamilyOriginGen(f)]
	}
	return cfg
}

// IsGenEnabled devuelve si una generación está habilitada.
func (c SpeciesEnabledConfig) IsGenEnabled(gen constants.Gen) bool {
	if int(gen) >= len(c.GenPokemon) {
		return false
	}
	return c.GenPokemon[gen]
}

// IsFamilyEnabled devuelve si una familia evolutiva está habilitada.
func (c SpeciesEnabledConfig) IsFamilyEnabled(f SpeciesFamily) bool {
	if f >= NumSpeciesFamilies {
		return false
	}
	return c.Families[f]
}