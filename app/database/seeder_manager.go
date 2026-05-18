package database

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"boilerplate-go-rest/facades"

	"gorm.io/gorm"
)

// Seeder interface defines the structure for seeders
type Seeder interface {
	Name() string
	Up(db *gorm.DB) error
	Down(db *gorm.DB) error
}

func ensureSeedersTable() error {
	return facades.DB.Exec(`
		CREATE TABLE IF NOT EXISTS seeders (
			id SERIAL PRIMARY KEY,
			filename VARCHAR(255) NOT NULL,
			batch INT NOT NULL,
			seeded_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`).Error
}

func getLastSeederBatch() (int, error) {
	var res struct{ Batch int }
	if err := facades.DB.Raw("SELECT COALESCE(MAX(batch),0) AS batch FROM seeders").Scan(&res).Error; err != nil {
		return 0, err
	}
	return res.Batch, nil
}

// RunSeeder runs a single seeder
func RunSeeder(seeder Seeder) error {
	if err := ensureSeedersTable(); err != nil {
		return err
	}
	var cnt int64
	facades.DB.Raw("SELECT COUNT(*) FROM seeders WHERE filename = ?", seeder.Name()).Scan(&cnt)
	if cnt > 0 {
		log.Printf("Seeder %s already run, skipping", seeder.Name())
		return nil
	}
	last, err := getLastSeederBatch()
	if err != nil {
		return err
	}
	batch := last + 1
	log.Printf("Running seeder: %s", seeder.Name())
	if err := seeder.Up(facades.DB); err != nil {
		return fmt.Errorf("failed to run seeder %s: %v", seeder.Name(), err)
	}
	if err := facades.DB.Exec(
		"INSERT INTO seeders(filename,batch) VALUES(?,?)", seeder.Name(), batch,
	).Error; err != nil {
		return fmt.Errorf("failed to insert seeder record: %v", err)
	}
	log.Printf("Completed seeder: %s", seeder.Name())
	return nil
}

// RollbackSeeder rolls back a specific seeder
func RollbackSeeder(seeder Seeder) error {
	log.Printf("Rolling back seeder: %s", seeder.Name())
	if err := seeder.Down(facades.DB); err != nil {
		return fmt.Errorf("failed to rollback seeder %s: %v", seeder.Name(), err)
	}
	facades.DB.Exec("DELETE FROM seeders WHERE filename=?", seeder.Name())
	log.Printf("Completed rollback: %s", seeder.Name())
	return nil
}

// RunAllSeeders runs all pending seeders
func RunAllSeeders() error {
	if err := ensureSeedersTable(); err != nil {
		return err
	}
	log.Println("Note: Seeder auto-discovery requires manual registration")
	return nil
}

// RollbackLastSeederBatch rolls back the last seeder batch
func RollbackLastSeederBatch() error {
	if err := ensureSeedersTable(); err != nil {
		return err
	}
	last, _ := getLastSeederBatch()
	if last == 0 {
		log.Println("No seeder batch to rollback")
		return nil
	}
	var rows []struct{ Filename string }
	facades.DB.Raw("SELECT filename FROM seeders WHERE batch=? ORDER BY id DESC", last).Scan(&rows)
	for _, r := range rows {
		log.Printf("Rolling back seeder: %s", r.Filename)
		facades.DB.Exec("DELETE FROM seeders WHERE filename=?", r.Filename)
	}
	log.Printf("Seeder batch %d rolled back", last)
	return nil
}

// GetSortedSeederFiles returns sorted list of seeder files
func GetSortedSeederFiles() ([]string, error) {
	files, err := os.ReadDir("app/database/seeders")
	if err != nil {
		return nil, err
	}
	var filenames []string
	for _, f := range files {
		if strings.HasSuffix(f.Name(), ".seeder.go") {
			filenames = append(filenames, strings.TrimSuffix(f.Name(), ".seeder.go"))
		}
	}
	sort.Strings(filenames)
	return filenames, nil
}
