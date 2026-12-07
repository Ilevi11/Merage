package db

import (
	"fmt"
	"testing"
)

func TestSeedTestAccountRoles(t *testing.T) {
	p := sqliteFixture(t)
	// Simulate a runtime copied from the old seed before migration 48.
	if _, err := p.Exec(`UPDATE PS_UserData_Users_Master SET Admin=1 WHERE UserID GLOB 'normal[1-5]'`); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(`DELETE FROM GX_SchemaMigrations WHERE Version>=48`); err != nil {
		t.Fatal(err)
	}
	if err := migrate(t.Context(), p, migrations); err != nil {
		t.Fatal(err)
	}
	var migrationVersion, corrected int
	if err := p.QueryRow(`SELECT MAX(Version) FROM GX_SchemaMigrations`).Scan(&migrationVersion); err != nil {
		t.Fatal(err)
	}
	if err := p.QueryRow(`SELECT COUNT(*) FROM PS_UserData_Users_Master WHERE UserID GLOB 'normal[1-5]' AND Admin=1`).Scan(&corrected); err != nil || corrected != 0 {
		t.Fatalf("migration %d left %d regular accounts as admins (%v)", migrationVersion, corrected, err)
	}
	for i := 1; i <= 5; i++ {
		var admin bool
		var level int
		if err := p.QueryRow(`SELECT Admin,AdminLevel FROM PS_UserData_Users_Master WHERE UserID=?`, fmt.Sprintf("admin%d", i)).Scan(&admin, &level); err != nil || !admin {
			t.Fatalf("admin%d role = %t (level %d), err %v", i, admin, level, err)
		}
		if err := p.QueryRow(`SELECT Admin,AdminLevel FROM PS_UserData_Users_Master WHERE UserID=?`, fmt.Sprintf("normal%d", i)).Scan(&admin, &level); err != nil || admin {
			t.Fatalf("normal%d role = %t (level %d), err %v", i, admin, level, err)
		}
	}
}

func TestGMGrantRollsBackAllChanges(t *testing.T) {
	p := sqliteFixture(t)
	item := Item{Bag: 1, Slot: 0, Type: 25, TypeID: 1, Count: 2}
	if err := AddCharacterItem(990100, &item); err != nil {
		t.Fatal(err)
	}
	changed := item
	changed.Count = 10
	added := item
	added.Slot = 1 // Reusing the UID must fail after the UPDATE.
	if err := ApplyGMItemGrant(990100, []Item{changed}, []Item{added}); err == nil {
		t.Fatal("duplicate UID accepted")
	}
	var count int
	if err := p.QueryRow(`SELECT [Count] FROM PS_GameData_CharItems WHERE CharID=990100 AND ItemUID=?`, item.UID).Scan(&count); err != nil || count != 2 {
		t.Fatal("partial grant persisted", count, err)
	}
	if err := ApplyGMItemGrant(990101, []Item{changed}, nil); err == nil {
		t.Fatal("another character's item updated")
	}
	if err := ApplyGMItemGrant(990100, []Item{changed}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Exec(`INSERT INTO PS_UserData_Users_Master(UserUID,UserID,Pw,Admin,AdminLevel,UseQueue,Status,Leave,UserType,Point) VALUES(990999,'gm_role_probe','local',0,255,0,0,0,'N',0)`); err != nil {
		t.Fatal(err)
	}
	a, err := AccountByUID(990999)
	if err != nil || a.Admin || a.AdminLevel != 255 {
		t.Fatal("role must use Admin independently of legacy level", a.Admin, err)
	}
	if _, err = p.Exec(`UPDATE PS_UserData_Users_Master SET Admin=1 WHERE UserUID=990999`); err != nil {
		t.Fatal(err)
	}
	a, err = AccountByUID(990999)
	if err != nil || !a.Admin {
		t.Fatal("GM flag not read", err)
	}
}
