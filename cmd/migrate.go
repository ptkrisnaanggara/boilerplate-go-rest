package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"boilerplate-go-rest/app/database"

	"github.com/urfave/cli/v2"
)

var MigrationCommand = &cli.Command{
	Name:  "migrate",
	Usage: "Run a specific migration file",
	Flags: []cli.Flag{&cli.StringFlag{Name: "file", Required: true}},
	Action: func(c *cli.Context) error {
		name := c.String("file")
		fmt.Println("Running migration:", name)
		return database.RunMigration(name)
	},
}

var RollbackCommand = &cli.Command{
	Name:  "rollback",
	Usage: "Rollback a specific migration file",
	Flags: []cli.Flag{&cli.StringFlag{Name: "file", Required: true}},
	Action: func(c *cli.Context) error {
		name := c.String("file")
		fmt.Println("Rolling back migration:", name)
		return database.RollbackMigration(name)
	},
}

var MakeMigrationCommand = &cli.Command{
	Name:  "make:migration",
	Usage: "Generate a new migration template file",
	Action: func(c *cli.Context) error {
		if c.Args().Len() < 1 {
			return fmt.Errorf("migration name is required")
		}
		return CreateMigration(c.Args().First())
	},
}

var MigrateAllCommand = &cli.Command{
	Name:  "migrate:all",
	Usage: "Run all pending migration files",
	Action: func(c *cli.Context) error {
		fmt.Println("Running all migrations")
		return database.RunAllMigrations()
	},
}

var RollbackAllCommand = &cli.Command{
	Name:  "rollback:all",
	Usage: "Rollback all migration batches",
	Action: func(c *cli.Context) error {
		fmt.Println("Rolling back all migrations")
		return database.RunAllRollbacks()
	},
}

var RollbackBatchCommand = &cli.Command{
	Name:  "rollback:batch",
	Usage: "Rollback a specific migration batch",
	Flags: []cli.Flag{&cli.IntFlag{Name: "batch"}},
	Action: func(c *cli.Context) error {
		batch := c.Int("batch")
		if batch == 0 {
			fmt.Println("Rolling back last batch")
			return database.RollbackLastBatch()
		}
		fmt.Printf("Rolling back batch #%d\n", batch)
		return database.RollbackBatch(batch)
	},
}

var MigrateFreshCommand = &cli.Command{
	Name:  "migrate:fresh",
	Usage: "Reset the database and re-run all migrations",
	Action: func(c *cli.Context) error {
		fmt.Println("Resetting database: rolling back all migrations then re-running them")
		if err := database.RunAllRollbacks(); err != nil {
			return err
		}
		return database.RunAllMigrations()
	},
}

// CreateMigration generates a migration file with up/down templates
func CreateMigration(name string) error {
	timestamp := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("%s_%s.sql", timestamp, name)
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	path := fmt.Sprintf("%s/app/database/migrations/%s", dir, filename)
	up, down := getMigrationTemplate(name)
	content := fmt.Sprintf("%s\n%s\n%s\n%s", upMarker, up, downMarker, down)
	return os.WriteFile(path, []byte(content), 0644)
}

var (
	upMarker   = "-- +++ UP Migration"
	downMarker = "-- --- DOWN Migration"
)

func getMigrationTemplate(name string) (string, string) {
	if strings.HasPrefix(name, "create_") {
		table := strings.TrimPrefix(name, "create_")
		table = strings.TrimSuffix(table, "_table")
		up := fmt.Sprintf(`CREATE TABLE %s (
		id BIGSERIAL PRIMARY KEY,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		deleted_at TIMESTAMP NULL DEFAULT NULL
	);`, table)
		down := fmt.Sprintf("DROP TABLE IF EXISTS %s;", table)
		return up, down
	}
	if strings.HasPrefix(name, "alter_") {
		table := strings.TrimPrefix(name, "alter_")
		table = strings.TrimSuffix(table, "_table")
		up := fmt.Sprintf("-- ALTER TABLE %s\n-- ADD COLUMN column_name DATA_TYPE;\n", table)
		down := fmt.Sprintf("-- ALTER TABLE %s\n-- DROP COLUMN column_name;\n", table)
		return up, down
	}
	return "-- Write your UP SQL here", "-- Write your DOWN SQL here"
}
