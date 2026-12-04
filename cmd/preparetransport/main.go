// preparetransport stages native catalogs and INI destinations for restoring
// the file-based teleport rune configuration.
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/catalogfiles"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/npcquest"
)

func patchItems(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	items, err := sdata.ParseItems(raw)
	if err != nil {
		return nil, err
	}
	ids := [...]uint8{131, 132, 133, 138, 169}
	patches := make(map[sdata.ItemKey]sdata.ItemPatch)
	for key, item := range items {
		if key.Type != 100 || item.Special != 47 {
			continue
		}
		index := slices.Index(ids[:], key.TypeID) + 1
		if index > 0 && item.ReqVG == uint16(index+61) {
			patches[key] = sdata.ItemPatch{ReqVG: uint16(index), PreserveDescription: true}
		}
	}
	plain, err := sdata.PatchItemDefinitions(raw, patches)
	if err != nil {
		return nil, err
	}
	return sdata.EncodeLike(raw, plain)
}

func run(npcPath, itemPath, out string) error {
	raw, err := os.ReadFile(npcPath)
	if err != nil {
		return err
	}
	doc, err := catalogfiles.ParseNPCQuest(raw)
	if err != nil {
		return err
	}
	plain, runes, err := npcquest.ExtractTransportRunes(doc)
	if err != nil {
		return err
	}
	npcs, err := sdata.EncodeLike(raw, plain)
	if err != nil {
		return err
	}
	files := []struct {
		name string
		data []byte
	}{{"NpcQuest.SData", npcs}, {catalogfiles.TeleportRunes, catalogfiles.EncodeTeleportRunes(runes)}}
	if itemPath != "" {
		items, err := patchItems(itemPath)
		if err != nil {
			return err
		}
		files = append(files, struct {
			name string
			data []byte
		}{"Item.SData", items})
	}
	if err := os.Mkdir(out, 0755); err != nil {
		return err
	}
	for _, file := range files {
		if err := os.WriteFile(filepath.Join(out, file.name), file.data, 0644); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	npcPath := flag.String("npc", "", "NpcQuest.SData containing the old transport gatekeepers")
	itemPath := flag.String("items", "", "Optional matching client Item.SData")
	out := flag.String("out", "", "New output directory")
	flag.Parse()
	if *npcPath == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*npcPath, *itemPath, *out); err != nil {
		log.Fatal(err)
	}
}
