// PBH Ref: include/constants/slot_machine.h
package constants

// SlotMachineCount es el total de máquinas tragaperras del Casino de Ciudad Malvalona.
const SlotMachineCount = 12

// SlotMachineID identifica el perfil de probabilidad/suerte de una máquina tragaperras.
type SlotMachineID uint8

const (
	SlotMachineUnluckiest SlotMachineID = iota
	SlotMachineUnluckier
	SlotMachineUnlucky
	SlotMachineLucky
	SlotMachineLuckier
	SlotMachineLuckiest
	NumSlotMachineIDs
)