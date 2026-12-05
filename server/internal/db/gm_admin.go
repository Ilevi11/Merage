package db

import (
	"database/sql"
	"errors"
	"strings"
)

// GX GM panel account actions. A ban blocks the account through the original
// Status/Users_Block pair (status 2 with an end date far in the future), so
// login refuses it and live sessions are revoked by the periodic
// authorization check; GX_Bans keeps the reason for the panel.

const gmBanTable = `CREATE TABLE IF NOT EXISTS GX_Bans (UserUID INTEGER PRIMARY KEY, CharName TEXT NOT NULL,
	Reason TEXT NOT NULL, BannedBy TEXT NOT NULL, BannedAt TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`

// AccountOfCharacter returns the account of a (not deleted) character name.
func AccountOfCharacter(name string) (uint32, string, error) {
	pool, err := ReadPool()
	if err != nil {
		return 0, "", err
	}
	c, cancel := ctx()
	defer cancel()
	var uid int32
	var exact string
	err = pool.QueryRowContext(c, `SELECT UserUID, CharName FROM PS_GameData_Chars WHERE CharName = ?1 COLLATE NOCASE AND Del = 0 ORDER BY CharID DESC LIMIT 1`, strings.TrimSpace(name)).Scan(&uid, &exact)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", ErrNotFound
	}
	return uint32(uid), exact, err
}

// BanAccount blocks an account indefinitely and records why.
func BanAccount(userUID uint32, charName, reason, by string) error {
	pool, err := Pool(UserData)
	if err != nil {
		return err
	}
	c, cancel := ctx()
	defer cancel()
	return withTx(c, pool, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(c, gmBanTable); err != nil {
			return err
		}
		if _, err := tx.ExecContext(c, `UPDATE PS_UserData_Users_Master SET Status = 2 WHERE UserUID = ?1`, int32(userUID)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(c, `DELETE FROM PS_UserData_Users_Block WHERE UserUID = ?1`, int32(userUID)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(c, `INSERT INTO PS_UserData_Users_Block (UserUID, BlockEndDate) VALUES (?1, '9999-12-31 00:00:00')`, int32(userUID)); err != nil {
			return err
		}
		_, err := tx.ExecContext(c, `INSERT OR REPLACE INTO GX_Bans (UserUID, CharName, Reason, BannedBy) VALUES (?1, ?2, ?3, ?4)`, int32(userUID), charName, reason, by)
		return err
	})
}

// UnbanAccount lifts a GM ban.
func UnbanAccount(userUID uint32) error {
	pool, err := Pool(UserData)
	if err != nil {
		return err
	}
	c, cancel := ctx()
	defer cancel()
	return withTx(c, pool, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(c, gmBanTable); err != nil {
			return err
		}
		if _, err := tx.ExecContext(c, `UPDATE PS_UserData_Users_Master SET Status = 0 WHERE UserUID = ?1 AND Status BETWEEN 2 AND 6`, int32(userUID)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(c, `DELETE FROM PS_UserData_Users_Block WHERE UserUID = ?1`, int32(userUID)); err != nil {
			return err
		}
		_, err := tx.ExecContext(c, `DELETE FROM GX_Bans WHERE UserUID = ?1`, int32(userUID))
		return err
	})
}

// BanEntry is one row of the panel's ban list.
type BanEntry struct {
	CharName, Reason, By, At string
}

// Bans lists GM bans, newest first.
func Bans() ([]BanEntry, error) {
	pool, err := Pool(UserData)
	if err != nil {
		return nil, err
	}
	c, cancel := ctx()
	defer cancel()
	if _, err := pool.ExecContext(c, gmBanTable); err != nil {
		return nil, err
	}
	rows, err := pool.QueryContext(c, `SELECT CharName, Reason, BannedBy, BannedAt FROM GX_Bans ORDER BY BannedAt DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BanEntry
	for rows.Next() {
		var e BanEntry
		if err := rows.Scan(&e.CharName, &e.Reason, &e.By, &e.At); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// SetPoints sets an account's item-mall balance (GM panel).
func SetPoints(userUID, points uint32) error {
	pool, err := Pool(UserData)
	if err != nil {
		return err
	}
	c, cancel := ctx()
	defer cancel()
	_, err = pool.ExecContext(c, `UPDATE PS_UserData_Users_Master SET Point = ?2 WHERE UserUID = ?1`, int32(userUID), int64(points))
	return err
}
