// Extractor de intercambios NPC y cartas adjuntas
// (PBH: src/data/trade.h sIngameTrades + sIngameTradeMail -> data/social/ingame_trades.json).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type inGameTradeJSON struct {
	Nickname         string    `json:"nickname"`
	Species          uint16    `json:"species"`
	IVs              [6]uint8  `json:"ivs"`
	AbilityNum       uint8     `json:"ability_num,omitempty"`
	OTID             uint32    `json:"ot_id"`
	Conditions       [5]uint8  `json:"conditions,omitempty"`
	Personality      uint32    `json:"personality,omitempty"`
	HeldItem         uint16    `json:"held_item,omitempty"`
	MailNum          uint8     `json:"mail_num"`
	OTName           string    `json:"ot_name"`
	OTGender         uint8     `json:"ot_gender,omitempty"`
	Sheen            uint8     `json:"sheen,omitempty"`
	RequestedSpecies uint16    `json:"requested_species"`
}

type inGameTradesCatalogJSON struct {
	Trades []inGameTradeJSON `json:"trades,omitempty"`
	Mail   [][9]uint16       `json:"mail,omitempty"`
}

func extractInGameTrades(pbhDir string) ([]outputFile, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "trade.h"))
	if err != nil {
		return nil, err
	}
	src := string(raw)

	tStart := strings.Index(src, "const struct InGameTrade sIngameTrades")
	if tStart < 0 {
		return nil, fmt.Errorf("sIngameTrades not found in src/data/trade.h")
	}
	tradesDecl, err := extractBalancedDecl(src[tStart:])
	if err != nil {
		return nil, fmt.Errorf("sIngameTrades slice: %w", err)
	}

	mStart := strings.Index(src, "static const u16 sIngameTradeMail")
	if mStart < 0 {
		return nil, fmt.Errorf("sIngameTradeMail not found in src/data/trade.h")
	}
	mailDecl, err := extractBalancedDecl(src[mStart:])
	if err != nil {
		return nil, fmt.Errorf("sIngameTradeMail slice: %w", err)
	}

	body := `
#include "constants/trade.h"
#include "constants/easy_chat.h"
` + tradesDecl + "\n" + mailDecl + "\n"

	unit, err := preprocessPBH(pbhDir, body)
	if err != nil {
		return nil, fmt.Errorf("preprocess trade.h: %w", err)
	}
	staticStrs := extractStaticStrings(unit.Body)

	// 1. sIngameTrades
	tArr, err := parseArrayInitializer(unit.Body, "sIngameTrades")
	if err != nil {
		return nil, err
	}
	byIdx := make(map[int]inGameTradeJSON, len(tArr.Items))
	var indices []int
	for idx, item := range tArr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return nil, fmt.Errorf("sIngameTrades[%d] index: %w", idx, err)
			}
		}
		var tr inGameTradeJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "nickname":
				tr.Nickname, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "species":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				tr.Species = uint16(v)
			case "ivs":
				if !field.Value.IsBrace || len(field.Value.Items) != 6 {
					return nil, fmt.Errorf("sIngameTrades[%d].ivs expected 6 elements", id)
				}
				for i, sub := range field.Value.Items {
					var v int64
					v, err = evalIntNode(sub.Value, unit.Syms)
					if err != nil {
						break
					}
					tr.IVs[i] = uint8(v)
				}
			case "abilityNum":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				tr.AbilityNum = uint8(v)
			case "otId":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				tr.OTID = uint32(v)
			case "conditions":
				if !field.Value.IsBrace || len(field.Value.Items) != 5 {
					return nil, fmt.Errorf("sIngameTrades[%d].conditions expected 5 elements", id)
				}
				for i, sub := range field.Value.Items {
					var v int64
					v, err = evalIntNode(sub.Value, unit.Syms)
					if err != nil {
						break
					}
					tr.Conditions[i] = uint8(v)
				}
			case "personality":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				tr.Personality = uint32(v)
			case "heldItem":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				tr.HeldItem = uint16(v)
			case "mailNum":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				tr.MailNum = uint8(v) // -1 en C -> 0xFF (constants.MailNone)
			case "otName":
				tr.OTName, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "otGender":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				tr.OTGender = uint8(v)
			case "sheen":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				tr.Sheen = uint8(v)
			case "requestedSpecies":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				tr.RequestedSpecies = uint16(v)
			default:
				return nil, fmt.Errorf("sIngameTrades[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return nil, fmt.Errorf("sIngameTrades[%d].%s: %w", id, path, err)
			}
		}
		if _, exists := byIdx[int(id)]; !exists {
			indices = append(indices, int(id))
		}
		byIdx[int(id)] = tr
	}
	sort.Ints(indices)
	trades := make([]inGameTradeJSON, 0, len(indices))
	for _, id := range indices {
		trades = append(trades, byIdx[id])
	}

	// 2. sIngameTradeMail
	mArr, err := parseArrayInitializer(unit.Body, "sIngameTradeMail")
	if err != nil {
		return nil, err
	}
	mails := make([][9]uint16, 0, len(mArr.Items))
	for idx, elem := range mArr.Items {
		if !elem.Value.IsBrace {
			continue
		}
		var words [9]uint16
		for wi, sub := range elem.Value.Items {
			if wi >= 9 {
				break
			}
			v, err := evalIntNode(sub.Value, unit.Syms)
			if err != nil {
				return nil, fmt.Errorf("sIngameTradeMail[%d][%d]: %w", idx, wi, err)
			}
			words[wi] = uint16(v)
		}
		mails = append(mails, words)
	}

	doc := inGameTradesCatalogJSON{
		Trades: trades,
		Mail:   mails,
	}
	data, err := marshalDeterministic(doc)
	if err != nil {
		return nil, err
	}
	return []outputFile{{RelPath: "social/ingame_trades.json", Data: data}}, nil
}
