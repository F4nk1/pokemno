// PBH Ref: include/money.h, src/money.c
// Nota de portado: en el servidor autoritativo no se usa clave XOR de memoria GBA;
// se preservan al 100% los límites, saturación por overflow y comprobaciones de saldo de PBH.
package shop

// Constantes de dinero (PBH: include/money.h:4-15).
const (
	MaxMoney       uint32 = 999999
	MaxMoneyDigits uint8  = 6
)

// IsEnoughMoney devuelve true si balance >= cost (PBH: IsEnoughMoney).
func IsEnoughMoney(balance, cost uint32) bool {
	return balance >= cost
}

// AddMoney suma toAdd a *balance saturando en MaxMoney y protegiendo contra overflow uint32 (PBH: AddMoney).
func AddMoney(balance *uint32, toAdd uint32) {
	if balance == nil {
		return
	}
	cur := *balance
	if cur >= MaxMoney || toAdd > MaxMoney-cur {
		*balance = MaxMoney
		return
	}
	next := cur + toAdd
	if next < cur || next > MaxMoney {
		*balance = MaxMoney
		return
	}
	*balance = next
}

// RemoveMoney resta toSub de *balance saturando en 0 sin underflow (PBH: RemoveMoney).
func RemoveMoney(balance *uint32, toSub uint32) {
	if balance == nil {
		return
	}
	if *balance < toSub {
		*balance = 0
		return
	}
	*balance -= toSub
}
