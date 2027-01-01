// Generador y verificador determinista de data/manifest.json con checksums SHA-256
// sobre todos los archivos JSON del árbol data/.
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type manifestJSON struct {
	CatalogVersion string            `json:"catalog_version"`
	PBHCommit      string            `json:"pbh_commit,omitempty"`
	Files          map[string]string `json:"files,omitempty"`
}

func buildManifest(pbhDir, outDir string) (outputFile, error) {
	pbhCommit := readGitShortHead(pbhDir)

	var relPaths []string
	err := filepath.WalkDir(outDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".json") {
			return nil
		}
		rel, err := filepath.Rel(outDir, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if relSlash == "manifest.json" {
			return nil
		}
		relPaths = append(relPaths, relSlash)
		return nil
	})
	if err != nil {
		return outputFile{}, fmt.Errorf("walk %q: %w", outDir, err)
	}
	sort.Strings(relPaths)

	filesMap := make(map[string]string, len(relPaths))
	for _, rel := range relPaths {
		raw, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(rel)))
		if err != nil {
			return outputFile{}, err
		}
		sum := sha256.Sum256(raw)
		filesMap[rel] = hex.EncodeToString(sum[:])
	}

	version := "1.0.0-pbh"
	if pbhCommit != "" {
		version = "1.0.0-pbh-" + pbhCommit
	}
	doc := manifestJSON{
		CatalogVersion: version,
		PBHCommit:      pbhCommit,
		Files:          filesMap,
	}
	data, err := marshalDeterministic(doc)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: "manifest.json", Data: data}, nil
}

func readGitShortHead(dir string) string {
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--short=12", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
