// PBH Ref: include/berry_powder.h, src/berry_powder.c
// Nota de portado: se descartan las ventanas UI GBA y el cifrado XOR de SaveBlock2;
// se preserva exactamente el límite MaxBerryPowder (99999) y los retornos booleanos de PBH.
package shop

// MaxBerryPowder es la capacidad máxima del Bote Polvo (PBH: #define MAX_BERRY_POWDER 99999 en src/berry_powder.c:14).
const MaxBerryPowder uint32 = 99999

// HasEnoughBerryPowder indica si powder >= cost (PBH: HasEnoughBerryPowder_).
func HasEnoughBerryPowder(powder, cost uint32) bool {
	return powder >= cost
}

// GiveBerryPowder añade amountToAdd a *powder.
// Si el resultado excede MaxBerryPowder (o hace overflow uint32), satura en MaxBerryPowder y devuelve false;
// en caso contrario actualiza *powder y devuelve true (PBH: GiveBerryPowder en src/berry_powder.c:152-167).
func GiveBerryPowder(powder *uint32, amountToAdd uint32) bool {
	if powder == nil {
		return false
	}
	cur := *powder
	if cur > MaxBerryPowder || amountToAdd > MaxBerryPowder-cur {
		*powder = MaxBerryPowder
		return false
	}
	*powder = cur + amountToAdd
	return true
}

// TakeBerryPowder descuenta cost de *powder si hay saldo suficiente y devuelve true, o false sin modificar *powder
// (PBH: TakeBerryPowder en src/berry_powder.c:169-177).
func TakeBerryPowder(powder *uint32, cost uint32) bool {
	if powder == nil || !HasEnoughBerryPowder(*powder, cost) {
		return false
	}
	*powder -= cost
	return true
}
