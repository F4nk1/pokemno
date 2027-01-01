// Extractor del dominio follower_messages
// (PBH: src/data/text/follower_messages.h -> data/follower_messages/follower_messages.json).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"fmt"
)

type followerMsgInfoJSON struct {
	Text   string `json:"text"`
	Script string `json:"script,omitempty"`
}

type followerMessagePoolJSON struct {
	Messages []followerMsgInfoJSON `json:"messages"`
	Script   string                `json:"script,omitempty"`
}

func extractFollowerMessages(pbhDir string) ([]outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/text/follower_messages.h"`)
	if err != nil {
		return nil, fmt.Errorf("preprocess follower_messages.h: %w", err)
	}
	staticStrs := extractStaticStrings(unit.Body)
	allArrs, err := parseAllArrays(unit.Body)
	if err != nil {
		return nil, err
	}

	pools := []struct {
		key string
		sym string
	}{
		{"happy", "gFollowerHappyMessages"},
		{"neutral", "gFollowerNeutralMessages"},
		{"sad", "gFollowerSadMessages"},
		{"upset", "gFollowerUpsetMessages"},
		{"angry", "gFollowerAngryMessages"},
		{"pensive", "gFollowerPensiveMessages"},
		{"love", "gFollowerLoveMessages"},
		{"surprise", "gFollowerSurpriseMessages"},
		{"curious", "gFollowerCuriousMessages"},
		{"music", "gFollowerMusicMessages"},
		{"poisoned", "gFollowerPoisonedMessages"},
	}

	result := make(map[string]followerMessagePoolJSON, len(pools))
	for _, p := range pools {
		node, ok := allArrs[p.sym]
		if !ok {
			return nil, fmt.Errorf("follower_messages: array %q not found", p.sym)
		}
		msgs := make([]followerMsgInfoJSON, 0, len(node.Items))
		for idx, elem := range node.Items {
			if !elem.Value.IsBrace || len(elem.Value.Items) == 0 {
				continue
			}
			txt, err := evalStringNode(elem.Value.Items[0].Value, unit.Syms, staticStrs)
			if err != nil {
				return nil, fmt.Errorf("%s[%d].text: %w", p.sym, idx, err)
			}
			var script string
			if len(elem.Value.Items) >= 2 {
				sym := evalIdentNode(elem.Value.Items[1].Value)
				if sym != "" && sym != "NULL" {
					script = sym
				}
			}
			msgs = append(msgs, followerMsgInfoJSON{Text: txt, Script: script})
		}
		result[p.key] = followerMessagePoolJSON{Messages: msgs}
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return nil, err
	}
	return []outputFile{{RelPath: "follower_messages/follower_messages.json", Data: data}}, nil
}
