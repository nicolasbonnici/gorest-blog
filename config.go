package blog

import "github.com/nicolasbonnici/gorest/database"

type Config struct {
	Database           database.Database `json:"-" yaml:"-"`
	PaginationLimit    int               `json:"pagination_limit" yaml:"pagination_limit"`
	MaxPaginationLimit int               `json:"max_pagination_limit" yaml:"max_pagination_limit"`
	EnableImporter     bool              `json:"enable_importer" yaml:"enable_importer"`
}

func DefaultConfig() Config {
	var c Config
	c.SetDefaults()
	return c
}

func (c *Config) SetDefaults() {
	*c = Config{
		PaginationLimit:    10,
		MaxPaginationLimit: 1000,
	}
}

func (c *Config) Validate() error {
	if c.PaginationLimit < 1 {
		c.PaginationLimit = 10
	}
	if c.MaxPaginationLimit < c.PaginationLimit {
		c.MaxPaginationLimit = c.PaginationLimit
	}
	return nil
}
