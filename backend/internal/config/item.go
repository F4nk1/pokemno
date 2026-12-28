// PBH Ref: include/config/item.h

package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// ItemConfig agrupa las configuraciones generacionales y de comportamiento de objetos,
// MTs, Repartir Experiencia, Repelentes/Atrayentes, Buscapelea y Zahorí ORAS.
//
// Notas de port:
//   - Las 7 macros I_FISHING_* duplicadas en item.h se omiten aquí porque ya viven en FishingConfig (fishing.go).
//   - Se descartan I_SHOW_NO_ID_TRAINER (debug GBA), I_ORAS_DOWSING_SOUNDS (audio) y
//     I_ORAS_DOWSING_COLOR_* (paletas RGB2GBA).
type ItemConfig struct {
	// Configuración de artículos
	ShinyCharmAdditionalRolls int           // Tiradas extra de shiny con Amuleto Iris (0 desactiva el efecto)
	KeyFossils                constants.Gen // Gen 4+: los fósiles de Gen 3 pasan a ser objetos normales
	KeyEscapeRope             constants.Gen // Gen 8+: Cuerda Huida pasa a Objeto Clave (gratis en tiendas)
	HealthRecovery            constants.Gen // Gen 7+: cambios en cantidades de curación de PS de ciertos objetos
	SitrusBerryHeal           constants.Gen // Gen 4+: Baya Zidra cura 25% de PS máx. en lugar de 30 PS fijos
	VitaminEVCap              constants.Gen // Gen 8+: las vitaminas ya no tienen tope de 100 EV por stat
	BerryEVJump               constants.Gen // Solo Gen 4: bayas reductoras bajan el stat a 100 si supera 100 EV
	GriseousOrbFormChange     constants.Gen // Gen 9+: Griseosfera equipada ya no cambia la forma de Giratina
	GemBoostPower             constants.Gen // Gen 6+: gemas reducen su bono de 50% a 30%
	UseEvoHeldItemsFromBag    bool          // Permite usar objetos evolutivos equipables directamente desde la bolsa (estilo LA)
	TypeBoostPower            constants.Gen // Gen 4+: objetos potenciadores de tipo suben de 10% a 20%
	SellValueFraction         constants.Gen // Gen 9+: los objetos se venden a 1/4 de su valor en lugar de 1/2
	Price                     constants.Gen // Ajustes generacionales de precios de objetos
	BerryPrice                constants.Gen // Gen 8+: aumento de precio de bayas al no ser plantables
	PowerItemBoost            constants.Gen // Gen 7+: objetos recios otorgan 8 EV en lugar de 4 EV
	PremierBallBonus          constants.Gen // Gen 8+: 1 Honor Ball por cada 10 Poké Balls de cualquier tipo en una compra
	RotomCatalogThunderShock  constants.Gen // Gen 9+: volver a Rotom a forma base enseña Impactrueno aunque ya tenga otro movimiento
	RepelIncludeFainted       constants.Gen // Gen 1 y Gen 6+: repelente usa el nivel del primer Pokémon aunque esté debilitado
	LaxIncenseBoost           constants.Gen // Gen 4+: Incienso Suave sube evasión 10% en lugar de 5%

	// Configuración de MT
	ReusableTMs bool // Si true, todas las MTs estándar son reutilizables

	// Experiencia Compartida
	ExpShareFlag constants.FlagID // ID de flag (0 = deshabilitado); si está activa, todo el equipo gana EXP
	ExpShareItem constants.Gen // Gen 6+: Repartir Exp pasa de objeto equipado a Objeto Clave

	// Repelentes / Atrayentes
	VarLastRepelLureUsed constants.VarID // Variable que guarda el último Repelente/Atrayente usado (0 = sin asignar)
	RepelLureMenu        bool            // Permite elegir qué Repelente/Atrayente usar al agotarse el anterior

	// Buscapelea (VS Seeker)
	VSSeekerChargingFlag constants.FlagID // ID de flag que habilita el Buscapelea (0 = deshabilitado)

	// Zahorí ORAS (Dowsing Machine)
	ORASDowsingFlag constants.FlagID // ID de flag que habilita la mecánica de Zahorí de ORAS (0 = deshabilitado)
}

// DefaultItemConfig devuelve la configuración de objetos por defecto de PBH.
func DefaultItemConfig() ItemConfig {
	return ItemConfig{
		ShinyCharmAdditionalRolls: 2,
		KeyFossils:                constants.GenLatest,
		KeyEscapeRope:             constants.GenLatest,
		HealthRecovery:            constants.GenLatest,
		SitrusBerryHeal:           constants.GenLatest,
		VitaminEVCap:              constants.GenLatest,
		BerryEVJump:               constants.GenLatest,
		GriseousOrbFormChange:     constants.GenLatest,
		GemBoostPower:             constants.GenLatest,
		UseEvoHeldItemsFromBag:    false,
		TypeBoostPower:            constants.GenLatest,
		SellValueFraction:         constants.GenLatest,
		Price:                     constants.GenLatest,
		BerryPrice:                constants.Gen7,
		PowerItemBoost:            constants.GenLatest,
		PremierBallBonus:          constants.GenLatest,
		RotomCatalogThunderShock:  constants.GenLatest,
		RepelIncludeFainted:       constants.GenLatest,
		LaxIncenseBoost:           constants.GenLatest,

		ReusableTMs: false,

		ExpShareFlag: 0,
		ExpShareItem: constants.Gen5,

		VarLastRepelLureUsed: 0,
		RepelLureMenu:        true,

		VSSeekerChargingFlag: 0,

		ORASDowsingFlag: 0,
	}
}