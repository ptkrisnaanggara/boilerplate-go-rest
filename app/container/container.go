package container

import (
	"boilerplate-go-rest/app/services"
	"boilerplate-go-rest/config"
	"boilerplate-go-rest/facades"

	"gorm.io/gorm"
)

// Container holds all application dependencies (DI container)
type Container struct {
	Config     *config.Config
	DB         *gorm.DB
	JWTService *services.JWTService
}

// New creates a new dependency injection container
func New(cfg *config.Config) *Container {
	return &Container{
		Config:     cfg,
		DB:         facades.DB,
		JWTService: services.NewJWTService(cfg.JWT),
	}
}

// GetDB returns the database instance
func (c *Container) GetDB() *gorm.DB {
	return c.DB
}

// GetConfig returns the config
func (c *Container) GetConfig() *config.Config {
	return c.Config
}

// GetJWTService returns the JWT service
func (c *Container) GetJWTService() *services.JWTService {
	return c.JWTService
}
