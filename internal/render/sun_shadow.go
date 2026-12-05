package render

// SunShadowRay returns what the GX screen-space sun shadow pass needs: the
// scales that turn GPU NDC into view-space x/z and y/z for the current camera,
// and the view-space direction towards the sun (LightDir points away from it).
func (s *Scene3D) SunShadowRay() (scaleX, scaleY float32, sun [3]float32) {
	inverse := s.StableGPUProjection().Inverse()
	point := func(x, y float32) (float32, float32, float32) {
		v := [4]float32{x, y, .5, 1}
		var r [4]float32
		for j := 0; j < 4; j++ {
			for i := 0; i < 4; i++ {
				r[j] += v[i] * inverse[i*4+j]
			}
		}
		if r[3] == 0 {
			return 0, 0, 0
		}
		return r[0] / r[3], r[1] / r[3], r[2] / r[3]
	}
	if x, _, z := point(1, 0); z != 0 {
		scaleX = x / z
	}
	if _, y, z := point(0, 1); z != 0 {
		scaleY = y / z
	}
	toSun := s.LightDir.Norm().Scale(-1)
	for j := 0; j < 3; j++ {
		sun[j] = toSun[0]*s.View[j] + toSun[1]*s.View[4+j] + toSun[2]*s.View[8+j]
	}
	return scaleX, scaleY, sun
}
