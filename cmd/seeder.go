package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"boilerplate-go-rest/app/database"

	"github.com/urfave/cli/v2"
)

var MakeSeederCommand = &cli.Command{
	Name:  "make:seeder",
	Usage: "Generate a new seeder template file",
	Flags: []cli.Flag{&cli.StringFlag{Name: "name", Required: true}},
	Action: func(c *cli.Context) error {
		return CreateSeeder(c.String("name"))
	},
}

var DBSeedCommand = &cli.Command{
	Name:  "db:seed",
	Usage: "Run all pending seeders",
	Action: func(c *cli.Context) error {
		fmt.Println("Running all seeders")
		return database.RunAllSeeders()
	},
}

var RollbackSeederCommand = &cli.Command{
	Name:  "rollback:seeder",
	Usage: "Rollback the last seeder batch",
	Action: func(c *cli.Context) error {
		fmt.Println("Rolling back last seeder batch")
		return database.RollbackLastSeederBatch()
	},
}

// CreateSeeder generates a seeder file with template
func CreateSeeder(name string) error {
	timestamp := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("%s_%s.seeder.go", timestamp, toSnakeCase(name))
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	path := fmt.Sprintf("%s/app/database/seeders/%s", dir, filename)
	className := toPascalCase(name)
	content := fmt.Sprintf(seederTemplate, className, className, timestamp, className, className, className, className)
	return os.WriteFile(path, []byte(content), 0644)
}

func toSnakeCase(s string) string {
	var result []rune
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}
	return strings.ToLower(string(result))
}

func toPascalCase(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == ' ' || r == '-'
	})
	for i := range parts {
		if len(parts[i]) > 0 {
			parts[i] = strings.ToUpper(string(parts[i][0])) + strings.ToLower(parts[i][1:])
		}
	}
	return strings.Join(parts, "")
}

const seederTemplate = `package seeders

import (
	"log"

	"gorm.io/gorm"
)

type %sSeeder struct{}

func (s *%sSeeder) Name() string {
	return "%s"
}

func (s *%sSeeder) Up(db *gorm.DB) error {
	log.Println("Running seeder: %s")
	// Add your seed data here
	return nil
}

func (s *%sSeeder) Down(db *gorm.DB) error {
	log.Println("Rolling back seeder: %s")
	// Add your rollback logic here
	return nil
}
`
