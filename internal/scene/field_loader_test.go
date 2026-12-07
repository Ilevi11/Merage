package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFieldLoaderDecodesWithoutGLAndCancelsBackpressure(t *testing.T) {
	dir := t.TempDir()
	file, err := os.Create(filepath.Join(dir, "test.png"))
	if err != nil {
		t.Fatal(err)
	}
	im := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	im.SetNRGBA(0, 0, color.NRGBA{10, 20, 30, 255})
	if err = png.Encode(file, im); err != nil {
		t.Fatal(err)
	}
	file.Close()
	arc, err := archive.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	l := newFieldLoader(arc, nil, nil)
	l.jobs <- fieldAssetJob{key: fieldAssetKey{fieldTexture, "test.png"}, generation: l.generation}
	select {
	case result := <-l.results:
		if result.err != nil || result.texture.RGBA == nil || result.texture.RGBA.Pix[0] != 10 {
			l.close()
			t.Fatal("worker decode", result.err)
		}
	case <-time.After(time.Second):
		l.close()
		t.Fatal("decode stalled")
	}
	// Old jobs may complete after a camera generation change; the result carries
	// its original generation, never mutating the new render-thread state map.
	old := l.generation
	l.jobs <- fieldAssetJob{key: fieldAssetKey{fieldTexture, "test.png"}, generation: old}
	l.reset()
	select {
	case result := <-l.results:
		if result.job.generation != old || l.generation == old {
			t.Fatal("lost generation identity")
		}
	case <-time.After(time.Second):
		l.close()
		t.Fatal("generation result stalled")
	}
	// Fill the result channel and block both workers sending more results.
	for range 8 {
		l.jobs <- fieldAssetJob{key: fieldAssetKey{fieldTexture, "test.png"}, generation: l.generation}
	}
	done := make(chan struct{})
	go func() { l.close(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("workers leaked under result backpressure")
	}
}

func TestPinnedMissingTextureRemainsReady(t *testing.T) {
	arc, err := archive.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	assets := NewAssets(arc)
	assets.textures["world:missing.dds"] = nil
	l := newFieldLoader(arc, nil, nil)
	defer l.close()
	key := fieldAssetKey{fieldTexture, "missing.dds"}
	l.pinned[key] = true
	l.states[key] = &fieldAssetState{}
	s := &fieldStream{world: &World{}, assets: assets, loader: l}
	s.trim()
	if !s.ensureTexture("missing.dds") {
		t.Fatal("evicted negative cache stalled a dependency")
	}
}

func TestReplanDropsNonFrontDecodedModelsToAvoidDeadlock(t *testing.T) {
	arc, err := archive.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	l := newFieldLoader(arc, nil, nil)
	defer l.close()

	m1 := fieldAssetKey{fieldSMOD, "entity/building/m1.smod"}
	m2 := fieldAssetKey{fieldSMOD, "entity/building/m2.smod"}
	m3 := fieldAssetKey{fieldSMOD, "entity/building/m3.smod"}
	cached := fieldAssetKey{fieldSMOD, "entity/building/cached.smod"}

	l.states[m1] = &fieldAssetState{result: &fieldAssetResult{smod: &world.SMOD{}}, generation: l.generation}
	l.states[m2] = &fieldAssetState{result: &fieldAssetResult{smod: &world.SMOD{}}, generation: l.generation}
	l.decodedModels = 2

	assets := NewAssets(arc)
	assets.models[cached.file] = &Model{}
	frontCell := cellKey{0, 0}
	backCell := cellKey{1, 0}
	s := &fieldStream{
		world:  &World{},
		assets: assets,
		loader: l,
		objects: []cellObject{
			{file: m3.file},
			{file: m1.file},
			{file: m2.file},
			{file: cached.file},
		},
		index: map[cellKey][]int{
			frontCell: {0},
			backCell:  {1, 2, 3},
		},
		order:   []cellKey{frontCell, backCell},
		pending: []cellKey{frontCell, backCell},
		cells:   map[cellKey]*fieldCell{},
	}
	s.indexResources()
	s.replanAssets()

	if l.decodedModels != 0 {
		t.Fatalf("decodedModels = %d, want 0 after dropping non-front decoded models", l.decodedModels)
	}
	if l.states[m1] != nil || l.states[m2] != nil {
		t.Fatal("non-front decoded models remained in loader states")
	}
	if !l.pinned[cached] {
		t.Fatal("already-cached model in pending cell was unpinned during replan")
	}
	if state := l.request(m3, terrainBatchKey{}); state == nil {
		t.Fatal("front cell model request deadlocked after replan")
	}
	s.trim()
	if assets.models[cached.file] == nil {
		t.Fatal("trim evicted cached model needed by pending cell")
	}
}

func TestCompletedTextureAndModelStatesAreRemovedFromLoader(t *testing.T) {
	dir := t.TempDir()
	file, err := os.Create(filepath.Join(dir, "test.png"))
	if err != nil {
		t.Fatal(err)
	}
	im := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	im.SetNRGBA(0, 0, color.NRGBA{10, 20, 30, 255})
	if err = png.Encode(file, im); err != nil {
		t.Fatal(err)
	}
	file.Close()

	arc, err := archive.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	l := newFieldLoader(arc, nil, nil)
	defer l.close()

	assets := NewAssets(arc)
	assets.alternate = &alternateAssetDevice{
		texture: func(source, pixels img.Texture, world bool) (*render.Texture, error) {
			return &render.Texture{}, nil
		},
	}
	s := &fieldStream{world: &World{}, assets: assets, loader: l}

	texKey := fieldAssetKey{fieldTexture, "test.png"}
	if s.ensureTexture("test.png") {
		t.Fatal("texture reported ready before worker decoded it")
	}
	if l.states[texKey] == nil {
		t.Fatal("texture job was not registered in loader states")
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s.pollAssets(time.Now().Add(10 * time.Millisecond))
		if assets.textures["world:test.png"] != nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if assets.textures["world:test.png"] == nil {
		t.Fatal("texture upload did not complete")
	}
	if l.states[texKey] != nil {
		t.Fatal("completed texture entry remained in loader states")
	}

	// Simulate eviction; re-requesting must enqueue a fresh job instead of stalling.
	delete(assets.textures, "world:test.png")
	if s.ensureTexture("test.png") {
		t.Fatal("evicted texture unexpectedly cached")
	}
	if l.states[texKey] == nil {
		t.Fatal("evicted texture could not be re-requested")
	}
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s.pollAssets(time.Now().Add(10 * time.Millisecond))
		if assets.textures["world:test.png"] != nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if assets.textures["world:test.png"] == nil {
		t.Fatal("re-requested texture did not finish")
	}

	// Also verify fieldTextureIndex completes and removes its state entry.
	idxKey := fieldAssetKey{fieldTextureIndex, ""}
	l.request(idxKey, terrainBatchKey{})
	deadline = time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s.pollAssets(time.Now().Add(10 * time.Millisecond))
		if assets.byStem != nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if assets.byStem == nil {
		t.Fatal("texture index did not complete")
	}
	if l.states[idxKey] != nil {
		t.Fatal("completed texture index remained in loader states")
	}
}

func TestAsyncTerrainAttachesBeforePendingModels(t *testing.T) {
	arc, err := archive.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()

	assets := NewAssets(arc)
	assets.alternate = &alternateAssetDevice{
		texture: func(source, pixels img.Texture, world bool) (*render.Texture, error) {
			return &render.Texture{}, nil
		},
		terrainMesh: func(vertices []render.Vertex, indices []uint32) (*render.Mesh, error) {
			return &render.Mesh{Count: int32(len(indices))}, nil
		},
	}

	w := &World{WLD: &world.WLD{MapSize: 128}, side: 65, step: 2, heights: make([]float32, 65*65)}
	s := &fieldStream{
		world:          w,
		assets:         assets,
		index:          map[cellKey][]int{{0, 0}: {0}},
		objects:        []cellObject{{file: "entity/building/slow.smod"}},
		cells:          map[cellKey]*fieldCell{},
		materials:      map[int]Section{},
		vanis:          map[string]*vaniAsset{},
		terrainBatches: map[terrainBatchKey]*terrainBatch{},
	}
	s.indexResources()
	s.indexAvailableCells()
	w.stream = s
	w.EnableAsyncStreaming()
	defer w.Close()

	// Pre-populate an in-flight model state (not yet decoded) to ensure objects
	// in cell {0,0} remain pending while terrain finishes asynchronously.
	slowKey := fieldAssetKey{fieldSMOD, "entity/building/slow.smod"}
	s.loader.states[slowKey] = &fieldAssetState{generation: s.loader.generation}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		w.UpdateVisible(render.V3{16, 0, 16}, 100)
		if len(s.terrainPending) == 0 && s.allTerrainResident {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if len(s.terrainPending) != 0 {
		t.Fatalf("terrainPending = %d, want 0 even while model is pending", len(s.terrainPending))
	}
	cell := s.cells[cellKey{0, 0}]
	if cell == nil || len(cell.parts) == 0 || cell.parts[0].rangeInBatch.Count == 0 {
		t.Fatalf("cell {0,0} terrain was not attached before pending model: %+v", cell)
	}
	if cell.objectsReady {
		t.Fatal("cell {0,0} marked objectsReady before model completed")
	}
	if w.Ready() || len(s.pending) == 0 {
		t.Fatalf("world reported ready while model was still pending (pending=%d)", len(s.pending))
	}
	if p := w.LoadProgress(); p >= 1 {
		t.Fatalf("LoadProgress = %v while model still pending, want < 1", p)
	}
}

func TestAsyncMapTerrainStaysResidentAcrossTeleports(t *testing.T) {
	arc, err := archive.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()

	assets := NewAssets(arc)
	assets.alternate = &alternateAssetDevice{
		texture: func(source, pixels img.Texture, world bool) (*render.Texture, error) {
			return &render.Texture{}, nil
		},
		terrainMesh: func(vertices []render.Vertex, indices []uint32) (*render.Mesh, error) {
			return &render.Mesh{Count: int32(len(indices))}, nil
		},
	}

	w := &World{WLD: &world.WLD{MapSize: 2048}, side: 513, step: 4, heights: make([]float32, 513*513)}
	s := &fieldStream{
		world:          w,
		assets:         assets,
		index:          map[cellKey][]int{},
		cells:          map[cellKey]*fieldCell{},
		materials:      map[int]Section{},
		vanis:          map[string]*vaniAsset{},
		terrainBatches: map[terrainBatchKey]*terrainBatch{},
	}
	s.indexResources()
	s.indexAvailableCells()
	w.stream = s
	w.EnableAsyncStreaming()
	defer w.Close()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.UpdateVisible(render.V3{64, 0, 64}, 300)
		if w.Ready() {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if !w.Ready() || !s.allTerrainResident {
		t.Fatalf("initial residency did not complete: ready=%v allTerrain=%v", w.Ready(), s.allTerrainResident)
	}
	if len(s.materials) != 4 {
		t.Fatalf("materials = %d, want all 4 sections resident", len(s.materials))
	}
	if len(s.terrainBatches) == 0 || len(s.terrainBatches) != len(s.mapTerrainBatches) {
		t.Fatalf("terrainBatches = %d, want %d", len(s.terrainBatches), len(s.mapTerrainBatches))
	}

	// Teleport to the far opposite corner; terrain must attach in a single update.
	w.UpdateVisible(render.V3{1984, 0, 1984}, 300)
	if len(s.terrainPending) != 0 {
		t.Fatalf("terrainPending = %d after teleport, want 0", len(s.terrainPending))
	}
	if len(s.materials) != 4 || len(s.terrainBatches) != len(s.mapTerrainBatches) {
		t.Fatalf("terrain residency shrunk on teleport: materials=%d batches=%d/%d", len(s.materials), len(s.terrainBatches), len(s.mapTerrainBatches))
	}
	for _, key := range s.order {
		cell := s.cells[key]
		if cell == nil || len(cell.parts) == 0 {
			t.Fatalf("visible terrain cell %v missing after single-frame teleport", key)
		}
		for _, part := range cell.parts {
			if s.terrainBatches[part.batch] == nil || part.rangeInBatch.Count == 0 {
				t.Fatalf("cell %v invalid batch %v (%+v) after teleport", key, part.batch, part.rangeInBatch)
			}
		}
	}
}
