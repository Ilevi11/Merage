package scene

import (
	"fmt"
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// EP6 cosmetics. Item models are 1-based; zero means nothing is worn.
//   - Costume N: the record with ID N of Character/<race>/<prefix>.MLX.
//   - Wings N:   row N-1 of Character/wing/Wing.MON, worn on the upper back.
//   - Pet N:     row N-1 of Monster/Pet.MON (GX pet table in the monster
//     folder format), following the owner.

var costumeKinds = [4]string{"upper", "lower", "foot", "hand"}

func (s *Assets) mlx(folder, prefix string) (*model.MLX, error) {
	file := fmt.Sprintf("Character/%s/%s.MLX", folder, prefix)
	if table := s.characterMLX[file]; table != nil {
		return table, nil
	}
	b, err := s.Arc.ReadFile(file)
	if err != nil {
		return nil, err
	}
	table, err := model.ParseMLX(b)
	if err == nil {
		if s.characterMLX == nil {
			s.characterMLX = map[string]*model.MLX{}
		}
		s.characterMLX[file] = table
	}
	return table, err
}

// costumeParts returns the body parts of the worn costume, or nil (and
// keepHead) when there is none or its table is unavailable, in which case the
// equipped clothes are shown.
func (s *Assets) costumeParts(folder, prefix string, costume uint8) (parts []CharacterPartFile, keepHead bool) {
	if costume == 0 {
		return nil, true
	}
	table, err := s.mlx(folder, prefix)
	if err != nil {
		s.Missing[fmt.Sprintf("%s.MLX: %v", prefix, err)] = true
		return nil, true
	}
	want := uint32(costume) // item Model N wears the record whose ID is N
	for _, r := range table.Records {
		if r.ID != want {
			continue
		}
		for i, p := range r.Parts {
			if !p.Show || p.Mesh == "" {
				continue
			}
			mesh := fmt.Sprintf("Character/%s/3DC/%s", folder, path.Base(strings.ReplaceAll(p.Mesh, `\`, "/")))
			if _, ok := s.Arc.Lookup(mesh); !ok {
				s.Missing["costume mesh "+mesh] = true
				return nil, true
			}
			part := CharacterPartFile{Kind: costumeKinds[i], Mesh: mesh}
			if p.Texture != "" {
				part.Texture = fmt.Sprintf("Character/%s/DDS/%s", folder, DDSName(path.Base(strings.ReplaceAll(p.Texture, `\`, "/"))))
			}
			parts = append(parts, part)
		}
		return parts, r.KeepHead
	}
	s.Missing[fmt.Sprintf("%s.MLX: costume %d", prefix, costume)] = true
	return nil, true
}

func (s *Assets) creatureRow(rows *[]model.Creature, file string, model1 uint8) (model.Creature, error) {
	if *rows == nil {
		b, err := s.Arc.ReadFile(file)
		if err != nil {
			return model.Creature{}, err
		}
		parsed, err := model.ParseMON(b)
		if err != nil {
			return model.Creature{}, err
		}
		*rows = parsed
	}
	i := int(model1) - 1
	if i < 0 || i >= len(*rows) || len((*rows)[i].Parts) == 0 {
		return model.Creature{}, fmt.Errorf("%s: no model %d", file, model1)
	}
	return (*rows)[i], nil
}

// Wings is a Wing.MON creature drawn on the wearer's upper back.
type Wings struct {
	*CreatureActor
	moving bool
}

func (s *Assets) BuildWings(model1 uint8) (*Wings, error) {
	row, err := s.creatureRow(&s.wingRows, "Character/wing/Wing.MON", model1)
	if err != nil {
		return nil, err
	}
	actor, err := s.newCreaturePose("Character/wing", row, row.Name)
	if err != nil {
		return nil, err
	}
	if err := s.loadCreatureParts(actor); err != nil {
		return nil, err
	}
	return &Wings{CreatureActor: actor}, nil
}

// creatureAction keeps the requested action when the row animates it and
// falls back to the breathing loop (6) otherwise.
func creatureAction(c *CreatureActor, action int) int {
	if action >= 0 && action < len(c.visual.Animations) {
		if name := c.visual.Animations[action]; name != "" && !strings.EqualFold(name, "LOAD") {
			return action
		}
	}
	return 6
}

// Follow poses the wings on the wearer: the chest bone's position with the
// body's orientation and height scale, flapping faster while moving.
func (w *Wings) Follow(c *Character, moving bool, dt float32) {
	if w == nil || c == nil {
		return
	}
	action := 6
	if moving {
		action = 1
	}
	if err := w.SetAction(creatureAction(w.CreatureActor, action)); err != nil {
		w.assets.Missing[err.Error()] = true
	}
	w.CreatureActor.Update(dt)
	w.World = c.World
	if p, ok := c.backAnchor(); ok {
		w.World[12], w.World[13], w.World[14] = p[0], p[1], p[2]
	}
	w.Concealed, w.Hidden = c.Concealed, c.Hidden
}

// backAnchor is the animated position of the upper spine: the bone nearest the
// body axis between 72% and 86% of the skeleton's height (the chest bone the
// EP6 wing meshes are authored around). The choice is cached.
func (c *Character) backAnchor() (render.V3, bool) {
	finals := c.finals()
	if len(finals) == 0 {
		return render.V3{}, false
	}
	if c.backBone == 0 || c.backBone >= len(finals) {
		top := float32(0)
		for _, m := range finals {
			top = max(top, m[13])
		}
		best, bestScore := -1, float32(1e9)
		for i, m := range finals {
			if m[13] < top*.72 || m[13] > top*.86 {
				continue
			}
			score := abs32(m[12]) + abs32(m[14])
			if score < bestScore {
				best, bestScore = i, score
			}
		}
		if best < 0 {
			return render.V3{}, false
		}
		c.backBone = best
	}
	m := finals[c.backBone].Mul(c.World)
	return render.V3{m[12], m[13], m[14]}, true
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// Pet is a Pet.MON creature that follows its owner at a small scale.
type Pet struct {
	*CreatureActor
	pos    render.V3
	yaw    float32
	placed bool
}

const petScale = .45

func (s *Assets) BuildPet(model1 uint8) (*Pet, error) {
	row, err := s.creatureRow(&s.petRows, "Monster/Pet.MON", model1)
	if err != nil {
		return nil, err
	}
	actor, err := s.newCreaturePose("Monster", row, row.Name)
	if err != nil {
		return nil, err
	}
	if err := s.loadCreatureParts(actor); err != nil {
		return nil, err
	}
	return &Pet{CreatureActor: actor}, nil
}

// Follow keeps the pet beside and slightly behind its owner, walking or
// running to catch up and snapping back after teleports.
func (p *Pet) Follow(owner *Character, dt float32) {
	if p == nil || owner == nil {
		return
	}
	w := owner.World
	at := render.V3{w[12], w[13], w[14]}
	right := render.V3{w[0], 0, w[2]}.Norm()
	heading := render.V3{-w[8], 0, -w[10]}.Norm() // Basis stores -heading as forward
	target := at.Add(right.Scale(.9)).Sub(heading.Scale(.5))
	if !p.placed {
		p.pos, p.placed, p.yaw = target, true, 0
	}
	d := target.Sub(p.pos)
	d[1] = 0
	dist := d.Len()
	action := 6
	face := heading
	switch {
	case dist > 8:
		p.pos = target
	case dist > .15:
		step := min(dist, min(dist*4, 9)*dt)
		p.pos = p.pos.Add(d.Norm().Scale(step))
		face, action = d.Norm(), 0
		if dist > 2 {
			action = 1
		}
	}
	p.pos[1] = at[1]
	if err := p.SetAction(creatureAction(p.CreatureActor, action)); err != nil {
		p.assets.Missing[err.Error()] = true
	}
	p.CreatureActor.Update(dt)
	scale := render.Identity()
	scale[0], scale[5], scale[10] = petScale, petScale, petScale
	p.World = scale.Mul(render.Basis(p.pos, face.Scale(-1), render.V3{0, 1, 0}))
	p.Concealed, p.Hidden = owner.Concealed, owner.Hidden
}
