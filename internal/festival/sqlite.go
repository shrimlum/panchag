package festival

import (
	"database/sql"
	"fmt"
	"strconv"

	_ "modernc.org/sqlite" // SQLite driver
)

const festivalSchema = `
CREATE TABLE IF NOT EXISTS festivals (
  id TEXT PRIMARY KEY,
  name_en TEXT NOT NULL DEFAULT '',
  name_sa TEXT NOT NULL DEFAULT '',
  tags TEXT NOT NULL DEFAULT '',
  month_type TEXT NOT NULL DEFAULT '',
  month_number INTEGER NOT NULL DEFAULT 0,
  anga_type TEXT NOT NULL DEFAULT '',
  anga_number INTEGER NOT NULL DEFAULT 0,
  kaala TEXT NOT NULL DEFAULT '',
  priority TEXT NOT NULL DEFAULT '',
  adhika_maasa_handling TEXT NOT NULL DEFAULT '',
  anchor_festival_id TEXT NOT NULL DEFAULT '',
  offset INTEGER NOT NULL DEFAULT 0,
  description_en TEXT NOT NULL DEFAULT ''
);
`

// LoadSQLite loads festival rules from a SQLite database file.
func LoadSQLite(path string) (*Collection, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = db.Close() }()
	return ReadSQLite(db, path)
}

// ReadSQLite loads rules from an open DB.
func ReadSQLite(db *sql.DB, source string) (*Collection, error) {
	rows, err := db.Query(`
SELECT id, name_en, name_sa, tags, month_type, month_number, anga_type, anga_number,
       kaala, priority, adhika_maasa_handling, anchor_festival_id, offset, description_en
FROM festivals
ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("festival sqlite: %w", err)
	}
	defer func() { _ = rows.Close() }()

	c := newCollection()
	for rows.Next() {
		var (
			id, nameEn, nameSa, tags, monthType, angaType, kaala, priority string
			adhika, anchor, desc                                           string
			monthNum, angaNum, offset                                      int
		)
		if err := rows.Scan(
			&id, &nameEn, &nameSa, &tags, &monthType, &monthNum, &angaType, &angaNum,
			&kaala, &priority, &adhika, &anchor, &offset, &desc,
		); err != nil {
			return nil, err
		}
		r := Rule{
			ID:   id,
			Tags: splitTags(tags),
			Timing: Timing{
				MonthType:           monthType,
				MonthNumber:         monthNum,
				AngaType:            angaType,
				AngaNumber:          angaNum,
				Kaala:               kaala,
				Priority:            priority,
				AdhikaMaasaHandling: adhika,
				AnchorFestivalID:    anchor,
				Offset:              offset,
			},
			Names:       map[string][]string{},
			Description: map[string]string{},
			SourcePath:  source,
		}
		if nameEn != "" {
			r.Names["en"] = []string{nameEn}
		}
		if nameSa != "" {
			r.Names["sa"] = []string{nameSa}
		}
		if desc != "" {
			r.Description["en"] = desc
		}
		if err := c.add(r); err != nil {
			return nil, err
		}
	}
	return c, rows.Err()
}

// WriteSQLite creates/replaces path with the festival catalog.
func WriteSQLite(path string, c *Collection) error {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec(festivalSchema); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM festivals`); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
INSERT INTO festivals (
  id, name_en, name_sa, tags, month_type, month_number, anga_type, anga_number,
  kaala, priority, adhika_maasa_handling, anchor_festival_id, offset, description_en
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer func() { _ = stmt.Close() }()
	for _, r := range c.Rules {
		row := rowFromRule(r)
		monthNum, _ := strconv.Atoi(row[5])
		angaNum, _ := strconv.Atoi(row[7])
		offset, _ := strconv.Atoi(row[12])
		if _, err := stmt.Exec(
			row[0], row[1], row[2], row[3], row[4], monthNum, row[6], angaNum,
			row[8], row[9], row[10], row[11], offset, row[13],
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}
