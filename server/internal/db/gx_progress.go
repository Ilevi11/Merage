package db

import (
	"database/sql"
	"errors"
)

// GX progression (battle pass, monster mastery, dailies, achievements): one
// JSON document per character, owned by the world session of that character.

const gxProgressTable = `CREATE TABLE IF NOT EXISTS GX_Progress (CharID INTEGER PRIMARY KEY, Data TEXT NOT NULL)`

// LoadGXProgress returns the saved progression document of a character, or
// "" when it has none yet.
func LoadGXProgress(charID uint32) (string, error) {
	pool, err := Pool(GameData)
	if err != nil {
		return "", err
	}
	c, cancel := ctx()
	defer cancel()
	if _, err := pool.ExecContext(c, gxProgressTable); err != nil {
		return "", err
	}
	var data string
	err = pool.QueryRowContext(c, `SELECT Data FROM GX_Progress WHERE CharID = ?1`, int64(charID)).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return data, err
}

// SaveGXProgress stores the progression document of a character.
func SaveGXProgress(charID uint32, data string) error {
	pool, err := Pool(GameData)
	if err != nil {
		return err
	}
	c, cancel := ctx()
	defer cancel()
	if _, err := pool.ExecContext(c, gxProgressTable); err != nil {
		return err
	}
	_, err = pool.ExecContext(c, `INSERT INTO GX_Progress (CharID, Data) VALUES (?1, ?2)
		ON CONFLICT(CharID) DO UPDATE SET Data = excluded.Data`, int64(charID), data)
	return err
}

// AddPoints changes an account's cash points by delta (negative spends) and
// returns the new balance. A spend larger than the balance changes nothing
// and reports ok=false.
func AddPoints(userUID uint32, delta int64) (balance uint32, ok bool, err error) {
	pool, err := Pool(UserData)
	if err != nil {
		return 0, false, err
	}
	c, cancel := ctx()
	defer cancel()
	err = withTx(c, pool, func(tx *sql.Tx) error {
		var p int64
		if err := tx.QueryRowContext(c, `SELECT COALESCE(Point, 0) FROM PS_UserData_Users_Master WHERE UserUID = ?1`, int32(userUID)).Scan(&p); err != nil {
			return err
		}
		next := p + delta
		if next < 0 {
			balance = uint32(max(p, 0))
			return nil
		}
		next = min(next, 2_000_000_000)
		if _, err := tx.ExecContext(c, `UPDATE PS_UserData_Users_Master SET Point = ?2 WHERE UserUID = ?1`, int32(userUID), next); err != nil {
			return err
		}
		balance, ok = uint32(next), true
		return nil
	})
	return balance, ok, err
}

// GXRankEntry is one row of a GX progression leaderboard.
type GXRankEntry struct {
	Name               string
	Level, Job, Family int
	Value              int64
}

// gxRankKeys are the progression fields a leaderboard may sort by.
var gxRankKeys = map[string]bool{"xp": true, "kills": true, "pvp": true, "bestStreak": true}

// GXLeaderboard returns the top characters by a progression field.
func GXLeaderboard(key string, limit int) ([]GXRankEntry, error) {
	if !gxRankKeys[key] {
		return nil, errors.New("unknown leaderboard")
	}
	pool, err := Pool(GameData)
	if err != nil {
		return nil, err
	}
	c, cancel := ctx()
	defer cancel()
	if _, err := pool.ExecContext(c, gxProgressTable); err != nil {
		return nil, err
	}
	rows, err := pool.QueryContext(c, `SELECT c.CharName, c.Level, c.Job, c.Family,
			CAST(COALESCE(json_extract(p.Data, '$.' || ?1), 0) AS INTEGER) AS v
		FROM GX_Progress p JOIN PS_GameData_Chars c ON c.CharID = p.CharID
		WHERE COALESCE(c.Del, 0) = 0 AND v > 0
		ORDER BY v DESC, c.Level DESC LIMIT ?2`, key, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GXRankEntry
	for rows.Next() {
		var e GXRankEntry
		if err := rows.Scan(&e.Name, &e.Level, &e.Job, &e.Family, &e.Value); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

const gxSeasonTable = `CREATE TABLE IF NOT EXISTS GX_Season (ID INTEGER PRIMARY KEY, Data TEXT NOT NULL)`

// LoadGXSeason returns the stored battle pass season, or "" when none.
func LoadGXSeason() (string, error) {
	pool, err := Pool(GameData)
	if err != nil {
		return "", err
	}
	c, cancel := ctx()
	defer cancel()
	if _, err := pool.ExecContext(c, gxSeasonTable); err != nil {
		return "", err
	}
	var data string
	err = pool.QueryRowContext(c, `SELECT Data FROM GX_Season WHERE ID = 1`).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return data, err
}

// SaveGXSeason stores the battle pass season.
func SaveGXSeason(data string) error {
	pool, err := Pool(GameData)
	if err != nil {
		return err
	}
	c, cancel := ctx()
	defer cancel()
	if _, err := pool.ExecContext(c, gxSeasonTable); err != nil {
		return err
	}
	_, err = pool.ExecContext(c, `INSERT INTO GX_Season (ID, Data) VALUES (1, ?1)
		ON CONFLICT(ID) DO UPDATE SET Data = excluded.Data`, data)
	return err
}

// LoadGXDoc returns a stored GX JSON document of the GX_Season table
// (1: season, 2: world events), or "" when none.
func LoadGXDoc(id int) (string, error) {
	pool, err := Pool(GameData)
	if err != nil {
		return "", err
	}
	c, cancel := ctx()
	defer cancel()
	if _, err := pool.ExecContext(c, gxSeasonTable); err != nil {
		return "", err
	}
	var data string
	err = pool.QueryRowContext(c, `SELECT Data FROM GX_Season WHERE ID = ?1`, id).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return data, err
}

// SaveGXDoc stores a GX JSON document (see LoadGXDoc).
func SaveGXDoc(id int, data string) error {
	pool, err := Pool(GameData)
	if err != nil {
		return err
	}
	c, cancel := ctx()
	defer cancel()
	if _, err := pool.ExecContext(c, gxSeasonTable); err != nil {
		return err
	}
	_, err = pool.ExecContext(c, `INSERT INTO GX_Season (ID, Data) VALUES (?1, ?2)
		ON CONFLICT(ID) DO UPDATE SET Data = excluded.Data`, id, data)
	return err
}

// GXGuildLeaderboard ranks guilds by the GX progress of their members:
// Name is the guild, Level its ranked member count, Family its faction.
func GXGuildLeaderboard(limit int) ([]GXRankEntry, error) {
	pool, err := Pool(GameData)
	if err != nil {
		return nil, err
	}
	c, cancel := ctx()
	defer cancel()
	if _, err := pool.ExecContext(c, gxProgressTable); err != nil {
		return nil, err
	}
	rows, err := pool.QueryContext(c, `SELECT g.GuildName, COUNT(*), g.Country,
			CAST(SUM(COALESCE(json_extract(p.Data,'$.kills'),0) + 50*COALESCE(json_extract(p.Data,'$.bosses'),0) + 5*COALESCE(json_extract(p.Data,'$.pvp'),0)) AS INTEGER) AS v
		FROM GX_Progress p
		JOIN PS_GameData_GuildChars gc ON gc.CharID = p.CharID AND gc.Del = 0
		JOIN PS_GameData_Guilds g ON g.GuildID = gc.GuildID AND COALESCE(g.Del, 0) = 0
		GROUP BY g.GuildID HAVING v > 0 ORDER BY v DESC LIMIT ?1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GXRankEntry
	for rows.Next() {
		var e GXRankEntry
		if err := rows.Scan(&e.Name, &e.Level, &e.Family, &e.Value); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
