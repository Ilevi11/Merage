package db

import "database/sql"

// GX daily login reward: the first character entry of an account on a new
// (server local) day earns cash points once.

const gxDailyTable = `CREATE TABLE IF NOT EXISTS GX_DailyReward (UserUID INTEGER PRIMARY KEY, LastDay TEXT NOT NULL)`

// ClaimDailyReward adds points to the account when it has not claimed on day
// (YYYY-MM-DD) yet, and returns the new balance and whether it was granted.
func ClaimDailyReward(userUID uint32, day string, points uint32) (uint32, bool, error) {
	pool, err := Pool(UserData)
	if err != nil {
		return 0, false, err
	}
	c, cancel := ctx()
	defer cancel()
	var balance uint32
	granted := false
	err = withTx(c, pool, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(c, gxDailyTable); err != nil {
			return err
		}
		r, err := tx.ExecContext(c, `INSERT INTO GX_DailyReward (UserUID, LastDay) VALUES (?1, ?2)
			ON CONFLICT(UserUID) DO UPDATE SET LastDay = excluded.LastDay WHERE LastDay <> excluded.LastDay`, int32(userUID), day)
		if err != nil {
			return err
		}
		if n, _ := r.RowsAffected(); n == 0 {
			return nil
		}
		if _, err := tx.ExecContext(c, `UPDATE PS_UserData_Users_Master SET Point = MIN(COALESCE(Point, 0) + ?2, 2000000000) WHERE UserUID = ?1`, int32(userUID), int64(points)); err != nil {
			return err
		}
		var p int64
		if err := tx.QueryRowContext(c, `SELECT COALESCE(Point, 0) FROM PS_UserData_Users_Master WHERE UserUID = ?1`, int32(userUID)).Scan(&p); err != nil {
			return err
		}
		balance, granted = uint32(max(p, 0)), true
		return nil
	})
	return balance, granted, err
}
