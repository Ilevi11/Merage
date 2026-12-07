package scene

import (
	"strconv"
	"strings"
)

func terrainAssetKey(k terrainBatchKey) fieldAssetKey {
	return fieldAssetKey{fieldTerrain, strconv.Itoa(k.x) + ":" + strconv.Itoa(k.z) + ":" + strconv.Itoa(k.section)}
}

// Replanning preserves wanted decode jobs and their dependency textures. GPU
// residency remains confined to the GL thread and to the new camera region.
func (s *fieldStream) replanAssets() {
	l := s.loader
	l.generation++
	l.pinned = make(map[fieldAssetKey]bool)
	frontModels := make(map[fieldAssetKey]bool)
	modelKey := func(id int) fieldAssetKey {
		o := s.objects[id]
		kind := fieldSMOD
		if o.vani {
			kind = fieldVANI
		}
		return fieldAssetKey{kind, strings.ToLower(o.file)}
	}
	for _, id := range s.global {
		frontModels[modelKey(id)] = true
	}
	if len(s.pending) > 0 {
		for _, id := range s.index[s.pending[0]] {
			frontModels[modelKey(id)] = true
		}
	}
	keep := func(id int) {
		key := modelKey(id)
		if (frontModels[key] && l.states[key] != nil) || s.assetCached(key) {
			l.pinned[key] = true
		}
	}
	for _, id := range s.global {
		keep(id)
	}
	for _, cell := range s.order {
		for _, id := range s.index[cell] {
			keep(id)
		}
	}
	if s.hasTerrain() && !s.allTerrainResident {
		n := s.world.sectionsPerSide()
		for sz := 0; sz < n; sz++ {
			for sx := 0; sx < n; sx++ {
				if _, ok := s.materials[sz*n+sx]; ok {
					continue
				}
				for _, file := range s.terrainSectionTextures(sx, sz) {
					k := fieldAssetKey{fieldTexture, strings.ToLower(file)}
					if s.assetCached(k) || l.states[k] != nil {
						l.pinned[k] = true
					}
				}
			}
		}
	}
	for key := range frontModels {
		state := l.states[key]
		if state == nil || state.result == nil {
			continue
		}
		result := state.result
		if result.smod != nil {
			for _, mesh := range result.smod.Meshes {
				if mesh.Texture != "" {
					l.pinned[fieldAssetKey{fieldTexture, strings.ToLower(modelTextureFile(mesh.Texture))}] = true
				}
			}
		}
		if result.vani != nil && s.assets.byStem != nil {
			for _, mesh := range result.vani.Meshes {
				if path, ok := s.assets.FindTextureFile(mesh.Texture); ok {
					l.pinned[fieldAssetKey{fieldTexture, strings.ToLower(path)}] = true
				}
			}
		}
	}
	for key, state := range l.states {
		switch key.kind {
		case fieldSMOD, fieldVANI:
			if frontModels[key] {
				continue
			}
			if state.result != nil {
				l.decodedModels--
			}
		case fieldTerrain:
			if s.hasTerrain() {
				continue
			}
		case fieldTexture:
			if l.pinned[key] {
				continue
			}
			if state.result == nil && !s.assetCached(key) {
				// A bounded in-flight texture can still be a wanted section dependency.
				l.pinned[key] = true
				continue
			}
		case fieldTextureIndex:
			continue
		}
		state.discardUpload(s.retireMesh)
		delete(l.states, key)
	}
}
