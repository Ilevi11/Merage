package app

import (
	"log"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type accountAction struct {
	op       proto.Opcode
	id       uint32
	deadline float64
	confirm  proto.CharacterSlot
}

func (a *App) accountText(id int, fallback string) string {
	if text := a.msg.Get(id); text != "" {
		return text
	}
	return fallback
}

func (a *App) sendAccountAction(op proto.Opcode, id uint32) {
	if a.world == nil || a.account.op != 0 {
		return
	}
	packet := proto.SelectCharacterPacket(id)
	switch op {
	case proto.DeleteCharacter:
		packet = proto.DeleteCharacterPacket(id)
	case proto.RestoreCharacter:
		packet = proto.RestoreCharacterPacket(id)
	}
	if err := a.world.Send(packet); err != nil {
		a.backToLoginID(12001)
		return
	}
	a.account.op, a.account.id, a.account.deadline = op, id, a.clock+10
	a.chars.Busy = true
}

// The modal owns the entire frame, including its closing release/Enter.
func (a *App) updateAccountMessage(in *platform.Input, w, h int) bool {
	if a.accountMessage == nil || !a.accountMessage.Visible {
		return false
	}
	result := a.accountMessage.Update(in, w, h)
	if result == ui.MessageNone {
		return true
	}
	target := a.account.confirm
	a.account.confirm = proto.CharacterSlot{}
	if result == ui.MessageOK && target.ID != 0 {
		for _, ch := range a.state.Slots {
			if ch.ID == target.ID && ch.PendingDelete == target.PendingDelete {
				op := proto.DeleteCharacter
				if ch.PendingDelete {
					op = proto.RestoreCharacter
				}
				a.sendAccountAction(op, ch.ID)
				break
			}
		}
	}
	return true
}

func (a *App) confirmCharacterRemoval(ch proto.CharacterSlot) {
	a.account.confirm = ch
	id, fallback := 5064, "Do you really want to delete this character?"
	if ch.PendingDelete {
		id, fallback = 10093, "Do you want to restore this character?"
	}
	a.accountMessage.Open(a.accountText(id, fallback), true)
}

func (a *App) confirmedAccount(p []byte) {
	op := proto.Op(p)
	if op == proto.CreateCharacter && a.creating {
		result, err := proto.DecodeU8(p)
		if err != nil {
			return // State.Apply already reports malformed packets.
		}
		a.create.Busy = false
		if result == 0 {
			a.creating, a.actor = false, nil
		} else {
			a.accountMessage.Open(a.tr(5046), false)
		}
		return
	}
	if op != a.account.op || a.account.op == 0 {
		return
	}
	r, err := proto.DecodeIDResult(p)
	if err != nil {
		return
	}
	if r.ID != a.account.id {
		log.Printf("character response %04x: id %d, expected %d", op, r.ID, a.account.id)
		return
	}
	a.account, a.chars.Busy = accountAction{}, false
	if r.Result != 0 {
		a.accountMessage.Open(a.tr(12002), false)
		return
	}
	if op == proto.DeleteCharacter {
		// 0x46bcea..0x46bd87: the preview is dropped and nothing stays selected.
		if a.chars != nil {
			a.chars.ClearSelection()
		}
		a.actor = nil
		a.accountMessage.Open(a.tr(10092), false)
	} else if op == proto.RestoreCharacter {
		a.accountMessage.Open(a.tr(10094), false)
	}
}

// offerCharacterRestore follows 0x46b020 (0x46b111..0x46b186): clicking a
// character waiting for deletion opens the restore confirmation (message
// 10093) at once; OK sends the restore request.
func (a *App) offerCharacterRestore() {
	sel := a.chars.SlotClicked
	if sel < 0 || sel >= len(a.chars.Chars) || a.chars.Chars[sel] == nil {
		return
	}
	ch := a.chars.Chars[sel]
	if !ch.PendingDelete || a.account.op != 0 || a.accountMessage.Visible {
		return
	}
	a.confirmCharacterRemoval(*ch)
}
