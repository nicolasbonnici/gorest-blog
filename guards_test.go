package blog

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/nicolasbonnici/gorest/databasetest"
	gorestplugin "github.com/nicolasbonnici/gorest/plugin"
	"github.com/nicolasbonnici/gorest/pluginloader"
)

// The loader refuses unguarded write routes from v0.8.0; mounting through it
// in strict mode proves every mutation, the importer included, carries an
// RBAC guard. Before v0.8 the importer was anonymous whenever auth was off.
func TestWriteRoutesPassTheLoaderCheck(t *testing.T) {
	prev := pluginloader.StrictWriteGuards
	pluginloader.StrictWriteGuards = true
	t.Cleanup(func() { pluginloader.StrictWriteGuards = prev })

	p := NewPlugin().(*BlogPlugin)
	if err := p.Initialize(map[string]any{"database": &databasetest.Fake{}, "enable_importer": true}); err != nil {
		t.Fatal(err)
	}
	registry := gorestplugin.NewPluginRegistry()
	registry.Register(p)
	app := fiber.New()

	if err := pluginloader.SetupPluginEndpoints(registry, app, app); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/posts", "/api/import/devto"} {
		resp, err := app.Test(httptest.NewRequest(fiber.MethodPost, path, nil))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != fiber.StatusUnauthorized {
			t.Errorf("anonymous POST %s = %d, want 401", path, resp.StatusCode)
		}
	}
}
