// Parser genérico de inicializadores designados de C ({ [KEY] = { .field = val } })
// y extractor de tablas de cadenas estáticas en headers PBH ya preprocesados.
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"fmt"
	"strconv"
	"strings"
)

type initNode struct {
	IsBrace bool
	Tokens  []cToken   // si !IsBrace: expresión plana (tokens)
	Items   []initItem // si IsBrace: elementos dentro de { ... }
}

type initItem struct {
	IndexTokens  []cToken // si empezó con `[expr] =`
	Index2Tokens []cToken // si empezó con `[expr1][expr2] =`
	FieldPath    []string // si empezó con `.a.b =`
	FieldIndex   []cToken // si empezó con `.field[expr] =`
	Value        initNode
}

// extractStaticStrings extrae todas las declaraciones `const u8 <name>[] = "..." "..." ;`
// presentes en un cuerpo C preprocesado.
func extractStaticStrings(src string) map[string]string {
	toks := tokenizeC(src)
	res := make(map[string]string)
	for i := 0; i+4 < len(toks); i++ {
		if toks[i].kind == tokIdent && toks[i].val == "u8" &&
			toks[i+1].kind == tokIdent &&
			toks[i+2].val == "[" && toks[i+3].val == "]" && toks[i+4].val == "=" {
			name := toks[i+1].val
			j := i + 5
			var sb strings.Builder
			ok := false
			for j < len(toks) && toks[j].val != ";" {
				if toks[j].kind == tokString {
					s, err := unquoteCString(toks[j].val)
					if err == nil {
						sb.WriteString(s)
						ok = true
					}
				}
				j++
			}
			if ok {
				res[name] = cleanPBHText(sb.String())
			}
			i = j
		}
	}
	return res
}

// parseAllArrays localiza todas las declaraciones `<name>[...] = { ... };` en src
// y devuelve un mapa nombre -> nodo de inicialización.
func parseAllArrays(src string) (map[string]initNode, error) {
	toks := tokenizeC(src)
	res := make(map[string]initNode)
	for i := 0; i+3 < len(toks); i++ {
		if toks[i].kind == tokIdent && toks[i+1].val == "[" {
			name := toks[i].val
			j := i + 2
			depth := 1
			for j < len(toks) && depth > 0 {
				if toks[j].val == "[" {
					depth++
				} else if toks[j].val == "]" {
					depth--
				}
				j++
			}
			// Soportar arrays 2D tipo `arr[][2] = { ... }`
			for j < len(toks) && toks[j].val == "[" {
				j++
				depth = 1
				for j < len(toks) && depth > 0 {
					if toks[j].val == "[" {
						depth++
					} else if toks[j].val == "]" {
						depth--
					}
					j++
				}
			}
			if j < len(toks) && toks[j].val == "=" {
				j++
				node, nextPos, err := parseInitNode(toks, j)
				if err != nil {
					return nil, fmt.Errorf("array %s: %w", name, err)
				}
				if node.IsBrace {
					res[name] = node
				}
				i = nextPos - 1
			}
		}
	}
	return res, nil
}

// parseArrayInitializer localiza `<arrayName>[...] = { ... };` en src y parsea su árbol de inicializadores.
func parseArrayInitializer(src, arrayName string) (*initNode, error) {
	toks := tokenizeC(src)
	for i := 0; i+3 < len(toks); i++ {
		if toks[i].kind == tokIdent && toks[i].val == arrayName && toks[i+1].val == "[" {
			j := i + 2
			depth := 1
			for j < len(toks) && depth > 0 {
				if toks[j].val == "[" {
					depth++
				} else if toks[j].val == "]" {
					depth--
				}
				j++
			}
			// Soportar arrays 2D tipo `arr[][2048] = { ... }`
			for j < len(toks) && toks[j].val == "[" {
				j++
				depth = 1
				for j < len(toks) && depth > 0 {
					if toks[j].val == "[" {
						depth++
					} else if toks[j].val == "]" {
						depth--
					}
					j++
				}
			}
			if j < len(toks) && toks[j].val == "=" {
				j++
				node, _, err := parseInitNode(toks, j)
				if err != nil {
					return nil, fmt.Errorf("array %s: %w", arrayName, err)
				}
				return &node, nil
			}
		}
	}
	return nil, fmt.Errorf("array %q not found", arrayName)
}

func parseInitNode(toks []cToken, pos int) (initNode, int, error) {
	// Saltar casts de literal compuesto tipo `(const struct X[])` delante de `{`
	if pos < len(toks) && toks[pos].val == "(" {
		j := pos + 1
		depth := 1
		for j < len(toks) && depth > 0 {
			if toks[j].val == "(" {
				depth++
			} else if toks[j].val == ")" {
				depth--
			}
			j++
		}
		if j < len(toks) && toks[j].val == "{" {
			pos = j
		}
	}
	if pos < len(toks) && toks[pos].val == "{" {
		pos++ // '{'
		var items []initItem
		for pos < len(toks) && toks[pos].val != "}" {
			if toks[pos].val == "," {
				pos++
				continue
			}
			var item initItem
			if toks[pos].val == "[" {
				pos++
				start := pos
				depth := 1
				for pos < len(toks) && depth > 0 {
					if toks[pos].val == "[" {
						depth++
					} else if toks[pos].val == "]" {
						depth--
					}
					if depth > 0 {
						pos++
					}
				}
				item.IndexTokens = toks[start:pos]
				if pos < len(toks) && toks[pos].val == "]" {
					pos++
				}
				// Soportar índice 2D tipo `[DIFFICULTY_NORMAL][TRAINER_NONE] =`
				if pos < len(toks) && toks[pos].val == "[" {
					pos++
					start2 := pos
					depth = 1
					for pos < len(toks) && depth > 0 {
						if toks[pos].val == "[" {
							depth++
						} else if toks[pos].val == "]" {
							depth--
						}
						if depth > 0 {
							pos++
						}
					}
					item.Index2Tokens = toks[start2:pos]
					if pos < len(toks) && toks[pos].val == "]" {
						pos++
					}
				}
				if pos < len(toks) && toks[pos].val == "=" {
					pos++
				}
			} else if toks[pos].val == "." {
				for pos < len(toks) && toks[pos].val == "." {
					pos++
					if pos < len(toks) && toks[pos].kind == tokIdent {
						item.FieldPath = append(item.FieldPath, toks[pos].val)
						pos++
					}
				}
				// Soportar campo indexado tipo `.tagMaxMembers[POOL_TAG_LEAD] =`
				if pos < len(toks) && toks[pos].val == "[" {
					pos++
					startIdx := pos
					depth := 1
					for pos < len(toks) && depth > 0 {
						if toks[pos].val == "[" {
							depth++
						} else if toks[pos].val == "]" {
							depth--
						}
						if depth > 0 {
							pos++
						}
					}
					item.FieldIndex = toks[startIdx:pos]
					if pos < len(toks) && toks[pos].val == "]" {
						pos++
					}
				}
				if pos < len(toks) && toks[pos].val == "=" {
					pos++
				}
			}
			val, nextPos, err := parseInitNode(toks, pos)
			if err != nil {
				return initNode{}, pos, err
			}
			item.Value = val
			items = append(items, item)
			pos = nextPos
			if pos < len(toks) && toks[pos].val == "," {
				pos++
			}
		}
		if pos >= len(toks) || toks[pos].val != "}" {
			return initNode{}, pos, fmt.Errorf("unclosed '{'")
		}
		return initNode{IsBrace: true, Items: items}, pos + 1, nil
	}

	// Expresión escalar hasta ',' o '}' a profundidad 0
	start := pos
	depthParen := 0
	depthBrack := 0
	for pos < len(toks) {
		v := toks[pos].val
		if v == "(" {
			depthParen++
		} else if v == ")" {
			depthParen--
		} else if v == "[" {
			depthBrack++
		} else if v == "]" {
			depthBrack--
		} else if (v == "," || v == "}" || v == ";") && depthParen == 0 && depthBrack == 0 {
			break
		}
		pos++
	}
	return initNode{IsBrace: false, Tokens: toks[start:pos]}, pos, nil
}

// evalStringNode resuelve una cadena C (literales concatenados, condicional ternario de cadenas,
// o referencia a una tabla estática `s*Description` / `gNotDoneYetDescription`).
func evalStringNode(n initNode, syms map[string]int64, staticStrs map[string]string) (string, error) {
	if n.IsBrace {
		return "", fmt.Errorf("expected string expression, got brace initializer")
	}
	toks := stripCasts(n.Tokens)
	if len(toks) == 0 {
		return "", nil
	}
	// Condicional ternario sobre cadenas: `cond ? str1 : str2`
	if qIdx := findTopLevelOp(toks, "?"); qIdx >= 0 {
		cIdx := findMatchingColon(toks, qIdx)
		if cIdx < 0 {
			return "", fmt.Errorf("malformed ternary string expression")
		}
		cond, err := evalConstTokens(toks[:qIdx], syms)
		if err != nil {
			return "", fmt.Errorf("ternary string cond: %w", err)
		}
		branch := toks[qIdx+1 : cIdx]
		if cond == 0 {
			branch = toks[cIdx+1:]
		}
		return evalStringNode(initNode{Tokens: branch}, syms, staticStrs)
	}
	// Referencia a una cadena estática o identificador simbólico
	if len(toks) == 1 && toks[0].kind == tokIdent {
		if s, ok := staticStrs[toks[0].val]; ok {
			return s, nil
		}
		// Símbolo externo (p. ej. gNotDoneYetDescription, BattleFrontier_Lounge5_Text_*)
		return toks[0].val, nil
	}
	var sb strings.Builder
	hasStr := false
	for _, t := range toks {
		if t.kind == tokString {
			s, err := unquoteCString(t.val)
			if err != nil {
				return "", err
			}
			sb.WriteString(s)
			hasStr = true
		} else if t.kind == tokIdent {
			// ej. `const u8` residual tras cast
			continue
		} else if t.val == "(" || t.val == ")" {
			continue
		} else {
			return "", fmt.Errorf("unexpected token %q in string expression", t.val)
		}
	}
	if !hasStr {
		return "", fmt.Errorf("no string literal found in expression")
	}
	return cleanPBHText(sb.String()), nil
}

func evalIdentNode(n initNode) string {
	toks := stripCasts(n.Tokens)
	for _, t := range toks {
		if t.kind == tokIdent {
			return t.val
		}
	}
	return ""
}

func evalIntNode(n initNode, syms map[string]int64) (int64, error) {
	if n.IsBrace {
		return 0, fmt.Errorf("expected integer expression, got brace")
	}
	return evalConstTokens(n.Tokens, syms)
}

func evalBoolNode(n initNode, syms map[string]int64) (bool, error) {
	v, err := evalIntNode(n, syms)
	return v != 0, err
}

func stripCasts(toks []cToken) []cToken {
	for len(toks) >= 3 && toks[0].val == "(" {
		// Quitar paréntesis envolvente solo si es un cast de tipo tipo `(const u8[])` o `(const u8 *)`
		if toks[1].kind == tokIdent && (toks[1].val == "const" || toks[1].val == "u8" || toks[1].val == "char") {
			depth := 0
			end := -1
			for i, t := range toks {
				if t.val == "(" {
					depth++
				} else if t.val == ")" {
					depth--
					if depth == 0 {
						end = i
						break
					}
				}
			}
			if end > 0 && end < len(toks)-1 {
				toks = toks[end+1:]
				continue
			}
		}
		break
	}
	// Quitar paréntesis exteriores si envuelven toda la expresión
	for len(toks) >= 2 && toks[0].val == "(" && toks[len(toks)-1].val == ")" {
		depth := 0
		wrapsAll := true
		for i := 0; i < len(toks)-1; i++ {
			if toks[i].val == "(" {
				depth++
			} else if toks[i].val == ")" {
				depth--
				if depth == 0 {
					wrapsAll = false
					break
				}
			}
		}
		if wrapsAll {
			toks = toks[1 : len(toks)-1]
		} else {
			break
		}
	}
	return toks
}

func findTopLevelOp(toks []cToken, op string) int {
	depth := 0
	for i, t := range toks {
		if t.val == "(" || t.val == "[" || t.val == "{" {
			depth++
		} else if t.val == ")" || t.val == "]" || t.val == "}" {
			depth--
		} else if depth == 0 && t.val == op {
			return i
		}
	}
	return -1
}

func findMatchingColon(toks []cToken, qIdx int) int {
	depth := 0
	qDepth := 0
	for i := qIdx + 1; i < len(toks); i++ {
		v := toks[i].val
		if v == "(" || v == "[" || v == "{" {
			depth++
		} else if v == ")" || v == "]" || v == "}" {
			depth--
		} else if depth == 0 {
			if v == "?" {
				qDepth++
			} else if v == ":" {
				if qDepth == 0 {
					return i
				}
				qDepth--
			}
		}
	}
	return -1
}

func unquoteCString(raw string) (string, error) {
	// Go's strconv.Unquote soporta \n, \t, \", \\; PBH usa también \l, \p, \$, etc. en textos GBA.
	if len(raw) < 2 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return "", fmt.Errorf("invalid C string %q", raw)
	}
	inner := raw[1 : len(raw)-1]
	var sb strings.Builder
	for i := 0; i < len(inner); i++ {
		if inner[i] != '\\' || i+1 >= len(inner) {
			sb.WriteByte(inner[i])
			continue
		}
		i++
		switch inner[i] {
		case 'n':
			sb.WriteByte('\n')
		case 'r':
			sb.WriteByte('\r')
		case 't':
			sb.WriteByte('\t')
		case '"':
			sb.WriteByte('"')
		case '\\':
			sb.WriteByte('\\')
		case '\'':
			sb.WriteByte('\'')
		case 'l', 'p':
			// Saltos de línea/párrafo propios de PBH GBA -> newline UTF-8
			sb.WriteByte('\n')
		case '$':
			// Fin de cadena explícito de charmap GBA -> ignorar
		default:
			// Conservar cualquier otro escape literal sin romper
			sb.WriteByte('\\')
			sb.WriteByte(inner[i])
		}
	}
	return sb.String(), nil
}

// cleanPBHText limpia marcadores de formato puramente de GBA si aparecieran y mantiene UTF-8 fiel.
func cleanPBHText(s string) string {
	return s
}

func formatUintKey(id int64) string {
	return strconv.FormatInt(id, 10)
}
