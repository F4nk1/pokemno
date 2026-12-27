// PBH Ref: include/constants/field_tasks.h
package constants

// StepCallback identifica los callbacks por paso ejecutados en mapas con mecánicas especiales.
type StepCallback uint8

const (
	StepCBDummy StepCallback = iota
	StepCBAsh
	StepCBFortreeBridge
	StepCBPacifidlogBridge
	StepCBSootopolisIce
	StepCBTruck
	StepCBSecretBase
	StepCBCrackedFloor
	StepCBIcefallCave
)