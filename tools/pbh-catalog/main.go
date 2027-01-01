// PBH Catalog Extractor — Utilidad modular para extraer dominios JSON desde
// Pokeemerald-Base-Hispana (PBH) hacia el árbol data/ consumido por backend/internal/gamedata/loader.
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type outputFile struct {
	RelPath string
	Data    []byte
}

func main() {
	pbhDir := flag.String("pbh", "/home/f4nk1/Projects/Pokeemerald-Base-Hispana", "Ruta raíz del repositorio local de PBH")
	outDir := flag.String("out", "data", "Directorio raíz data/ donde escribir los JSON")
	onlyFlag := flag.String("only", "types,natures,abilities,moves,species,learnsets,items,trainers,wild_encounters,heal_locations,battle_environments,decorations,contest,follower_messages,trades,i18n,manifest", "Dominios separados por coma a extraer")
	checkOnly := flag.Bool("check", false, "Valida que los archivos existentes en -out coincidan bit a bit sin modificar disco")
	flag.Parse()

	domains := parseDomains(*onlyFlag)
	var outputs []outputFile
	wantManifest := false

	for _, dom := range domains {
		if dom == "manifest" {
			wantManifest = true
			continue
		}
		var (
			files []outputFile
			err   error
		)
		switch dom {
		case "types":
			files, err = extractTypes(*pbhDir)
		case "natures":
			files, err = extractNatures(*pbhDir)
		case "abilities":
			files, err = extractAbilities(*pbhDir)
		case "moves":
			files, err = extractMoves(*pbhDir)
		case "species":
			files, err = extractSpecies(*pbhDir)
		case "learnsets":
			files, err = extractLearnsets(*pbhDir)
		case "items":
			files, err = extractItems(*pbhDir)
		case "trainers":
			files, err = extractTrainers(*pbhDir)
		case "wild_encounters":
			files, err = extractWildEncounters(*pbhDir)
		case "heal_locations":
			files, err = extractHealLocations(*pbhDir)
		case "battle_environments":
			files, err = extractBattleEnvironments(*pbhDir)
		case "decorations":
			files, err = extractDecorations(*pbhDir)
		case "contest":
			files, err = extractContest(*pbhDir)
		case "follower_messages":
			files, err = extractFollowerMessages(*pbhDir)
		case "trades":
			files, err = extractInGameTrades(*pbhDir)
		case "i18n":
			files, err = extractI18nES(*pbhDir)
		default:
			fmt.Fprintf(os.Stderr, "dominio desconocido %q\n", dom)
			os.Exit(2)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "error extrayendo %s: %v\n", dom, err)
			os.Exit(1)
		}
		outputs = append(outputs, files...)
	}

	sort.Slice(outputs, func(i, j int) bool {
		return outputs[i].RelPath < outputs[j].RelPath
	})

	writeOrCheck := func(f outputFile) {
		dst := filepath.Join(*outDir, filepath.FromSlash(f.RelPath))
		if *checkOnly {
			got, err := os.ReadFile(dst)
			if err != nil {
				fmt.Fprintf(os.Stderr, "check FAIL %s: %v\n", dst, err)
				os.Exit(1)
			}
			if !bytes.Equal(got, f.Data) {
				fmt.Fprintf(os.Stderr, "check FAIL %s: contenido difiere de la salida determinista\n", dst)
				os.Exit(1)
			}
			return
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "error creando directorio para %s: %v\n", dst, err)
			os.Exit(1)
		}
		if err := os.WriteFile(dst, f.Data, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "error escribiendo %s: %v\n", dst, err)
			os.Exit(1)
		}
	}

	for _, f := range outputs {
		writeOrCheck(f)
	}

	totalCount := len(outputs)
	if wantManifest {
		mf, err := buildManifest(*pbhDir, *outDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error generando manifest.json: %v\n", err)
			os.Exit(1)
		}
		writeOrCheck(mf)
		totalCount++
	}

	if *checkOnly {
		fmt.Printf("pbh-catalog check OK: %d archivos verificados en %s\n", totalCount, *outDir)
	} else {
		fmt.Printf("pbh-catalog OK: %d archivos generados en %s\n", totalCount, *outDir)
	}
}

func parseDomains(raw string) []string {
	parts := strings.Split(raw, ",")
	var out []string
	seen := make(map[string]bool)
	for _, p := range parts {
		d := strings.TrimSpace(strings.ToLower(p))
		if d == "" || seen[d] {
			continue
		}
		seen[d] = true
		out = append(out, d)
	}
	return out
}

func marshalDeterministic(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
