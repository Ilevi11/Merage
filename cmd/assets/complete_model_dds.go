package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
)

func isModelDDS(relative string) bool {
	if !strings.EqualFold(filepath.Ext(relative), ".dds") {
		return false
	}
	parts := strings.Split(strings.ToLower(filepath.ToSlash(relative)), "/")
	switch parts[0] {
	case "character":
		return len(parts) == 4 && parts[2] == "dds"
	case "monster", "npc", "vehicle", "item":
		return len(parts) == 3 && parts[1] == "dds"
	case "cloak":
		return len(parts) == 4 && parts[1] == "clothtexture"
	}
	return false
}

func completeModelMips(data, out string, files []string) error {
	apply := out == "--apply"
	selected := make(map[string]bool, len(files))
	for _, name := range files {
		name = filepath.ToSlash(name)
		if !fs.ValidPath(name) || !isModelDDS(name) {
			return fmt.Errorf("not a model DDS path: %q", name)
		}
		selected[strings.ToLower(name)] = true
	}
	type patch struct {
		path string
		data []byte
		mode fs.FileMode
	}
	var patches []patch
	var extraBytes, checked int
	err := filepath.WalkDir(data, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(data, name)
		if err != nil {
			return err
		}
		if !isModelDDS(relative) {
			return nil
		}
		key := strings.ToLower(filepath.ToSlash(relative))
		if len(selected) > 0 {
			if _, ok := selected[key]; !ok {
				return nil
			}
			selected[key] = false
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("not a regular model DDS file: %s", name)
		}
		raw, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		completed, err := img.CompleteDDSLevels(raw)
		if err != nil {
			return fmt.Errorf("%s: %w", relative, err)
		}
		checked++
		if !bytes.Equal(raw, completed) {
			patches = append(patches, patch{relative, completed, info.Mode().Perm()})
			extraBytes += len(completed) - len(raw)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for name, missing := range selected {
		if missing {
			return fmt.Errorf("model DDS not found: %s", name)
		}
	}
	target := data
	if !apply {
		target = out
		if err := os.Mkdir(target, 0755); err != nil {
			return err
		}
	}
	for _, p := range patches {
		name := filepath.Join(target, p.path)
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			return err
		}
		if err := writeModelDDS(name, p.data, p.mode); err != nil {
			return err
		}
	}
	fmt.Printf("Checked %d model textures, completed %d DDS files (%+d bytes).\n", checked, len(patches), extraBytes)
	return nil
}

func writeModelDDS(name string, raw []byte, mode fs.FileMode) error {
	temp, err := os.CreateTemp(filepath.Dir(name), ".model-mips-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	defer temp.Close()
	if err := temp.Chmod(mode); err != nil {
		return err
	}
	if _, err := temp.Write(raw); err != nil {
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), name)
}
