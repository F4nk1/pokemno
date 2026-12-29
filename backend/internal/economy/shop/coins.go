// PBH Ref: include/coins.h, src/coins.c
// Nota de portado: se descarta la ventana UI GBA y el cifrado XOR en RAM;
// se conserva exactamente la aritmética saturada de fichas con constants.MaxCoins (9999).
package shop

import "github.com/F4nk1/pokemno/backend/internal/constants"

// AddCoins suma toAdd a *coins saturando en constants.MaxCoins.
// Devuelve false si *coins ya estaba en >= MaxCoins, replicando exactamente src/coins.c:55-72.
func AddCoins(coins *uint16, toAdd uint16) bool {
	if coins == nil {
		return false
	}
	owned := *coins
	if owned >= constants.MaxCoins {
		return false
	}
	next := owned + toAdd
	if next < owned || next > constants.MaxCoins {
		next = constants.MaxCoins
	}
	*coins = next
	return true
}

// RemoveCoins resta toSub de *coins si *coins >= toSub y devuelve true, o false sin modificar *coins
// (PBH: RemoveCoins en src/coins.c:74-82).
func RemoveCoins(coins *uint16, toSub uint16) bool {
	if coins == nil || *coins < toSub {
		return false
	}
	*coins -= toSub
	return true
}
