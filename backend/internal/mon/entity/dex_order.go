// PBH Ref: include/pokemon.h, src/pokemon.c (sKantoToNationalOrder, sHoennToNationalOrder y conversiones de Pokédex)
package entity

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
)

var kantoToNationalOrderTable = [constants.KantoDexCount - 1]constants.NationalDexOrder{
	constants.KantoDexBulbasaur - 1:  constants.NationalDexBulbasaur,
	constants.KantoDexIvysaur - 1:    constants.NationalDexIvysaur,
	constants.KantoDexVenusaur - 1:   constants.NationalDexVenusaur,
	constants.KantoDexCharmander - 1: constants.NationalDexCharmander,
	constants.KantoDexCharmeleon - 1: constants.NationalDexCharmeleon,
	constants.KantoDexCharizard - 1:  constants.NationalDexCharizard,
	constants.KantoDexSquirtle - 1:   constants.NationalDexSquirtle,
	constants.KantoDexWartortle - 1:  constants.NationalDexWartortle,
	constants.KantoDexBlastoise - 1:  constants.NationalDexBlastoise,
	constants.KantoDexCaterpie - 1:   constants.NationalDexCaterpie,
	constants.KantoDexMetapod - 1:    constants.NationalDexMetapod,
	constants.KantoDexButterfree - 1: constants.NationalDexButterfree,
	constants.KantoDexWeedle - 1:     constants.NationalDexWeedle,
	constants.KantoDexKakuna - 1:     constants.NationalDexKakuna,
	constants.KantoDexBeedrill - 1:   constants.NationalDexBeedrill,
	constants.KantoDexPidgey - 1:     constants.NationalDexPidgey,
	constants.KantoDexPidgeotto - 1:  constants.NationalDexPidgeotto,
	constants.KantoDexPidgeot - 1:    constants.NationalDexPidgeot,
	constants.KantoDexRattata - 1:    constants.NationalDexRattata,
	constants.KantoDexRaticate - 1:   constants.NationalDexRaticate,
	constants.KantoDexSpearow - 1:    constants.NationalDexSpearow,
	constants.KantoDexFearow - 1:     constants.NationalDexFearow,
	constants.KantoDexEkans - 1:      constants.NationalDexEkans,
	constants.KantoDexArbok - 1:      constants.NationalDexArbok,
	constants.KantoDexPichu - 1:      constants.NationalDexPichu,
	constants.KantoDexPikachu - 1:    constants.NationalDexPikachu,
	constants.KantoDexRaichu - 1:     constants.NationalDexRaichu,
	constants.KantoDexSandshrew - 1:  constants.NationalDexSandshrew,
	constants.KantoDexSandslash - 1:  constants.NationalDexSandslash,
	constants.KantoDexNidoranF - 1:   constants.NationalDexNidoranF,
	constants.KantoDexNidorina - 1:   constants.NationalDexNidorina,
	constants.KantoDexNidoqueen - 1:  constants.NationalDexNidoqueen,
	constants.KantoDexNidoranM - 1:   constants.NationalDexNidoranM,
	constants.KantoDexNidorino - 1:   constants.NationalDexNidorino,
	constants.KantoDexNidoking - 1:   constants.NationalDexNidoking,
	constants.KantoDexCleffa - 1:     constants.NationalDexCleffa,
	constants.KantoDexClefairy - 1:   constants.NationalDexClefairy,
	constants.KantoDexClefable - 1:   constants.NationalDexClefable,
	constants.KantoDexVulpix - 1:     constants.NationalDexVulpix,
	constants.KantoDexNinetales - 1:  constants.NationalDexNinetales,
	constants.KantoDexIgglybuff - 1:  constants.NationalDexIgglybuff,
	constants.KantoDexJigglypuff - 1: constants.NationalDexJigglypuff,
	constants.KantoDexWigglytuff - 1: constants.NationalDexWigglytuff,
	constants.KantoDexZubat - 1:      constants.NationalDexZubat,
	constants.KantoDexGolbat - 1:     constants.NationalDexGolbat,
	constants.KantoDexCrobat - 1:     constants.NationalDexCrobat,
	constants.KantoDexOddish - 1:     constants.NationalDexOddish,
	constants.KantoDexGloom - 1:      constants.NationalDexGloom,
	constants.KantoDexVileplume - 1:  constants.NationalDexVileplume,
	constants.KantoDexBellossom - 1:  constants.NationalDexBellossom,
	constants.KantoDexParas - 1:      constants.NationalDexParas,
	constants.KantoDexParasect - 1:   constants.NationalDexParasect,
	constants.KantoDexVenonat - 1:    constants.NationalDexVenonat,
	constants.KantoDexVenomoth - 1:   constants.NationalDexVenomoth,
	constants.KantoDexDiglett - 1:    constants.NationalDexDiglett,
	constants.KantoDexDugtrio - 1:    constants.NationalDexDugtrio,
	constants.KantoDexMeowth - 1:     constants.NationalDexMeowth,
	constants.KantoDexPersian - 1:    constants.NationalDexPersian,
	constants.KantoDexPerrserker - 1: constants.NationalDexPerrserker,
	constants.KantoDexPsyduck - 1:    constants.NationalDexPsyduck,
	constants.KantoDexGolduck - 1:    constants.NationalDexGolduck,
	constants.KantoDexMankey - 1:     constants.NationalDexMankey,
	constants.KantoDexPrimeape - 1:   constants.NationalDexPrimeape,
	constants.KantoDexAnnihilape - 1: constants.NationalDexAnnihilape,
	constants.KantoDexGrowlithe - 1:  constants.NationalDexGrowlithe,
	constants.KantoDexArcanine - 1:   constants.NationalDexArcanine,
	constants.KantoDexPoliwag - 1:    constants.NationalDexPoliwag,
	constants.KantoDexPoliwhirl - 1:  constants.NationalDexPoliwhirl,
	constants.KantoDexPoliwrath - 1:  constants.NationalDexPoliwrath,
	constants.KantoDexPolitoed - 1:   constants.NationalDexPolitoed,
	constants.KantoDexAbra - 1:       constants.NationalDexAbra,
	constants.KantoDexKadabra - 1:    constants.NationalDexKadabra,
	constants.KantoDexAlakazam - 1:   constants.NationalDexAlakazam,
	constants.KantoDexMachop - 1:     constants.NationalDexMachop,
	constants.KantoDexMachoke - 1:    constants.NationalDexMachoke,
	constants.KantoDexMachamp - 1:    constants.NationalDexMachamp,
	constants.KantoDexBellsprout - 1: constants.NationalDexBellsprout,
	constants.KantoDexWeepinbell - 1: constants.NationalDexWeepinbell,
	constants.KantoDexVictreebel - 1: constants.NationalDexVictreebel,
	constants.KantoDexTentacool - 1:  constants.NationalDexTentacool,
	constants.KantoDexTentacruel - 1: constants.NationalDexTentacruel,
	constants.KantoDexGeodude - 1:    constants.NationalDexGeodude,
	constants.KantoDexGraveler - 1:   constants.NationalDexGraveler,
	constants.KantoDexGolem - 1:      constants.NationalDexGolem,
	constants.KantoDexPonyta - 1:     constants.NationalDexPonyta,
	constants.KantoDexRapidash - 1:   constants.NationalDexRapidash,
	constants.KantoDexSlowpoke - 1:   constants.NationalDexSlowpoke,
	constants.KantoDexSlowbro - 1:    constants.NationalDexSlowbro,
	constants.KantoDexSlowking - 1:   constants.NationalDexSlowking,
	constants.KantoDexMagnemite - 1:  constants.NationalDexMagnemite,
	constants.KantoDexMagneton - 1:   constants.NationalDexMagneton,
	constants.KantoDexMagnezone - 1:  constants.NationalDexMagnezone,
	constants.KantoDexFarfetchd - 1:  constants.NationalDexFarfetchd,
	constants.KantoDexSirfetchd - 1:  constants.NationalDexSirfetchd,
	constants.KantoDexDoduo - 1:      constants.NationalDexDoduo,
	constants.KantoDexDodrio - 1:     constants.NationalDexDodrio,
	constants.KantoDexSeel - 1:       constants.NationalDexSeel,
	constants.KantoDexDewgong - 1:    constants.NationalDexDewgong,
	constants.KantoDexGrimer - 1:     constants.NationalDexGrimer,
	constants.KantoDexMuk - 1:        constants.NationalDexMuk,
	constants.KantoDexShellder - 1:   constants.NationalDexShellder,
	constants.KantoDexCloyster - 1:   constants.NationalDexCloyster,
	constants.KantoDexGastly - 1:     constants.NationalDexGastly,
	constants.KantoDexHaunter - 1:    constants.NationalDexHaunter,
	constants.KantoDexGengar - 1:     constants.NationalDexGengar,
	constants.KantoDexOnix - 1:       constants.NationalDexOnix,
	constants.KantoDexSteelix - 1:    constants.NationalDexSteelix,
	constants.KantoDexDrowzee - 1:    constants.NationalDexDrowzee,
	constants.KantoDexHypno - 1:      constants.NationalDexHypno,
	constants.KantoDexKrabby - 1:     constants.NationalDexKrabby,
	constants.KantoDexKingler - 1:    constants.NationalDexKingler,
	constants.KantoDexVoltorb - 1:    constants.NationalDexVoltorb,
	constants.KantoDexElectrode - 1:  constants.NationalDexElectrode,
	constants.KantoDexExeggcute - 1:  constants.NationalDexExeggcute,
	constants.KantoDexExeggutor - 1:  constants.NationalDexExeggutor,
	constants.KantoDexCubone - 1:     constants.NationalDexCubone,
	constants.KantoDexMarowak - 1:    constants.NationalDexMarowak,
	constants.KantoDexTyrogue - 1:    constants.NationalDexTyrogue,
	constants.KantoDexHitmonlee - 1:  constants.NationalDexHitmonlee,
	constants.KantoDexHitmonchan - 1: constants.NationalDexHitmonchan,
	constants.KantoDexHitmontop - 1:  constants.NationalDexHitmontop,
	constants.KantoDexLickitung - 1:  constants.NationalDexLickitung,
	constants.KantoDexLickilicky - 1: constants.NationalDexLickilicky,
	constants.KantoDexKoffing - 1:    constants.NationalDexKoffing,
	constants.KantoDexWeezing - 1:    constants.NationalDexWeezing,
	constants.KantoDexRhyhorn - 1:    constants.NationalDexRhyhorn,
	constants.KantoDexRhydon - 1:     constants.NationalDexRhydon,
	constants.KantoDexRhyperior - 1:  constants.NationalDexRhyperior,
	constants.KantoDexHappiny - 1:    constants.NationalDexHappiny,
	constants.KantoDexChansey - 1:    constants.NationalDexChansey,
	constants.KantoDexBlissey - 1:    constants.NationalDexBlissey,
	constants.KantoDexTangela - 1:    constants.NationalDexTangela,
	constants.KantoDexTangrowth - 1:  constants.NationalDexTangrowth,
	constants.KantoDexKangaskhan - 1: constants.NationalDexKangaskhan,
	constants.KantoDexHorsea - 1:     constants.NationalDexHorsea,
	constants.KantoDexSeadra - 1:     constants.NationalDexSeadra,
	constants.KantoDexKingdra - 1:    constants.NationalDexKingdra,
	constants.KantoDexGoldeen - 1:    constants.NationalDexGoldeen,
	constants.KantoDexSeaking - 1:    constants.NationalDexSeaking,
	constants.KantoDexStaryu - 1:     constants.NationalDexStaryu,
	constants.KantoDexStarmie - 1:    constants.NationalDexStarmie,
	constants.KantoDexMimeJr - 1:     constants.NationalDexMimeJr,
	constants.KantoDexMrMime - 1:     constants.NationalDexMrMime,
	constants.KantoDexMrRime - 1:     constants.NationalDexMrRime,
	constants.KantoDexScyther - 1:    constants.NationalDexScyther,
	constants.KantoDexScizor - 1:     constants.NationalDexScizor,
	constants.KantoDexKleavor - 1:    constants.NationalDexKleavor,
	constants.KantoDexSmoochum - 1:   constants.NationalDexSmoochum,
	constants.KantoDexJynx - 1:       constants.NationalDexJynx,
	constants.KantoDexElekid - 1:     constants.NationalDexElekid,
	constants.KantoDexElectabuzz - 1: constants.NationalDexElectabuzz,
	constants.KantoDexElectivire - 1: constants.NationalDexElectivire,
	constants.KantoDexMagby - 1:      constants.NationalDexMagby,
	constants.KantoDexMagmar - 1:     constants.NationalDexMagmar,
	constants.KantoDexMagmortar - 1:  constants.NationalDexMagmortar,
	constants.KantoDexPinsir - 1:     constants.NationalDexPinsir,
	constants.KantoDexTauros - 1:     constants.NationalDexTauros,
	constants.KantoDexMagikarp - 1:   constants.NationalDexMagikarp,
	constants.KantoDexGyarados - 1:   constants.NationalDexGyarados,
	constants.KantoDexLapras - 1:     constants.NationalDexLapras,
	constants.KantoDexDitto - 1:      constants.NationalDexDitto,
	constants.KantoDexEevee - 1:      constants.NationalDexEevee,
	constants.KantoDexVaporeon - 1:   constants.NationalDexVaporeon,
	constants.KantoDexJolteon - 1:    constants.NationalDexJolteon,
	constants.KantoDexFlareon - 1:    constants.NationalDexFlareon,
	constants.KantoDexEspeon - 1:     constants.NationalDexEspeon,
	constants.KantoDexUmbreon - 1:    constants.NationalDexUmbreon,
	constants.KantoDexLeafeon - 1:    constants.NationalDexLeafeon,
	constants.KantoDexGlaceon - 1:    constants.NationalDexGlaceon,
	constants.KantoDexSylveon - 1:    constants.NationalDexSylveon,
	constants.KantoDexPorygon - 1:    constants.NationalDexPorygon,
	constants.KantoDexPorygon2 - 1:   constants.NationalDexPorygon2,
	constants.KantoDexPorygonZ - 1:   constants.NationalDexPorygonZ,
	constants.KantoDexOmanyte - 1:    constants.NationalDexOmanyte,
	constants.KantoDexOmastar - 1:    constants.NationalDexOmastar,
	constants.KantoDexKabuto - 1:     constants.NationalDexKabuto,
	constants.KantoDexKabutops - 1:   constants.NationalDexKabutops,
	constants.KantoDexAerodactyl - 1: constants.NationalDexAerodactyl,
	constants.KantoDexMunchlax - 1:   constants.NationalDexMunchlax,
	constants.KantoDexSnorlax - 1:    constants.NationalDexSnorlax,
	constants.KantoDexArticuno - 1:   constants.NationalDexArticuno,
	constants.KantoDexZapdos - 1:     constants.NationalDexZapdos,
	constants.KantoDexMoltres - 1:    constants.NationalDexMoltres,
	constants.KantoDexDratini - 1:    constants.NationalDexDratini,
	constants.KantoDexDragonair - 1:  constants.NationalDexDragonair,
	constants.KantoDexDragonite - 1:  constants.NationalDexDragonite,
	constants.KantoDexMewtwo - 1:     constants.NationalDexMewtwo,
	constants.KantoDexMew - 1:        constants.NationalDexMew,
}

var hoennToNationalOrderTable = [constants.HoennDexCount - 1]constants.NationalDexOrder{
	constants.HoennDexTreecko - 1:    constants.NationalDexTreecko,
	constants.HoennDexGrovyle - 1:    constants.NationalDexGrovyle,
	constants.HoennDexSceptile - 1:   constants.NationalDexSceptile,
	constants.HoennDexTorchic - 1:    constants.NationalDexTorchic,
	constants.HoennDexCombusken - 1:  constants.NationalDexCombusken,
	constants.HoennDexBlaziken - 1:   constants.NationalDexBlaziken,
	constants.HoennDexMudkip - 1:     constants.NationalDexMudkip,
	constants.HoennDexMarshtomp - 1:  constants.NationalDexMarshtomp,
	constants.HoennDexSwampert - 1:   constants.NationalDexSwampert,
	constants.HoennDexPoochyena - 1:  constants.NationalDexPoochyena,
	constants.HoennDexMightyena - 1:  constants.NationalDexMightyena,
	constants.HoennDexZigzagoon - 1:  constants.NationalDexZigzagoon,
	constants.HoennDexLinoone - 1:    constants.NationalDexLinoone,
	constants.HoennDexObstagoon - 1:  constants.NationalDexObstagoon,
	constants.HoennDexWurmple - 1:    constants.NationalDexWurmple,
	constants.HoennDexSilcoon - 1:    constants.NationalDexSilcoon,
	constants.HoennDexBeautifly - 1:  constants.NationalDexBeautifly,
	constants.HoennDexCascoon - 1:    constants.NationalDexCascoon,
	constants.HoennDexDustox - 1:     constants.NationalDexDustox,
	constants.HoennDexLotad - 1:      constants.NationalDexLotad,
	constants.HoennDexLombre - 1:     constants.NationalDexLombre,
	constants.HoennDexLudicolo - 1:   constants.NationalDexLudicolo,
	constants.HoennDexSeedot - 1:     constants.NationalDexSeedot,
	constants.HoennDexNuzleaf - 1:    constants.NationalDexNuzleaf,
	constants.HoennDexShiftry - 1:    constants.NationalDexShiftry,
	constants.HoennDexTaillow - 1:    constants.NationalDexTaillow,
	constants.HoennDexSwellow - 1:    constants.NationalDexSwellow,
	constants.HoennDexWingull - 1:    constants.NationalDexWingull,
	constants.HoennDexPelipper - 1:   constants.NationalDexPelipper,
	constants.HoennDexRalts - 1:      constants.NationalDexRalts,
	constants.HoennDexKirlia - 1:     constants.NationalDexKirlia,
	constants.HoennDexGardevoir - 1:  constants.NationalDexGardevoir,
	constants.HoennDexGallade - 1:    constants.NationalDexGallade,
	constants.HoennDexSurskit - 1:    constants.NationalDexSurskit,
	constants.HoennDexMasquerain - 1: constants.NationalDexMasquerain,
	constants.HoennDexShroomish - 1:  constants.NationalDexShroomish,
	constants.HoennDexBreloom - 1:    constants.NationalDexBreloom,
	constants.HoennDexSlakoth - 1:    constants.NationalDexSlakoth,
	constants.HoennDexVigoroth - 1:   constants.NationalDexVigoroth,
	constants.HoennDexSlaking - 1:    constants.NationalDexSlaking,
	constants.HoennDexAbra - 1:       constants.NationalDexAbra,
	constants.HoennDexKadabra - 1:    constants.NationalDexKadabra,
	constants.HoennDexAlakazam - 1:   constants.NationalDexAlakazam,
	constants.HoennDexNincada - 1:    constants.NationalDexNincada,
	constants.HoennDexNinjask - 1:    constants.NationalDexNinjask,
	constants.HoennDexShedinja - 1:   constants.NationalDexShedinja,
	constants.HoennDexWhismur - 1:    constants.NationalDexWhismur,
	constants.HoennDexLoudred - 1:    constants.NationalDexLoudred,
	constants.HoennDexExploud - 1:    constants.NationalDexExploud,
	constants.HoennDexMakuhita - 1:   constants.NationalDexMakuhita,
	constants.HoennDexHariyama - 1:   constants.NationalDexHariyama,
	constants.HoennDexGoldeen - 1:    constants.NationalDexGoldeen,
	constants.HoennDexSeaking - 1:    constants.NationalDexSeaking,
	constants.HoennDexMagikarp - 1:   constants.NationalDexMagikarp,
	constants.HoennDexGyarados - 1:   constants.NationalDexGyarados,
	constants.HoennDexAzurill - 1:    constants.NationalDexAzurill,
	constants.HoennDexMarill - 1:     constants.NationalDexMarill,
	constants.HoennDexAzumarill - 1:  constants.NationalDexAzumarill,
	constants.HoennDexGeodude - 1:    constants.NationalDexGeodude,
	constants.HoennDexGraveler - 1:   constants.NationalDexGraveler,
	constants.HoennDexGolem - 1:      constants.NationalDexGolem,
	constants.HoennDexNosepass - 1:   constants.NationalDexNosepass,
	constants.HoennDexProbopass - 1:  constants.NationalDexProbopass,
	constants.HoennDexSkitty - 1:     constants.NationalDexSkitty,
	constants.HoennDexDelcatty - 1:   constants.NationalDexDelcatty,
	constants.HoennDexZubat - 1:      constants.NationalDexZubat,
	constants.HoennDexGolbat - 1:     constants.NationalDexGolbat,
	constants.HoennDexCrobat - 1:     constants.NationalDexCrobat,
	constants.HoennDexTentacool - 1:  constants.NationalDexTentacool,
	constants.HoennDexTentacruel - 1: constants.NationalDexTentacruel,
	constants.HoennDexSableye - 1:    constants.NationalDexSableye,
	constants.HoennDexMawile - 1:     constants.NationalDexMawile,
	constants.HoennDexAron - 1:       constants.NationalDexAron,
	constants.HoennDexLairon - 1:     constants.NationalDexLairon,
	constants.HoennDexAggron - 1:     constants.NationalDexAggron,
	constants.HoennDexMachop - 1:     constants.NationalDexMachop,
	constants.HoennDexMachoke - 1:    constants.NationalDexMachoke,
	constants.HoennDexMachamp - 1:    constants.NationalDexMachamp,
	constants.HoennDexMeditite - 1:   constants.NationalDexMeditite,
	constants.HoennDexMedicham - 1:   constants.NationalDexMedicham,
	constants.HoennDexElectrike - 1:  constants.NationalDexElectrike,
	constants.HoennDexManectric - 1:  constants.NationalDexManectric,
	constants.HoennDexPlusle - 1:     constants.NationalDexPlusle,
	constants.HoennDexMinun - 1:      constants.NationalDexMinun,
	constants.HoennDexMagnemite - 1:  constants.NationalDexMagnemite,
	constants.HoennDexMagneton - 1:   constants.NationalDexMagneton,
	constants.HoennDexMagnezone - 1:  constants.NationalDexMagnezone,
	constants.HoennDexVoltorb - 1:    constants.NationalDexVoltorb,
	constants.HoennDexElectrode - 1:  constants.NationalDexElectrode,
	constants.HoennDexVolbeat - 1:    constants.NationalDexVolbeat,
	constants.HoennDexIllumise - 1:   constants.NationalDexIllumise,
	constants.HoennDexOddish - 1:     constants.NationalDexOddish,
	constants.HoennDexGloom - 1:      constants.NationalDexGloom,
	constants.HoennDexVileplume - 1:  constants.NationalDexVileplume,
	constants.HoennDexBellossom - 1:  constants.NationalDexBellossom,
	constants.HoennDexDoduo - 1:      constants.NationalDexDoduo,
	constants.HoennDexDodrio - 1:     constants.NationalDexDodrio,
	constants.HoennDexBudew - 1:      constants.NationalDexBudew,
	constants.HoennDexRoselia - 1:    constants.NationalDexRoselia,
	constants.HoennDexRoserade - 1:   constants.NationalDexRoserade,
	constants.HoennDexGulpin - 1:     constants.NationalDexGulpin,
	constants.HoennDexSwalot - 1:     constants.NationalDexSwalot,
	constants.HoennDexCarvanha - 1:   constants.NationalDexCarvanha,
	constants.HoennDexSharpedo - 1:   constants.NationalDexSharpedo,
	constants.HoennDexWailmer - 1:    constants.NationalDexWailmer,
	constants.HoennDexWailord - 1:    constants.NationalDexWailord,
	constants.HoennDexNumel - 1:      constants.NationalDexNumel,
	constants.HoennDexCamerupt - 1:   constants.NationalDexCamerupt,
	constants.HoennDexSlugma - 1:     constants.NationalDexSlugma,
	constants.HoennDexMagcargo - 1:   constants.NationalDexMagcargo,
	constants.HoennDexTorkoal - 1:    constants.NationalDexTorkoal,
	constants.HoennDexGrimer - 1:     constants.NationalDexGrimer,
	constants.HoennDexMuk - 1:        constants.NationalDexMuk,
	constants.HoennDexKoffing - 1:    constants.NationalDexKoffing,
	constants.HoennDexWeezing - 1:    constants.NationalDexWeezing,
	constants.HoennDexSpoink - 1:     constants.NationalDexSpoink,
	constants.HoennDexGrumpig - 1:    constants.NationalDexGrumpig,
	constants.HoennDexSandshrew - 1:  constants.NationalDexSandshrew,
	constants.HoennDexSandslash - 1:  constants.NationalDexSandslash,
	constants.HoennDexSpinda - 1:     constants.NationalDexSpinda,
	constants.HoennDexSkarmory - 1:   constants.NationalDexSkarmory,
	constants.HoennDexTrapinch - 1:   constants.NationalDexTrapinch,
	constants.HoennDexVibrava - 1:    constants.NationalDexVibrava,
	constants.HoennDexFlygon - 1:     constants.NationalDexFlygon,
	constants.HoennDexCacnea - 1:     constants.NationalDexCacnea,
	constants.HoennDexCacturne - 1:   constants.NationalDexCacturne,
	constants.HoennDexSwablu - 1:     constants.NationalDexSwablu,
	constants.HoennDexAltaria - 1:    constants.NationalDexAltaria,
	constants.HoennDexZangoose - 1:   constants.NationalDexZangoose,
	constants.HoennDexSeviper - 1:    constants.NationalDexSeviper,
	constants.HoennDexLunatone - 1:   constants.NationalDexLunatone,
	constants.HoennDexSolrock - 1:    constants.NationalDexSolrock,
	constants.HoennDexBarboach - 1:   constants.NationalDexBarboach,
	constants.HoennDexWhiscash - 1:   constants.NationalDexWhiscash,
	constants.HoennDexCorphish - 1:   constants.NationalDexCorphish,
	constants.HoennDexCrawdaunt - 1:  constants.NationalDexCrawdaunt,
	constants.HoennDexBaltoy - 1:     constants.NationalDexBaltoy,
	constants.HoennDexClaydol - 1:    constants.NationalDexClaydol,
	constants.HoennDexLileep - 1:     constants.NationalDexLileep,
	constants.HoennDexCradily - 1:    constants.NationalDexCradily,
	constants.HoennDexAnorith - 1:    constants.NationalDexAnorith,
	constants.HoennDexArmaldo - 1:    constants.NationalDexArmaldo,
	constants.HoennDexIgglybuff - 1:  constants.NationalDexIgglybuff,
	constants.HoennDexJigglypuff - 1: constants.NationalDexJigglypuff,
	constants.HoennDexWigglytuff - 1: constants.NationalDexWigglytuff,
	constants.HoennDexFeebas - 1:     constants.NationalDexFeebas,
	constants.HoennDexMilotic - 1:    constants.NationalDexMilotic,
	constants.HoennDexCastform - 1:   constants.NationalDexCastform,
	constants.HoennDexStaryu - 1:     constants.NationalDexStaryu,
	constants.HoennDexStarmie - 1:    constants.NationalDexStarmie,
	constants.HoennDexKecleon - 1:    constants.NationalDexKecleon,
	constants.HoennDexShuppet - 1:    constants.NationalDexShuppet,
	constants.HoennDexBanette - 1:    constants.NationalDexBanette,
	constants.HoennDexDuskull - 1:    constants.NationalDexDuskull,
	constants.HoennDexDusclops - 1:   constants.NationalDexDusclops,
	constants.HoennDexDusknoir - 1:   constants.NationalDexDusknoir,
	constants.HoennDexTropius - 1:    constants.NationalDexTropius,
	constants.HoennDexChingling - 1:  constants.NationalDexChingling,
	constants.HoennDexChimecho - 1:   constants.NationalDexChimecho,
	constants.HoennDexAbsol - 1:      constants.NationalDexAbsol,
	constants.HoennDexVulpix - 1:     constants.NationalDexVulpix,
	constants.HoennDexNinetales - 1:  constants.NationalDexNinetales,
	constants.HoennDexPichu - 1:      constants.NationalDexPichu,
	constants.HoennDexPikachu - 1:    constants.NationalDexPikachu,
	constants.HoennDexRaichu - 1:     constants.NationalDexRaichu,
	constants.HoennDexPsyduck - 1:    constants.NationalDexPsyduck,
	constants.HoennDexGolduck - 1:    constants.NationalDexGolduck,
	constants.HoennDexWynaut - 1:     constants.NationalDexWynaut,
	constants.HoennDexWobbuffet - 1:  constants.NationalDexWobbuffet,
	constants.HoennDexNatu - 1:       constants.NationalDexNatu,
	constants.HoennDexXatu - 1:       constants.NationalDexXatu,
	constants.HoennDexGirafarig - 1:  constants.NationalDexGirafarig,
	constants.HoennDexFarigiraf - 1:  constants.NationalDexFarigiraf,
	constants.HoennDexPhanpy - 1:     constants.NationalDexPhanpy,
	constants.HoennDexDonphan - 1:    constants.NationalDexDonphan,
	constants.HoennDexPinsir - 1:     constants.NationalDexPinsir,
	constants.HoennDexHeracross - 1:  constants.NationalDexHeracross,
	constants.HoennDexRhyhorn - 1:    constants.NationalDexRhyhorn,
	constants.HoennDexRhydon - 1:     constants.NationalDexRhydon,
	constants.HoennDexRhyperior - 1:  constants.NationalDexRhyperior,
	constants.HoennDexSnorunt - 1:    constants.NationalDexSnorunt,
	constants.HoennDexGlalie - 1:     constants.NationalDexGlalie,
	constants.HoennDexFroslass - 1:   constants.NationalDexFroslass,
	constants.HoennDexSpheal - 1:     constants.NationalDexSpheal,
	constants.HoennDexSealeo - 1:     constants.NationalDexSealeo,
	constants.HoennDexWalrein - 1:    constants.NationalDexWalrein,
	constants.HoennDexClamperl - 1:   constants.NationalDexClamperl,
	constants.HoennDexHuntail - 1:    constants.NationalDexHuntail,
	constants.HoennDexGorebyss - 1:   constants.NationalDexGorebyss,
	constants.HoennDexRelicanth - 1:  constants.NationalDexRelicanth,
	constants.HoennDexCorsola - 1:    constants.NationalDexCorsola,
	constants.HoennDexCursola - 1:    constants.NationalDexCursola,
	constants.HoennDexChinchou - 1:   constants.NationalDexChinchou,
	constants.HoennDexLanturn - 1:    constants.NationalDexLanturn,
	constants.HoennDexLuvdisc - 1:    constants.NationalDexLuvdisc,
	constants.HoennDexHorsea - 1:     constants.NationalDexHorsea,
	constants.HoennDexSeadra - 1:     constants.NationalDexSeadra,
	constants.HoennDexKingdra - 1:    constants.NationalDexKingdra,
	constants.HoennDexBagon - 1:      constants.NationalDexBagon,
	constants.HoennDexShelgon - 1:    constants.NationalDexShelgon,
	constants.HoennDexSalamence - 1:  constants.NationalDexSalamence,
	constants.HoennDexBeldum - 1:     constants.NationalDexBeldum,
	constants.HoennDexMetang - 1:     constants.NationalDexMetang,
	constants.HoennDexMetagross - 1:  constants.NationalDexMetagross,
	constants.HoennDexRegirock - 1:   constants.NationalDexRegirock,
	constants.HoennDexRegice - 1:     constants.NationalDexRegice,
	constants.HoennDexRegisteel - 1:  constants.NationalDexRegisteel,
	constants.HoennDexLatias - 1:     constants.NationalDexLatias,
	constants.HoennDexLatios - 1:     constants.NationalDexLatios,
	constants.HoennDexKyogre - 1:     constants.NationalDexKyogre,
	constants.HoennDexGroudon - 1:    constants.NationalDexGroudon,
	constants.HoennDexRayquaza - 1:   constants.NationalDexRayquaza,
	constants.HoennDexJirachi - 1:    constants.NationalDexJirachi,
	constants.HoennDexDeoxys - 1:     constants.NationalDexDeoxys,
}

// NationalPokedexNumToSpecies devuelve la especie base correspondiente al número de Pokédex Nacional (PBH: NationalPokedexNumToSpecies).
func NationalPokedexNumToSpecies(snap *catalog.CatalogSnapshot, nationalNum constants.NationalDexOrder) constants.SpeciesID {
	if nationalNum == constants.NationalDexNone || snap == nil {
		return constants.SpeciesNone
	}
	for sp := constants.SpeciesID(1); sp < constants.NumSpecies; sp++ {
		if info, ok := snap.Species[sp]; ok && info.NatDexNum == nationalNum {
			return GetBaseSpeciesID(snap, sp)
		}
	}
	return constants.SpeciesNone
}

// KantoToNationalOrderTable devuelve una copia de solo lectura de sKantoToNationalOrder.
func KantoToNationalOrderTable() [constants.KantoDexCount - 1]constants.NationalDexOrder {
	return kantoToNationalOrderTable
}

// HoennToNationalOrderTable devuelve una copia de solo lectura de sHoennToNationalOrder.
func HoennToNationalOrderTable() [constants.HoennDexCount - 1]constants.NationalDexOrder {
	return hoennToNationalOrderTable
}

// NationalToKantoOrder convierte un índice Nacional a KantoDexOrder (0 si no pertenece; PBH: NationalToKantoOrder).
func NationalToKantoOrder(nationalNum constants.NationalDexOrder) constants.KantoDexOrder {
	if nationalNum == constants.NationalDexNone {
		return constants.KantoDexNone
	}
	for i, nat := range kantoToNationalOrderTable {
		if nat == nationalNum {
			return constants.KantoDexOrder(i + 1)
		}
	}
	return constants.KantoDexNone
}

// NationalToHoennOrder convierte un índice Nacional a HoennDexOrder (0 si no pertenece; PBH: NationalToHoennOrder).
func NationalToHoennOrder(nationalNum constants.NationalDexOrder) constants.HoennDexOrder {
	if nationalNum == constants.NationalDexNone {
		return constants.HoennDexNone
	}
	for i, nat := range hoennToNationalOrderTable {
		if nat == nationalNum {
			return constants.HoennDexOrder(i + 1)
		}
	}
	return constants.HoennDexNone
}

// NationalToRegionalOrder convierte un índice Nacional al índice regional (Hoenn o Kanto si isFRLG; PBH: NationalToRegionalOrder).
func NationalToRegionalOrder(nationalNum constants.NationalDexOrder, isFRLG bool) uint16 {
	if isFRLG {
		return uint16(NationalToKantoOrder(nationalNum))
	}
	return uint16(NationalToHoennOrder(nationalNum))
}

// SpeciesToNationalPokedexNum devuelve el número de Pokédex Nacional de species (PBH: SpeciesToNationalPokedexNum).
func SpeciesToNationalPokedexNum(snap *catalog.CatalogSnapshot, species constants.SpeciesID) constants.NationalDexOrder {
	s := SanitizeSpeciesID(snap, species)
	if s == constants.SpeciesNone {
		return constants.NationalDexNone
	}
	return getSpeciesInfo(snap, s).NatDexNum
}

// SpeciesToKantoPokedexNum devuelve el número de Pokédex de Kanto de species (PBH: SpeciesToKantoPokedexNum).
func SpeciesToKantoPokedexNum(snap *catalog.CatalogSnapshot, species constants.SpeciesID) constants.KantoDexOrder {
	if species == constants.SpeciesNone {
		return constants.KantoDexNone
	}
	return NationalToKantoOrder(getSpeciesInfo(snap, species).NatDexNum)
}

// SpeciesToHoennPokedexNum devuelve el número de Pokédex de Hoenn de species (PBH: SpeciesToHoennPokedexNum).
func SpeciesToHoennPokedexNum(snap *catalog.CatalogSnapshot, species constants.SpeciesID) constants.HoennDexOrder {
	if species == constants.SpeciesNone {
		return constants.HoennDexNone
	}
	return NationalToHoennOrder(getSpeciesInfo(snap, species).NatDexNum)
}

// SpeciesToRegionalPokedexNum devuelve el número de Pokédex regional de species (PBH: SpeciesToRegionalPokedexNum).
func SpeciesToRegionalPokedexNum(snap *catalog.CatalogSnapshot, species constants.SpeciesID, isFRLG bool) uint16 {
	if isFRLG {
		return uint16(SpeciesToKantoPokedexNum(snap, species))
	}
	return uint16(SpeciesToHoennPokedexNum(snap, species))
}

// KantoToNationalOrder convierte un KantoDexOrder válido a NationalDexOrder (PBH: KantoToNationalOrder).
func KantoToNationalOrder(kantoNum constants.KantoDexOrder) constants.NationalDexOrder {
	if kantoNum == constants.KantoDexNone || int(kantoNum-1) >= len(kantoToNationalOrderTable) {
		return constants.NationalDexNone
	}
	return kantoToNationalOrderTable[kantoNum-1]
}

// HoennToNationalOrder convierte un HoennDexOrder válido a NationalDexOrder (PBH: HoennToNationalOrder).
func HoennToNationalOrder(hoennNum constants.HoennDexOrder) constants.NationalDexOrder {
	if hoennNum == constants.HoennDexNone || int(hoennNum-1) >= len(hoennToNationalOrderTable) {
		return constants.NationalDexNone
	}
	return hoennToNationalOrderTable[hoennNum-1]
}

// RegionalToNationalOrder convierte un índice regional a NationalDexOrder (PBH: RegionalToNationalOrder).
func RegionalToNationalOrder(regionalNum uint16, isFRLG bool) constants.NationalDexOrder {
	if isFRLG {
		return KantoToNationalOrder(constants.KantoDexOrder(regionalNum))
	}
	return HoennToNationalOrder(constants.HoennDexOrder(regionalNum))
}

// SpeciesToPokedexNum devuelve el índice en Pokédex Nacional si está habilitada, o el índice regional
// (0xFFFF si no pertenece a la Pokédex regional; PBH: SpeciesToPokedexNum).
func SpeciesToPokedexNum(snap *catalog.CatalogSnapshot, species constants.SpeciesID, nationalDexEnabled bool, isFRLG bool) uint16 {
	if nationalDexEnabled {
		return uint16(SpeciesToNationalPokedexNum(snap, species))
	}
	reg := SpeciesToRegionalPokedexNum(snap, species, isFRLG)
	if reg != 0 && reg < constants.RegionalDexCount(isFRLG) {
		return reg
	}
	return 0xFFFF
}

// IsSpeciesInKantoDex indica si species pertenece a la Pokédex de Kanto.
// Nota: a diferencia del bug heredado en src/pokemon.c (donde NationalToKantoOrder devuelve 0 y 0 <= KANTO_DEX_COUNT
// evaluaba true), aquí se comprueba explícitamente != KantoDexNone && < KantoDexCount.
func IsSpeciesInKantoDex(snap *catalog.CatalogSnapshot, species constants.SpeciesID) bool {
	num := SpeciesToKantoPokedexNum(snap, species)
	return num != constants.KantoDexNone && uint16(num) < constants.KantoDexCount
}

// IsSpeciesInHoennDex indica si species pertenece a la Pokédex de Hoenn.
func IsSpeciesInHoennDex(snap *catalog.CatalogSnapshot, species constants.SpeciesID) bool {
	num := SpeciesToHoennPokedexNum(snap, species)
	return num != constants.HoennDexNone && uint16(num) < constants.HoennDexCount
}

// IsSpeciesInRegionalDex indica si species pertenece a la Pokédex regional activa (PBH: IsSpeciesInRegionalDex).
func IsSpeciesInRegionalDex(snap *catalog.CatalogSnapshot, species constants.SpeciesID, isFRLG bool) bool {
	if isFRLG {
		return IsSpeciesInKantoDex(snap, species)
	}
	return IsSpeciesInHoennDex(snap, species)
}
