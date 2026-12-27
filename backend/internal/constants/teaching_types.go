// PBH Ref: include/constants/teaching_types.h

package constants

// TeachingType indica cómo interactúa una especie con los movimientos enseñables
// (MT/MO y tutores).
//
// En PBH estos valores no se distinguen directamente en la ROM en tiempo de ejecución,
// sino que los procesa make_teachables.py al generar los learnsets enseñables; para
// ahorrar espacio en ROM, el campo ocupa 1 bit y el script lee el nombre de la constante,
// por lo que varios modos comparten el valor 1.
type TeachingType uint8

const (
	// DefaultLearning: usado en la mayoría de Pokémon; permite aprender todos los
	// movimientos universales.
	DefaultLearning TeachingType = 0

	// TMIlliterate: usado en Pokémon con moveset especial (Ditto, Smeargle, Magikarp, ...);
	// no puede aprender movimientos universales salvo que se añadan explícitamente a su
	// teachable learnset.
	TMIlliterate TeachingType = 1

	// AllTeachables: usado en Mew; permite aprender casi todos los movimientos enseñables
	// (MT o tutores), excluyendo los listados en SignatureTeachables.
	AllTeachables TeachingType = 1
)