package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestAccountTimeoutDisconnectsWithoutChangingCharacter(t *testing.T) {
	a := inputApp()
	a.state.Phase = game.PhaseCharSelect
	a.state.Slots[0] = proto.CharacterSlot{ID: 10}
	st := a.state
	a.account = accountAction{op: proto.DeleteCharacter, id: 10, deadline: 1}
	a.accountMessage.Open("Pending", false)
	a.updateCharacters(&platform.Input{}, 1024, 768, 2)
	if a.state != nil || a.screen != screenLogin || a.accountMessage.Visible || a.account.op != 0 {
		t.Fatal("timed-out request left a usable ambiguous account session")
	}
	if st.Slots[0].PendingDelete {
		t.Fatal("timeout predicted a deletion")
	}
}

func TestAccountResponseMustMatchPendingCharacter(t *testing.T) {
	a := inputApp()
	a.account = accountAction{op: proto.DeleteCharacter, id: 10, deadline: 10}
	w := proto.NewWriter(proto.DeleteCharacter)
	w.U8(0)
	w.U32(20)
	a.confirmedAccount(w.Bytes())
	if a.account.op != proto.DeleteCharacter || a.account.id != 10 || a.accountMessage.Visible {
		t.Fatal("another character's response completed the pending request")
	}
}

func TestAccountModalOwnsDismissalAndRosterChangesInvalidateConfirmation(t *testing.T) {
	a := inputApp()
	a.state.Phase = game.PhaseCharSelect
	a.state.Slots[0] = proto.CharacterSlot{ID: 10}
	a.confirmCharacterRemoval(a.state.Slots[0])
	a.state.Slots[0] = proto.CharacterSlot{ID: 20}
	if !a.updateAccountMessage(&platform.Input{Keys: []platform.Key{platform.KeyEnter}}, 1024, 768) {
		t.Fatal("closing Enter was not consumed")
	}
	if a.account.confirm.ID != 0 || a.account.op != 0 || a.accountMessage.Visible {
		t.Fatal("stale confirmation was retained or changed its target")
	}
}

func TestClickingDeletedCharacterOffersRestore(t *testing.T) {
	a := inputApp()
	a.state.Phase = game.PhaseCharSelect
	a.state.Slots[0] = proto.CharacterSlot{ID: 10, PendingDelete: true}
	a.state.Slots[1] = proto.CharacterSlot{ID: 20}
	a.chars = &ui.CharSelect{Selected: -1}
	a.chars.SetChars(a.state.Slots)

	a.chars.SlotClicked = 1
	a.offerCharacterRestore()
	if a.accountMessage.Visible {
		t.Fatal("clicking a normal character asked to restore it")
	}
	a.chars.SlotClicked = 0
	a.offerCharacterRestore()
	if !a.accountMessage.Visible || a.account.confirm.ID != 10 || !a.account.confirm.PendingDelete {
		t.Fatal("clicking a deleted character did not offer to restore it")
	}
}

func TestDeletedCharacterPreviewIsAGhost(t *testing.T) {
	c := &scene.Character{}
	deletionGhost(c, true)
	if !c.Concealed || c.FadeOpacity != render.GhostOpacity {
		t.Fatal("a character waiting for deletion is not drawn as a spirit")
	}
	deletionGhost(c, false)
	if c.Concealed || c.FadeOpacity != 0 {
		t.Fatal("a restored character stayed translucent")
	}
}

// After a deletion is confirmed nothing stays selected and the preview is
// dropped (0x46bcea..0x46bd87).
func TestDeletionLeavesNoCharacterSelected(t *testing.T) {
	a := inputApp()
	a.state.Phase = game.PhaseCharSelect
	a.state.Slots[0] = proto.CharacterSlot{ID: 10}
	a.state.Slots[1] = proto.CharacterSlot{ID: 20}
	a.chars = &ui.CharSelect{Selected: 0}
	a.chars.SetChars(a.state.Slots)
	a.actor, a.actorID = &scene.Character{}, 10
	a.account = accountAction{op: proto.DeleteCharacter, id: 10, deadline: 10}
	w := proto.NewWriter(proto.DeleteCharacter)
	w.U8(0)
	w.U32(10)
	a.confirmedAccount(w.Bytes())
	a.chars.SetChars(a.state.Slots) // the roster refreshes every frame
	if a.chars.Selected != -1 || a.actor != nil {
		t.Fatal("the deleted character stayed selected", a.chars.Selected)
	}
}
