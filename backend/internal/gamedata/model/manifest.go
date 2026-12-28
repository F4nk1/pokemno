// Arquitectura MMO: manifiesto de versión e integridad de data/manifest.json
// (docs/06_fase2_arquitectura_y_mapa_modulos_MODIFICADO_propuesta_A.md, Capa 2).

package model

// Manifest describe la versión base del árbol modular data/ y los checksums SHA-256 por archivo.
type Manifest struct {
	CatalogVersion string            `json:"catalog_version"`
	PBHCommit      string            `json:"pbh_commit,omitempty"`
	GeneratedAt    string            `json:"generated_at,omitempty"`
	Files          map[string]string `json:"files,omitempty"` // ruta relativa -> sha256 hex
}
