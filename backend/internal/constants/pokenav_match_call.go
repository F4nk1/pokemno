// PBH Ref: include/pokenav.h (enums de Match Call), include/match_call.h, include/walda_phrase.h
package constants

// WaldaPhraseLength es la longitud exacta de la frase secreta de Walda (PBH: WALDA_PHRASE_LENGTH = 15).
const WaldaPhraseLength = 15

// MatchCallHeaderID identifica los 21 contactos especiales del PokéNav Match Call (PBH: MC_HEADER_*).
type MatchCallHeaderID uint8

const (
	MCHeaderMrStone MatchCallHeaderID = iota
	MCHeaderProfBirch
	MCHeaderBrendan
	MCHeaderMay
	MCHeaderWally
	MCHeaderNorman
	MCHeaderMom
	MCHeaderSteven
	MCHeaderScott
	MCHeaderRoxanne
	MCHeaderBrawly
	MCHeaderWattson
	MCHeaderFlannery
	MCHeaderWinona
	MCHeaderTateLiza
	MCHeaderJuan
	MCHeaderSidney
	MCHeaderPhoebe
	MCHeaderGlacia
	MCHeaderDrake
	MCHeaderWallace
	MCHeaderCount
)

// MatchCallOption identifica las opciones del menú de contacto en Match Call (PBH: MATCH_CALL_OPTION_*).
type MatchCallOption uint8

const (
	MatchCallOptionCall MatchCallOption = iota
	MatchCallOptionCheck
	MatchCallOptionCancel
	MatchCallOptionCount
)

// CheckPageEntry identifica las 4 secciones de la página de perfil en Match Call (PBH: CHECK_PAGE_*).
type CheckPageEntry uint8

const (
	CheckPageStrategy CheckPageEntry = iota
	CheckPagePokemon
	CheckPageIntro1
	CheckPageIntro2
	CheckPageEntryCount
)

// MatchCallType clasifica la categoría de interlocutor en Match Call (PBH: MATCH_CALL_TYPE_*).
type MatchCallType uint8

const (
	MatchCallTypeNonTrainer MatchCallType = iota
	MatchCallTypeTrainer
	MatchCallTypeWally
	MatchCallTypeBirch
	MatchCallTypeMayBrendan
	MatchCallTypeGymLeaderEliteFour
)
