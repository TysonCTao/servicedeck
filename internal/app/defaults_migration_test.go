package app

import (
	"path/filepath"
	"testing"
	"time"

	"servicedeck/internal/domain"
)

func TestMergeMissingDefaultsUpgradesLegacyTemplates(t *testing.T) {
	app := &App{
		dataFile:        filepath.Join(t.TempDir(), "service-state.json"),
		clock:           time.Now,
		managedServices: make(map[string]domain.ManagedService),
		defaults: map[string]domain.ManagedServiceDefaults{
			"mysql":      {Type: "mysql", Label: "MySQL", Icon: "database", Enabled: false},
			"postgresql": {Type: "postgresql", Label: "PostgreSQL", Icon: "database", Enabled: true},
			"elastic":    {Type: "elastic", Label: "ElasticSearch", Icon: "elastic", Enabled: true},
			"generic":    {Type: "generic", Label: "通用程序", Icon: "service", Enabled: true},
		},
		basicSettings: domain.DefaultBasicSettings(),
		themeSettings: domain.DefaultThemeSettings(),
	}

	app.mergeMissingDefaults(domain.SeedDefaults())

	if mysql := app.defaults["mysql"]; !mysql.Enabled || mysql.Icon != "mysql" {
		t.Fatalf("mysql was not upgraded: %+v", mysql)
	}
	if postgresql := app.defaults["postgresql"]; postgresql.Icon != "postgresql" {
		t.Fatalf("postgresql icon was not upgraded: %+v", postgresql)
	}
	if elastic := app.defaults["elastic"]; elastic.Label != "Elasticsearch" {
		t.Fatalf("elastic label was not upgraded: %+v", elastic)
	}
	if generic := app.defaults["generic"]; generic.Label != "通用服务" || generic.Icon != "program" {
		t.Fatalf("generic template was not upgraded: %+v", generic)
	}
	if _, ok := app.defaults["nacos"]; !ok {
		t.Fatalf("missing new template nacos")
	}
}
