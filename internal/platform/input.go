package platform

import (
	"github.com/go-gl/glfw/v3.4/glfw"
	"strings"
)

// Key is a subset of keys the UI uses.
type Key int

const (
	KeyNone Key = iota
	KeyEnter
	KeyTab
	KeyBackspace
	KeyEscape
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyDelete
	KeyNumLock
	KeyHome
	KeyPageUp
	KeyPageDown
	KeyParty1
	KeyParty2
	KeyParty3
	KeyParty4
	KeyParty5
	KeyParty6
	KeyParty7
	KeyParty8
	KeyF9
	KeyF10
	KeyF11 // Native English client: DirectInput 0x57 toggles the whole UI.
	KeySpace
	KeyTarget         // Native English client: DirectInput 0x29 (grave accent).
	KeyPreviousTarget // Press edge only; Backspace still repeats inside text fields.
	KeyRevolver
	KeyRevolverReset
	KeyRevolverPage1
	KeyRevolverPage2
	KeyRevolverPage3
	KeyRevolverPage4
	KeyChatWhisper
	KeyChatParty
	KeyChatGuild
	KeyChatTrade
	KeyChatArea
	KeyEnd
	KeySelectAll
	KeyCopy
	KeyCut
	KeyPaste
	KeyShowIDs
	KeyAssist
	KeyScreenshot
	KeyF12 // GX: GM admin panel; a screenshot for everyone else
	KeyPersonalLight
)

const KeySelfTarget = KeyParty2

// Input is one frame of input: the state plus the events since last frame.
type Input struct {
	ActionHeld       uint32 // held number-row/keypad slots, independent of repeat events
	Actions          []int  // action-bar press edges, flattened slot indices
	MouseX, MouseY   int
	MouseLook        bool    // captured pointer; UI coordinates stay at the drag anchor
	MouseDX, MouseDY float64 // framebuffer displacement during captured look
	MouseDown        bool    // left button held
	Clicked          bool    // left button released this frame
	Pressed          bool    // left button pressed this frame
	Chars            []rune
	CharRepeats      []bool // parallel to Chars: true for OS key-repeat events
	KeyPresses       []PhysicalKey
	physical         bool
	charKeys         []PhysicalKey
	keyReleases      []PhysicalKey
	heldKeys         uint64
	Keys             []Key
	ReadClipboard    func() string
	WriteClipboard   func(string)
	WindowClosed     func() // presentation callback for native close controls
	Shift            bool
	Ctrl             bool    // a Control key is held (GX: Ctrl+wheel sizes the UI)
	MiddlePressed    bool    // middle button pressed this frame
	Released         string  // released A..Z, for native double-tap controls
	RightDown        bool    // right button held
	RightPressed     bool    // right button pressed this frame
	Space            bool    // space held
	Wheel            float64 // wheel delta in Win32 units (120 per notch)
	Down             string  // snapshot: held A..Z and arrow markers < > ^ v
	SuppressAutoRun  bool    // modal updates pause automatic travel
}

// Held reports whether a letter key or an arrow ('<' '>' '^' 'v') is down.
func (in *Input) Held(k rune) bool { return strings.ContainsRune(in.Down, k) }

func (in *Input) HasKey(k Key) bool {
	for _, x := range in.Keys {
		if x == k {
			return true
		}
	}
	return false
}

func (in *Input) NotifyWindowClosed() {
	if in.WindowClosed != nil {
		in.WindowClosed()
	}
}

func (in *Input) CloseOnEscape() bool {
	if !in.HasKey(KeyEscape) {
		return false
	}
	in.NotifyWindowClosed()
	return true
}

var keyMap = map[glfw.Key]Key{
	glfw.KeyGraveAccent: KeyTarget,
	glfw.KeyF1:          KeyParty1, glfw.KeyF2: KeyParty2, glfw.KeyF3: KeyParty3, glfw.KeyF4: KeyParty4,
	glfw.KeyF5: KeyParty5, glfw.KeyF6: KeyParty6, glfw.KeyF7: KeyParty7, glfw.KeyF8: KeyParty8,
	glfw.KeyF: KeyAssist, glfw.KeyF12: KeyF12, glfw.KeyPrintScreen: KeyScreenshot,
	glfw.KeyEnter: KeyEnter, glfw.KeyKPEnter: KeyEnter, glfw.KeyTab: KeyTab,
	glfw.KeyBackspace: KeyBackspace, glfw.KeyEscape: KeyEscape, glfw.KeyUp: KeyUp,
	glfw.KeyHome: KeyHome, glfw.KeyEnd: KeyEnd, glfw.KeyPageUp: KeyPageUp, glfw.KeyPageDown: KeyPageDown,
	glfw.KeyF9: KeyF9, glfw.KeyF10: KeyF10, glfw.KeyF11: KeyF11, glfw.KeySpace: KeySpace,
	glfw.KeyDown: KeyDown, glfw.KeyLeft: KeyLeft, glfw.KeyRight: KeyRight, glfw.KeyDelete: KeyDelete,
}

// The number-row shortcuts follow the hardware key, independent of the
// character that the active keyboard layout or input method emits.
func numberRowAction(key glfw.Key, mods glfw.ModifierKey) int {
	if key < glfw.Key0 || key > glfw.Key9 {
		return -1
	}
	slot := (int(key-glfw.Key0) + 9) % 10
	switch mods & (glfw.ModControl | glfw.ModAlt | glfw.ModShift | glfw.ModSuper) {
	case 0, glfw.ModShift:
		return slot
	case glfw.ModControl:
		return slot + 20
	default:
		return -1
	}
}

// InstallInput registers callbacks; call Frame once per frame.
func (w *Window) InstallInput() *InputQueue {
	q := &InputQueue{}
	w.SetCharCallback(func(_ *glfw.Window, r rune) {
		if q.suppressChordChar {
			return
		}
		q.cur.Chars = append(q.cur.Chars, r)
		q.cur.CharRepeats = append(q.cur.CharRepeats, q.charRepeat)
		q.cur.charKeys = append(q.cur.charKeys, q.charKey)
	})
	w.SetKeyCallback(func(win *glfw.Window, k glfw.Key, _ int, a glfw.Action, mods glfw.ModifierKey) {
		q.cur.Shift = mods&glfw.ModShift != 0
		q.suppressChordChar = false
		q.charKey = k
		q.charRepeat = a == glfw.Repeat
		shortcut := mods&(glfw.ModControl|glfw.ModAlt|glfw.ModSuper) == 0
		if a == glfw.Press && shortcut {
			q.cur.KeyPresses = append(q.cur.KeyPresses, k)
		}
		if a == glfw.Release {
			q.cur.keyReleases = append(q.cur.keyReleases, k)
			q.charKey = 0
		}
		if a == glfw.Press {
			var key Key
			switch {
			case mods&(glfw.ModControl|glfw.ModAlt|glfw.ModSuper) == glfw.ModControl && k == glfw.KeyA:
				key = KeySelectAll
			case mods&(glfw.ModControl|glfw.ModAlt|glfw.ModSuper) == glfw.ModControl && k == glfw.KeyC:
				key = KeyCopy
			case mods&(glfw.ModControl|glfw.ModAlt|glfw.ModSuper) == glfw.ModControl && k == glfw.KeyX:
				key = KeyCut
			case mods&(glfw.ModControl|glfw.ModAlt|glfw.ModSuper) == glfw.ModControl && k == glfw.KeyV:
				key = KeyPaste
			case k == glfw.KeyH && mods&(glfw.ModControl|glfw.ModAlt|glfw.ModSuper) == 0:
				q.cur.Keys = append(q.cur.Keys, KeyShowIDs)
			case k == glfw.KeyZ && win.GetKey(glfw.KeyLeftShift) == glfw.Press:
				key = KeyChatWhisper
			case k == glfw.KeyEnter || k == glfw.KeyKPEnter:
				switch {
				case win.GetKey(glfw.KeyLeftControl) == glfw.Press:
					key = KeyChatParty
				case win.GetKey(glfw.KeyLeftAlt) == glfw.Press:
					key = KeyChatGuild
				case win.GetKey(glfw.KeyLeftShift) == glfw.Press:
					key = KeyChatTrade
				case win.GetKey(glfw.KeyRightShift) == glfw.Press:
					key = KeyChatArea
				}
			}
			if key != KeyNone {
				q.cur.Keys = append(q.cur.Keys, key)
				q.suppressChordChar = true
				return
			}
		}
		if mods&(glfw.ModAlt|glfw.ModControl|glfw.ModSuper) == glfw.ModAlt {
			var key Key
			switch {
			case k == glfw.KeyR:
				key = KeyRevolverReset
			case k >= glfw.Key1 && k <= glfw.Key4:
				key = KeyRevolverPage1 + Key(k-glfw.Key1)
			}
			if key != KeyNone {
				q.suppressChordChar = a != glfw.Release
				if a == glfw.Press {
					q.cur.Keys = append(q.cur.Keys, key)
				}
				return
			}
		}
		if k == glfw.KeyR && mods&(glfw.ModAlt|glfw.ModControl|glfw.ModSuper) == 0 && a == glfw.Press {
			q.cur.Keys = append(q.cur.Keys, KeyRevolver)
		}
		if slot := numberRowAction(k, mods); slot >= 0 {
			q.suppressChordChar = slot >= 20 && a != glfw.Release
			if a == glfw.Press {
				q.cur.Actions = append(q.cur.Actions, slot)
			}
			return
		}
		if k >= glfw.KeyKP0 && k <= glfw.KeyKP9 {
			if a == glfw.Press {
				digit := int(k - glfw.KeyKP0)
				q.cur.Actions = append(q.cur.Actions, 10+(digit+9)%10)
			}
			return
		}
		if a == glfw.Release {
			if k >= glfw.KeyA && k <= glfw.KeyZ {
				q.cur.Released += string(rune('A' + k - glfw.KeyA))
			}
			return
		}
		if k == glfw.KeyNumLock {
			if a == glfw.Press {
				q.cur.Keys = append(q.cur.Keys, KeyNumLock)
			}
			return
		}
		if k == glfw.KeyBackspace && a == glfw.Press {
			q.cur.Keys = append(q.cur.Keys, KeyPreviousTarget)
		}
		if mk, ok := keyMap[k]; ok && (a == glfw.Press || mk <= KeyDelete && mk != KeyTab) && (mk != KeyAssist || shortcut) {
			q.cur.Keys = append(q.cur.Keys, mk)
		}
	})
	w.SetScrollCallback(func(_ *glfw.Window, _, dy float64) { q.cur.Wheel += dy * 120 })
	w.SetMouseButtonCallback(func(_ *glfw.Window, b glfw.MouseButton, a glfw.Action, _ glfw.ModifierKey) {
		if q.swapMouse {
			switch b {
			case glfw.MouseButtonLeft:
				b = glfw.MouseButtonRight
			case glfw.MouseButtonRight:
				b = glfw.MouseButtonLeft
			}
		}
		if b == glfw.MouseButtonMiddle {
			q.cur.MiddlePressed = a == glfw.Press
			return
		}
		if b == glfw.MouseButtonRight {
			q.cur.RightDown = a == glfw.Press
			if a == glfw.Press {
				q.cur.RightPressed = true
			}
			return
		}
		if b != glfw.MouseButtonLeft {
			return
		}
		if a == glfw.Press {
			q.cur.Pressed, q.cur.MouseDown = true, true
		} else if a == glfw.Release {
			q.cur.Clicked, q.cur.MouseDown = true, false
		}
	})
	q.win = w
	return q
}

type InputQueue struct {
	win               *Window
	cur               Input
	mouselook         bool
	swapMouse         bool
	charKey           PhysicalKey
	charRepeat        bool
	suppressChordChar bool
	anchorX, anchorY  float64
	lookX, lookY      float64
}

// Frame returns this frame's input and starts collecting the next one.
// Mouse coordinates are in framebuffer pixels.
func (q *InputQueue) Frame() Input {
	x, y := q.win.GetCursorPos()
	ww, wh := q.win.GetSize()
	fw, fh := q.win.GetFramebufferSize()
	sx, sy := 1.0, 1.0
	if ww > 0 && fw > 0 {
		sx = float64(fw) / float64(ww)
	}
	if wh > 0 && fh > 0 {
		sy = float64(fh) / float64(wh)
	}
	in := q.cur
	in.ReadClipboard, in.WriteClipboard = glfw.GetClipboardString, glfw.SetClipboardString
	in.MouseX, in.MouseY = int(x*sx), int(y*sy)
	if q.mouselook {
		in.MouseLook = true
		in.MouseDX, in.MouseDY = (x-q.lookX)*sx, (y-q.lookY)*sy
		in.MouseX, in.MouseY = int(q.anchorX*sx), int(q.anchorY*sy)
		q.lookX, q.lookY = x, y
	}
	if q.win.GetAttrib(glfw.Focused) == 0 {
		q.cur = Input{}
		return Input{MouseX: in.MouseX, MouseY: in.MouseY}
	}
	in.physical = true
	var down [32]byte
	n := 0
	for key := glfw.KeyA; key <= glfw.KeyZ; key++ {
		if q.win.GetKey(key) == glfw.Press {
			in.heldKeys |= bindingKeyBit(key)
			down[n] = byte('A' + key - glfw.KeyA)
			n++
		}
	}
	for i, key := range []glfw.Key{glfw.KeyLeft, glfw.KeyRight, glfw.KeyUp, glfw.KeyDown, glfw.KeyPageUp, glfw.KeyPageDown} {
		if q.win.GetKey(key) == glfw.Press {
			down[n] = "<>^v+-"[i]
			n++
		}
	}
	in.Down = string(down[:n])
	in.Space = q.win.GetKey(glfw.KeySpace) == glfw.Press
	for _, key := range [...]PhysicalKey{glfw.KeySpace, glfw.KeyTab, glfw.KeyEscape, glfw.KeyNumLock} {
		if q.win.GetKey(key) == glfw.Press {
			in.heldKeys |= bindingKeyBit(key)
		}
	}
	var mods glfw.ModifierKey
	for _, modifier := range []struct {
		left, right glfw.Key
		flag        glfw.ModifierKey
	}{
		{glfw.KeyLeftControl, glfw.KeyRightControl, glfw.ModControl},
		{glfw.KeyLeftShift, glfw.KeyRightShift, glfw.ModShift},
		{glfw.KeyLeftAlt, glfw.KeyRightAlt, glfw.ModAlt},
		{glfw.KeyLeftSuper, glfw.KeyRightSuper, glfw.ModSuper},
	} {
		if q.win.GetKey(modifier.left) == glfw.Press || q.win.GetKey(modifier.right) == glfw.Press {
			mods |= modifier.flag
		}
	}
	in.Ctrl = mods&glfw.ModControl != 0
	for digit := 0; digit < 10; digit++ {
		slot := (digit + 9) % 10
		key := glfw.Key0 + glfw.Key(digit)
		if action := numberRowAction(key, mods); action >= 0 && q.win.GetKey(key) == glfw.Press {
			in.ActionHeld |= 1 << action
		}
		if key := glfw.KeyKP0 + glfw.Key(digit); q.win.GetKey(key) == glfw.Press {
			in.ActionHeld |= 1 << (10 + slot)
			in.heldKeys |= bindingKeyBit(key)
		}
	}
	q.cur = Input{MouseDown: in.MouseDown, RightDown: in.RightDown, Shift: in.Shift}
	return in
}

// SetMouseLook provides unbounded right-drag deltas and restores the original
// pointer location on release, matching Game.exe 0x5316e0.
func (q *InputQueue) SetMouseLook(active bool) {
	active = active && q.win.GetAttrib(glfw.Focused) != 0
	if active == q.mouselook {
		return
	}
	q.mouselook = active
	if active {
		q.anchorX, q.anchorY = q.win.GetCursorPos()
		q.win.SetInputMode(glfw.CursorMode, glfw.CursorDisabled)
		q.lookX, q.lookY = q.win.GetCursorPos()
	} else {
		q.win.SetInputMode(glfw.CursorMode, glfw.CursorNormal)
		q.win.SetCursorPos(q.anchorX, q.anchorY)
	}
}

// SetSwapMouse applies the new mapping between gestures, so a release can
// always reach the logical button that owned the press.
func (q *InputQueue) SetSwapMouse(swap bool) {
	if q.swapMouse == swap || q.cur.MouseDown || q.cur.RightDown {
		return
	}
	q.swapMouse = swap
}
