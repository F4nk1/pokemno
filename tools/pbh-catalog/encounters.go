// Extractores de wild_encounters y heal_locations
// (PBH: src/data/wild_encounters.json -> data/wild_encounters/wild_encounters.json,
//       src/data/heal_locations.json  -> data/heal_locations.json).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type wildPokemonJSON struct {
	MinLevel uint8  `json:"min_level"`
	MaxLevel uint8  `json:"max_level"`
	Species  uint16 `json:"species"`
}

type wildPokemonInfoJSON struct {
	EncounterRate uint8             `json:"encounter_rate"`
	WildPokemon   []wildPokemonJSON `json:"wild_pokemon"`
}

type wildEncounterTypesJSON struct {
	LandMonsInfo      *wildPokemonInfoJSON `json:"land_mons_info,omitempty"`
	WaterMonsInfo     *wildPokemonInfoJSON `json:"water_mons_info,omitempty"`
	RockSmashMonsInfo *wildPokemonInfoJSON `json:"rock_smash_mons_info,omitempty"`
	FishingMonsInfo   *wildPokemonInfoJSON `json:"fishing_mons_info,omitempty"`
	HeadbuttMonsInfo  *wildPokemonInfoJSON `json:"headbutt_mons_info,omitempty"`
	HiddenMonsInfo    *wildPokemonInfoJSON `json:"hidden_mons_info,omitempty"`
}

type wildPokemonHeaderJSON struct {
	MapGroup       uint8                     `json:"map_group"`
	MapNum         uint8                     `json:"map_num"`
	EncounterTypes [4]wildEncounterTypesJSON `json:"encounter_types"`
}

type healLocationJSON struct {
	ID         string `json:"id,omitempty"`
	Map        string `json:"map,omitempty"`
	MapGroup   int8   `json:"map_group,omitempty"`
	MapNum     int8   `json:"map_num,omitempty"`
	X          uint16 `json:"x"`
	Y          uint16 `json:"y"`
	RespawnMap string `json:"respawn_map,omitempty"`
	RespawnNPC string `json:"respawn_npc,omitempty"`
	RespawnX   uint16 `json:"respawn_x,omitempty"`
	RespawnY   uint16 `json:"respawn_y,omitempty"`
}

func extractWildEncounters(pbhDir string) ([]outputFile, error) {
	unit, err := preprocessPBH(pbhDir, "")
	if err != nil {
		return nil, err
	}

	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "wild_encounters.json"))
	if err != nil {
		return nil, err
	}
	var doc struct {
		Groups []struct {
			Label      string            `json:"label"`
			ForMaps    bool              `json:"for_maps"`
			Encounters []json.RawMessage `json:"encounters"`
		} `json:"wild_encounter_groups"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}

	type rawMon struct {
		MinLevel uint8  `json:"min_level"`
		MaxLevel uint8  `json:"max_level"`
		Species  string `json:"species"`
	}
	type rawTable struct {
		EncounterRate uint8    `json:"encounter_rate"`
		Mons          []rawMon `json:"mons"`
	}

	convertTable := func(rawTbl json.RawMessage) (*wildPokemonInfoJSON, error) {
		if len(rawTbl) == 0 {
			return nil, nil
		}
		var rt rawTable
		if err := json.Unmarshal(rawTbl, &rt); err != nil {
			return nil, err
		}
		info := &wildPokemonInfoJSON{
			EncounterRate: rt.EncounterRate,
			WildPokemon:   make([]wildPokemonJSON, 0, len(rt.Mons)),
		}
		for _, m := range rt.Mons {
			spID, ok := unit.Syms[m.Species]
			if !ok {
				return nil, fmt.Errorf("unknown wild species %q", m.Species)
			}
			info.WildPokemon = append(info.WildPokemon, wildPokemonJSON{
				MinLevel: m.MinLevel,
				MaxLevel: m.MaxLevel,
				Species:  uint16(spID),
			})
		}
		return info, nil
	}

	var headers []wildPokemonHeaderJSON
	for _, grp := range doc.Groups {
		if !grp.ForMaps {
			continue
		}
		for _, rawEnc := range grp.Encounters {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(rawEnc, &fields); err != nil {
				return nil, err
			}
			var mapName string
			if err := json.Unmarshal(fields["map"], &mapName); err != nil {
				return nil, err
			}
			mapID, ok := unit.Syms[mapName]
			if !ok {
				return nil, fmt.Errorf("wild_encounters: unknown map %q", mapName)
			}
			hdr := wildPokemonHeaderJSON{
				MapGroup: uint8((mapID >> 8) & 0xFF),
				MapNum:   uint8(mapID & 0xFF),
			}

			// Replicar PBH wild_encounters_to_header.py: si existe tabla base sin sufijo horario,
			// se asigna a las 4 franjas (Morning/Day/Evening/Night); si existe sufijo específico, sobrescribe esa franja.
			todSuffixes := [4]string{"_morning", "_day", "_evening", "_night"}
			setArea := func(baseKey string, setter func(t *wildEncounterTypesJSON, info *wildPokemonInfoJSON)) error {
				if baseRaw, ok := fields[baseKey]; ok {
					info, err := convertTable(baseRaw)
					if err != nil {
						return fmt.Errorf("%s.%s: %w", mapName, baseKey, err)
					}
					for tod := 0; tod < 4; tod++ {
						setter(&hdr.EncounterTypes[tod], info)
					}
				}
				for tod, suf := range todSuffixes {
					if todRaw, ok := fields[baseKey+suf]; ok {
						info, err := convertTable(todRaw)
						if err != nil {
							return fmt.Errorf("%s.%s: %w", mapName, baseKey+suf, err)
						}
						setter(&hdr.EncounterTypes[tod], info)
					}
				}
				return nil
			}

			if err := setArea("land_mons", func(t *wildEncounterTypesJSON, info *wildPokemonInfoJSON) { t.LandMonsInfo = info }); err != nil {
				return nil, err
			}
			if err := setArea("water_mons", func(t *wildEncounterTypesJSON, info *wildPokemonInfoJSON) { t.WaterMonsInfo = info }); err != nil {
				return nil, err
			}
			if err := setArea("rock_smash_mons", func(t *wildEncounterTypesJSON, info *wildPokemonInfoJSON) { t.RockSmashMonsInfo = info }); err != nil {
				return nil, err
			}
			if err := setArea("fishing_mons", func(t *wildEncounterTypesJSON, info *wildPokemonInfoJSON) { t.FishingMonsInfo = info }); err != nil {
				return nil, err
			}
			if err := setArea("headbutt_mons", func(t *wildEncounterTypesJSON, info *wildPokemonInfoJSON) { t.HeadbuttMonsInfo = info }); err != nil {
				return nil, err
			}
			if err := setArea("hidden_mons", func(t *wildEncounterTypesJSON, info *wildPokemonInfoJSON) { t.HiddenMonsInfo = info }); err != nil {
				return nil, err
			}

			headers = append(headers, hdr)
		}
	}

	data, err := marshalDeterministic(headers)
	if err != nil {
		return nil, err
	}
	return []outputFile{{RelPath: "wild_encounters/wild_encounters.json", Data: data}}, nil
}

func extractHealLocations(pbhDir string) ([]outputFile, error) {
	unit, err := preprocessPBH(pbhDir, "")
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "heal_locations.json"))
	if err != nil {
		return nil, err
	}
	var doc struct {
		HealLocations []healLocationJSON `json:"heal_locations"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}

	for i := range doc.HealLocations {
		hl := &doc.HealLocations[i]
		if hl.Map != "" {
			mapID, ok := unit.Syms[hl.Map]
			if !ok {
				return nil, fmt.Errorf("heal_locations[%d]: unknown map %q", i, hl.Map)
			}
			hl.MapGroup = int8((mapID >> 8) & 0xFF)
			hl.MapNum = int8(mapID & 0xFF)
		}
	}

	data, err := marshalDeterministic(doc.HealLocations)
	if err != nil {
		return nil, err
	}
	return []outputFile{{RelPath: "heal_locations.json", Data: data}}, nil
}
