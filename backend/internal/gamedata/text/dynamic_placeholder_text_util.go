// PBH Ref: include/dynamic_placeholder_text_util.h, src/dynamic_placeholder_text_util.c
package text

import (
	"strconv"
	"strings"
)

// DynamicPlaceholderSlots es la capacidad fija del arreglo sStringPointers[8] en PBH.
const DynamicPlaceholderSlots = 8

// DynamicPlaceholders encapsula los 8 punteros/cadenas de placeholders dinámicos
// por sesión (reemplaza la variable global static EWRAM_DATA sStringPointers[8]).
type DynamicPlaceholders struct {
	slots [DynamicPlaceholderSlots]string
}

// Reset limpia los 8 slots (DynamicPlaceholderTextUtil_Reset en src/dynamic_placeholder_text_util.c).
func (d *DynamicPlaceholders) Reset() {
	for i := range d.slots {
		d.slots[i] = ""
	}
}

// SetPlaceholder asigna val al slot idx si idx < 8
// (DynamicPlaceholderTextUtil_SetPlaceholderPtr en src/dynamic_placeholder_text_util.c).
func (d *DynamicPlaceholders) SetPlaceholder(idx uint8, val string) {
	if int(idx) < len(d.slots) {
		d.slots[idx] = val
	}
}

// GetPlaceholder devuelve el valor del slot idx (o "" si idx >= 8)
// (DynamicPlaceholderTextUtil_GetPlaceholderPtr en src/dynamic_placeholder_text_util.c).
func (d *DynamicPlaceholders) GetPlaceholder(idx uint8) string {
	if int(idx) >= len(d.slots) {
		return ""
	}
	return d.slots[idx]
}

// ExpandPlaceholders sustituye los marcadores "{DYNAMIC N}" (N en 0..7) en src por
// el contenido del slot correspondiente (DynamicPlaceholderTextUtil_ExpandPlaceholders).
func (d *DynamicPlaceholders) ExpandPlaceholders(src string) string {
	const prefix = "{DYNAMIC "
	if !strings.Contains(src, prefix) {
		return src
	}

	var b strings.Builder
	b.Grow(len(src))

	for i := 0; i < len(src); {
		if strings.HasPrefix(src[i:], prefix) {
			rest := src[i+len(prefix):]
			end := strings.IndexByte(rest, '}')
			if end > 0 {
				if idx, err := strconv.Atoi(rest[:end]); err == nil && idx >= 0 && idx < len(d.slots) {
					b.WriteString(d.slots[idx])
					i += len(prefix) + end + 1
					continue
				}
			}
		}
		b.WriteByte(src[i])
		i++
	}

	return b.String()
}
