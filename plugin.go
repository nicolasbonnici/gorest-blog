package blog

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nicolasbonnici/gorest/database"
	"github.com/nicolasbonnici/gorest/plugin"

	ai "github.com/nicolasbonnici/gorest-ai"
	taxonomy "github.com/nicolasbonnici/gorest-taxonomy"

	"github.com/nicolasbonnici/gorest-blog/dtos"
	"github.com/nicolasbonnici/gorest-blog/hooks"
	"github.com/nicolasbonnici/gorest-blog/migrations"
	"github.com/nicolasbonnici/gorest-blog/models"
)

const modulePath = "github.com/nicolasbonnici/gorest-blog"

var (
	_ plugin.Plugin            = (*BlogPlugin)(nil)
	_ plugin.EndpointSetup     = (*BlogPlugin)(nil)
	_ plugin.ManifestProvider  = (*BlogPlugin)(nil)
	_ plugin.MigrationProvider = (*BlogPlugin)(nil)
	_ plugin.OpenAPIProvider   = (*BlogPlugin)(nil)
)

type BlogPlugin struct {
	config          Config
	db              database.Database
	authMiddleware  fiber.Handler
	postHooks       *hooks.PostHooks
	taxonomyService *taxonomy.TaxonomyService
}

func NewPlugin() plugin.Plugin {
	return &BlogPlugin{}
}

func (p *BlogPlugin) Name() string {
	return "blog"
}

func (p *BlogPlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Version:      plugin.ModuleVersion(modulePath),
		GoREST:       ">=0.8.0 <0.9.0",
		Dependencies: []string{"translatable", "metrics", "taxonomy"},
		WriteRoutes: []plugin.Route{
			{Method: fiber.MethodPost, Path: "/posts"},
			{Method: fiber.MethodPut, Path: "/posts/:id"},
			{Method: fiber.MethodDelete, Path: "/posts/:id"},
			{Method: fiber.MethodPost, Path: "/api/import/:engine"},
		},
	}
}

func (p *BlogPlugin) Initialize(raw map[string]any) error {
	cfg, env, err := plugin.DecodeConfig[Config](raw)
	if err != nil {
		return err
	}
	cfg.Database = env.DB
	p.config, p.db = *cfg, env.DB
	p.authMiddleware = env.AuthMiddleware()

	if provider, ok := env.Deps["taxonomy"].(taxonomy.ServiceProvider); ok {
		p.taxonomyService = provider.GetService()
	}
	return nil
}

func (p *BlogPlugin) SetupEndpoints(router fiber.Router) error {
	if p.db == nil {
		return nil
	}

	p.postHooks = RegisterRoutes(router, p.db, &p.config, p.authMiddleware)
	if p.taxonomyService != nil {
		p.postHooks.SetTaxonomyService(p.taxonomyService)
	}
	return nil
}

func (p *BlogPlugin) SetAutoTranslator(at *ai.AutoTranslator) {
	if p.postHooks != nil {
		p.postHooks.SetAutoTranslator(at)
	}
}

func (p *BlogPlugin) MigrationSource() any {
	return migrations.GetMigrations()
}

func (p *BlogPlugin) MigrationDependencies() []string {
	return []string{"translatable", "metrics"}
}

func (p *BlogPlugin) GetOpenAPIResources() []plugin.OpenAPIResource {
	return []plugin.OpenAPIResource{{
		Name:          "post",
		PluralName:    "posts",
		BasePath:      "/posts",
		Tags:          []string{"Blog"},
		ResponseModel: models.Post{},
		CreateModel:   dtos.PostCreateDTO{},
		UpdateModel:   dtos.PostUpdateDTO{},
		Description:   "Blog post management",
		ListQueryParams: []plugin.QueryParam{
			{
				Name:        "search",
				Description: "Filter posts by title (case-insensitive partial match across all locales)",
				Type:        "string",
			},
		},
	}}
}
