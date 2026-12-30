// PBH Ref: include/wonder_news.h, src/wonder_news.c
package events

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Constantes de tipos y límites de recompensa de Noticias Misteriosas (PBH: include/wonder_news.h, src/wonder_news.c:9-13).
const (
	WonderNewsNone         uint8 = 0
	WonderNewsRecvFriend   uint8 = 1
	WonderNewsRecvWireless uint8 = 2
	WonderNewsSent         uint8 = 3

	WonderNewsMaxSentReward uint8  = 4
	WonderNewsMaxReward     uint8  = 5
	WonderNewsStepCooldown  uint16 = 500
)

// WonderNewsSetReward asigna newsType y sortea la baya de recompensa correspondiente:
// - Recibido (friend/wireless): baya 16..30 (Razz..Nomel)
// - Enviado: baya 1..15 (Cheri..Iapapa)
// (PBH: WonderNews_SetReward en src/wonder_news.c:21-40).
func (mg *MysteryGiftSave) WonderNewsSetReward(newsType uint8, r *rng.RNG) {
	if mg == nil || r == nil {
		return
	}
	mg.NewsMetadata.NewsType = newsType & 0x03
	switch newsType {
	case WonderNewsRecvFriend, WonderNewsRecvWireless:
		mg.NewsMetadata.Berry = uint8((r.Random() % 15) + 16)
	case WonderNewsSent:
		mg.NewsMetadata.Berry = uint8((r.Random() % 15) + 1)
	}
}

// WonderNewsReset reinicia los metadatos de Noticias Misteriosas y el contador de pasos VAR_WONDER_NEWS_STEP_COUNTER
// (PBH: WonderNews_Reset en src/wonder_news.c:42-51).
func (mg *MysteryGiftSave) WonderNewsReset(ws *state.WorldState) {
	if mg != nil {
		mg.NewsMetadata = WonderNewsMetadata{}
	}
	if ws != nil {
		ws.VarSet(constants.VarWonderNewsStepCounter, 0)
	}
}

// WonderNewsIncrementStepCounter descuenta el enfriamiento de 500 pasos tras alcanzar 5 recompensas
// (PBH: WonderNews_IncrementStepCounter en src/wonder_news.c:54-66).
func (mg *MysteryGiftSave) WonderNewsIncrementStepCounter(ws *state.WorldState) {
	if mg == nil || ws == nil {
		return
	}
	if mg.NewsMetadata.RewardCounter >= WonderNewsMaxReward {
		steps := ws.VarGet(constants.VarWonderNewsStepCounter) + 1
		if steps >= WonderNewsStepCooldown {
			mg.NewsMetadata.RewardCounter = 0
			steps = 0
		}
		ws.VarSet(constants.VarWonderNewsStepCounter, steps)
	}
}

// WonderNewsGetRewardInfo evalúa el tipo de recompensa disponible y entrega el objeto baya cuando procede
// (PBH: WonderNews_GetRewardInfo / GetRewardType / GetRewardItem en src/wonder_news.c:69-113).
func (mg *MysteryGiftSave) WonderNewsGetRewardInfo(ws *state.WorldState) (reward constants.WonderNewsReward, item constants.Item) {
	if mg == nil || ws == nil {
		return constants.NewsRewardNone, constants.ItemNone
	}
	if !ws.FlagGet(constants.FlagSysMysteryGiftEnable) || !mg.ValidateSavedWonderNews() {
		return constants.NewsRewardNone, constants.ItemNone
	}
	meta := &mg.NewsMetadata
	if meta.RewardCounter >= WonderNewsMaxReward {
		return constants.NewsRewardAtMax, constants.ItemNone
	}
	switch meta.NewsType {
	case WonderNewsNone:
		return constants.NewsRewardWaiting, constants.ItemNone
	case WonderNewsRecvFriend:
		return constants.NewsRewardRecvSmall, mg.consumeWonderNewsBerry()
	case WonderNewsRecvWireless:
		return constants.NewsRewardRecvBig, mg.consumeWonderNewsBerry()
	case WonderNewsSent:
		if meta.SentRewardCounter < WonderNewsMaxSentReward-1 {
			if meta.SentRewardCounter < WonderNewsMaxSentReward {
				meta.SentRewardCounter++
			}
			return constants.NewsRewardSentSmall, mg.consumeWonderNewsBerry()
		}
		meta.SentRewardCounter = 0
		return constants.NewsRewardSentBig, mg.consumeWonderNewsBerry()
	default:
		return constants.NewsRewardNone, constants.ItemNone
	}
}

func (mg *MysteryGiftSave) consumeWonderNewsBerry() constants.Item {
	meta := &mg.NewsMetadata
	meta.NewsType = WonderNewsNone
	var item constants.Item
	if meta.Berry > 0 {
		item = constants.FirstBerryIndex + constants.Item(meta.Berry-1)
	}
	meta.Berry = 0
	if meta.RewardCounter < WonderNewsMaxReward {
		meta.RewardCounter++
	}
	return item
}
