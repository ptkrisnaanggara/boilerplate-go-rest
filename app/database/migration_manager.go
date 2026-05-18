package database

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"boilerplate-go-rest/facades"
)

const (
	upMarker   = "-- +++ UP Migration"
	downMarker = "-- --- DOWN Migration"
)

func ensureMigrationsTable() error {
	return facades.DB.Exec(`
		CREATE TABLE IF NOT EXISTS migrations (
			id SERIAL PRIMARY KEY,
			filename VARCHAR(255) NOT NULL,
			batch INT NOT NULL,
			migrated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`).Error
}

func getLastBatch() (int, error) {
	var res struct{ Batch int }
	if err := facades.DB.Raw("SELECT COALESCE(MAX(batch),0) AS batch FROM migrations").Scan(&res).Error; err != nil {
		return 0, err
	}
	return res.Batch, nil
}

func parseMigrationFile(content string) (upStmts, downStmts []string) {
	parts := strings.Split(content, downMarker)
	upPart := parts[0]
	downPart := ""
	if len(parts) > 1 {
		downPart = parts[1]
	}
	upPart = strings.Replace(upPart, upMarker, "", 1)
	return parseSQLStatements(upPart), parseSQLStatements(downPart)
}

// RunMigration runs a single migration file
func RunMigration(filename string) error {
	if err := ensureMigrationsTable(); err != nil {
		return err
	}

	last, err := getLastBatch()
	if err != nil {
		return err
	}
	batch := last + 1

	path := fmt.Sprintf("app/database/migrations/%s.sql", filename)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read migration file: %v", err)
	}

	ups, _ := parseMigrationFile(string(data))
	for _, sql := range ups {
		if err := facades.DB.Exec(sql).Error; err != nil {
			return fmt.Errorf("failed running migration: %v", err)
		}
	}

	if err := facades.DB.Exec(
		"INSERT INTO migrations(filename,batch) VALUES(?,?)", filename, batch,
	).Error; err != nil {
		return fmt.Errorf("failed to insert migration record: %v", err)
	}

	return nil
}

// RollbackMigration rolls back a specific migration file
func RollbackMigration(filename string) error {
	path := fmt.Sprintf("app/database/migrations/%s.sql", filename)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read migration file: %v", err)
	}
	_, downs := parseMigrationFile(string(data))
	for _, sql := range downs {
		if err := facades.DB.Exec(sql).Error; err != nil {
			return fmt.Errorf("failed to rollback: %v", err)
		}
	}
	return nil
}

func parseSQLStatements(content string) []string {
	var stmts []string
	var currentStmt strings.Builder
	inDollarQuote := false

	for i := 0; i < len(content); i++ {
		c := content[i]

		// Check for dollar quote start/end $$
		if i+1 < len(content) && c == '$' && content[i+1] == '$' {
			inDollarQuote = !inDollarQuote
			currentStmt.WriteString("$$")
			i++ // skip next $
			continue
		}

		// Only split on semicolon when not in dollar quote
		if c == ';' && !inDollarQuote {
			stmt := strings.TrimSpace(currentStmt.String())
			if stmt != "" {
				stmts = append(stmts, stmt)
			}
			currentStmt.Reset()
			continue
		}

		currentStmt.WriteByte(c)
	}

	// Add the last statement if any
	if stmt := strings.TrimSpace(currentStmt.String()); stmt != "" {
		stmts = append(stmts, stmt)
	}

	return stmts
}

// RunAllMigrations runs all pending migrations
func RunAllMigrations() error {
	if err := ensureMigrationsTable(); err != nil {
		return err
	}

	var lastBatch struct{ Batch int }
	if err := facades.DB.Raw(
		"SELECT COALESCE(MAX(batch),0) AS batch FROM migrations",
	).Scan(&lastBatch).Error; err != nil {
		return err
	}
	batch := lastBatch.Batch + 1

	files, err := os.ReadDir("app/database/migrations")
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %v", err)
	}
	var toRun []string
	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".sql") {
			name := strings.TrimSuffix(f.Name(), ".sql")
			var cnt int64
			facades.DB.Raw(
				"SELECT COUNT(*) FROM migrations WHERE filename = ?", name,
			).Scan(&cnt)
			if cnt == 0 {
				toRun = append(toRun, name)
			}
		}
	}
	sort.Strings(toRun)

	for _, name := range toRun {
		log.Println("Running migration:", name)

		data, err := os.ReadFile(
			fmt.Sprintf("app/database/migrations/%s.sql", name),
		)
		if err != nil {
			return fmt.Errorf("failed to read %s: %v", name, err)
		}
		parts := strings.Split(
			string(data), "-- --- DOWN Migration",
		)
		up := strings.Replace(
			parts[0], "-- +++ UP Migration", "", 1,
		)

		for _, stmt := range parseSQLStatements(up) {
			if err := facades.DB.Exec(stmt).Error; err != nil {
				return fmt.Errorf("failed %s: %v", name, err)
			}
		}

		if err := facades.DB.Exec(
			"INSERT INTO migrations(filename,batch) VALUES(?,?)",
			name, batch,
		).Error; err != nil {
			return fmt.Errorf("failed to insert record %s: %v", name, err)
		}
	}

	log.Printf("Batch %d applied", batch)
	return nil
}

// RunAllRollbacks rolls back all migration batches
func RunAllRollbacks() error {
	if err := ensureMigrationsTable(); err != nil {
		return err
	}
	last, _ := getLastBatch()
	for b := last; b >= 1; b-- {
		if err := RollbackBatch(b); err != nil {
			return err
		}
	}
	return nil
}

// RollbackBatch rolls back a specific migration batch
func RollbackBatch(batch int) error {
	if err := ensureMigrationsTable(); err != nil {
		return err
	}
	var rows []struct{ Filename string }
	facades.DB.Raw("SELECT filename FROM migrations WHERE batch=? ORDER BY id DESC", batch).Scan(&rows)
	for _, r := range rows {
		log.Println("Rolling back migration:", r.Filename)
		if err := RollbackMigration(r.Filename); err != nil {
			return err
		}
		facades.DB.Exec("DELETE FROM migrations WHERE filename=?", r.Filename)
	}
	log.Printf("Batch %d rolled back", batch)
	return nil
}

// RollbackLastBatch rolls back the last migration batch
func RollbackLastBatch() error {
	last, _ := getLastBatch()
	if last == 0 {
		log.Println("No batch to rollback")
		return nil
	}
	return RollbackBatch(last)
}

// FreshMigrations drops and re-runs all migrations
func FreshMigrations() error {
	if err := ensureMigrationsTable(); err != nil {
		return err
	}
	facades.DB.Exec("TRUNCATE migrations")
	return RunAllMigrations()
}
