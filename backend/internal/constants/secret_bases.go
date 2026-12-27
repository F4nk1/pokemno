// PBH Ref: include/constants/secret_bases.h
package constants

// SecretBaseStyle identifica el tipo visual/terreno de una Base Secreta.
type SecretBaseStyle uint8

const (
	SecretBaseRedCave SecretBaseStyle = 1 + iota
	SecretBaseBrownCave
	SecretBaseBlueCave
	SecretBaseYellowCave
	SecretBaseTree
	SecretBaseShrub
)

// Each secret base location is assigned an identifier value.
// The secret base's map is determined by (id / 10). The ones
// digit is used to differentiate secret bases using the same map.
// Therefore, each secret base map can be used by up to 10 different
// secret bases in the game.

// SecretBaseID identifica una ubicación concreta de Base Secreta.
type SecretBaseID uint8

// SecretBaseGroupOffset representa el desplazamiento de grupo (idx * 4) en la tabla
// de posiciones de entrada de Bases Secretas (map number, entrance warp id, x, y).
type SecretBaseGroupOffset uint8

// SecretBaseGroup calcula el desplazamiento (* 4) para el grupo de Base Secreta indicado.
func SecretBaseGroup(idx uint8) SecretBaseGroupOffset {
	return SecretBaseGroupOffset(idx * 4)
}

// SecretBaseIDToGroup convierte un SecretBaseID en su desplazamiento de grupo.
func SecretBaseIDToGroup(baseID SecretBaseID) SecretBaseGroupOffset {
	return SecretBaseGroup(uint8(baseID) / 10)
}

const (
	SecretBaseRedCave1_1 SecretBaseID = 1
	SecretBaseRedCave1_2 SecretBaseID = 2
	SecretBaseRedCave1_3 SecretBaseID = 3

	SecretBaseRedCave2_1 SecretBaseID = 11
	SecretBaseRedCave2_2 SecretBaseID = 12
	SecretBaseRedCave2_3 SecretBaseID = 13

	SecretBaseRedCave3_1 SecretBaseID = 21
	SecretBaseRedCave3_2 SecretBaseID = 22
	SecretBaseRedCave3_3 SecretBaseID = 23

	SecretBaseRedCave4_1 SecretBaseID = 31
	SecretBaseRedCave4_2 SecretBaseID = 32
	SecretBaseRedCave4_3 SecretBaseID = 33

	SecretBaseBrownCave1_1 SecretBaseID = 41
	SecretBaseBrownCave1_2 SecretBaseID = 42
	SecretBaseBrownCave1_3 SecretBaseID = 43

	SecretBaseBrownCave2_1 SecretBaseID = 51
	SecretBaseBrownCave2_2 SecretBaseID = 52
	SecretBaseBrownCave2_3 SecretBaseID = 53

	SecretBaseBrownCave3_1 SecretBaseID = 61
	SecretBaseBrownCave3_2 SecretBaseID = 62
	SecretBaseBrownCave3_3 SecretBaseID = 63

	SecretBaseBrownCave4_1 SecretBaseID = 71
	SecretBaseBrownCave4_2 SecretBaseID = 72
	SecretBaseBrownCave4_3 SecretBaseID = 73

	SecretBaseBlueCave1_1 SecretBaseID = 81
	SecretBaseBlueCave1_2 SecretBaseID = 82
	SecretBaseBlueCave1_3 SecretBaseID = 83

	SecretBaseBlueCave2_1 SecretBaseID = 91
	SecretBaseBlueCave2_2 SecretBaseID = 92
	SecretBaseBlueCave2_3 SecretBaseID = 93

	SecretBaseBlueCave3_1 SecretBaseID = 101
	SecretBaseBlueCave3_2 SecretBaseID = 102
	SecretBaseBlueCave3_3 SecretBaseID = 103

	SecretBaseBlueCave4_1 SecretBaseID = 111
	SecretBaseBlueCave4_2 SecretBaseID = 112
	SecretBaseBlueCave4_3 SecretBaseID = 113

	SecretBaseYellowCave1_1 SecretBaseID = 121
	SecretBaseYellowCave1_2 SecretBaseID = 122
	SecretBaseYellowCave1_3 SecretBaseID = 123

	SecretBaseYellowCave2_1 SecretBaseID = 131
	SecretBaseYellowCave2_2 SecretBaseID = 132
	SecretBaseYellowCave2_3 SecretBaseID = 133

	SecretBaseYellowCave3_1 SecretBaseID = 141
	SecretBaseYellowCave3_2 SecretBaseID = 142
	SecretBaseYellowCave3_3 SecretBaseID = 143

	SecretBaseYellowCave4_1 SecretBaseID = 151
	SecretBaseYellowCave4_2 SecretBaseID = 152
	SecretBaseYellowCave4_3 SecretBaseID = 153

	SecretBaseTree1_1 SecretBaseID = 161
	SecretBaseTree1_2 SecretBaseID = 162
	SecretBaseTree1_3 SecretBaseID = 163
	SecretBaseTree1_4 SecretBaseID = 164

	SecretBaseTree2_1 SecretBaseID = 171
	SecretBaseTree2_2 SecretBaseID = 172
	SecretBaseTree2_3 SecretBaseID = 173
	SecretBaseTree2_4 SecretBaseID = 174

	SecretBaseTree3_1 SecretBaseID = 181
	SecretBaseTree3_2 SecretBaseID = 182
	SecretBaseTree3_3 SecretBaseID = 183

	SecretBaseTree4_1 SecretBaseID = 191
	SecretBaseTree4_2 SecretBaseID = 192
	SecretBaseTree4_3 SecretBaseID = 193

	SecretBaseShrub1_1 SecretBaseID = 201
	SecretBaseShrub1_2 SecretBaseID = 202
	SecretBaseShrub1_3 SecretBaseID = 203
	SecretBaseShrub1_4 SecretBaseID = 204

	SecretBaseShrub2_1 SecretBaseID = 211
	SecretBaseShrub2_2 SecretBaseID = 212
	SecretBaseShrub2_3 SecretBaseID = 213

	SecretBaseShrub3_1 SecretBaseID = 221
	SecretBaseShrub3_2 SecretBaseID = 222
	SecretBaseShrub3_3 SecretBaseID = 223

	SecretBaseShrub4_1 SecretBaseID = 231
	SecretBaseShrub4_2 SecretBaseID = 232
	SecretBaseShrub4_3 SecretBaseID = 233
)

const (
	SecretBaseRedCave1    SecretBaseGroupOffset = 0 * 4
	SecretBaseRedCave2    SecretBaseGroupOffset = 1 * 4
	SecretBaseRedCave3    SecretBaseGroupOffset = 2 * 4
	SecretBaseRedCave4    SecretBaseGroupOffset = 3 * 4
	SecretBaseBrownCave1  SecretBaseGroupOffset = 4 * 4
	SecretBaseBrownCave2  SecretBaseGroupOffset = 5 * 4
	SecretBaseBrownCave3  SecretBaseGroupOffset = 6 * 4
	SecretBaseBrownCave4  SecretBaseGroupOffset = 7 * 4
	SecretBaseBlueCave1   SecretBaseGroupOffset = 8 * 4
	SecretBaseBlueCave2   SecretBaseGroupOffset = 9 * 4
	SecretBaseBlueCave3   SecretBaseGroupOffset = 10 * 4
	SecretBaseBlueCave4   SecretBaseGroupOffset = 11 * 4
	SecretBaseYellowCave1 SecretBaseGroupOffset = 12 * 4
	SecretBaseYellowCave2 SecretBaseGroupOffset = 13 * 4
	SecretBaseYellowCave3 SecretBaseGroupOffset = 14 * 4
	SecretBaseYellowCave4 SecretBaseGroupOffset = 15 * 4
	SecretBaseTree1       SecretBaseGroupOffset = 16 * 4
	SecretBaseTree2       SecretBaseGroupOffset = 17 * 4
	SecretBaseTree3       SecretBaseGroupOffset = 18 * 4
	SecretBaseTree4       SecretBaseGroupOffset = 19 * 4
	SecretBaseShrub1      SecretBaseGroupOffset = 20 * 4
	SecretBaseShrub2      SecretBaseGroupOffset = 21 * 4
	SecretBaseShrub3      SecretBaseGroupOffset = 22 * 4
	SecretBaseShrub4      SecretBaseGroupOffset = 23 * 4

	NumSecretBaseGroups uint8 = 24
)