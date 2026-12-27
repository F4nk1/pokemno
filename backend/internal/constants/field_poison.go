// PBH Ref: include/constants/field_poison.h
package constants

// FieldPoisonResult representa el resultado de aplicar daño por veneno fuera de combate.
type FieldPoisonResult uint8

const (
	FldPsnNone FieldPoisonResult = iota
	FldPsnPsn
	FldPsnFnt
)

// FieldPoisonWhiteout indica el resultado de comprobación de derrota total por veneno en el overworld.
type FieldPoisonWhiteout uint8

const (
	FldPsnNoWhiteout FieldPoisonWhiteout = iota
	FldPsnWhiteout
	FldPsnFrontierWhiteout
)