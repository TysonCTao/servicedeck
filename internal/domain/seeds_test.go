package domain

import "testing"

func TestSeedManagedServicesStartsEmpty(t *testing.T) {
	if got := SeedManagedServices(); len(got) != 0 {
		t.Fatalf("SeedManagedServices() returned %d services, want 0", len(got))
	}
}

func TestSeedDefaultsCoverage(t *testing.T) {
	defaults := SeedDefaults()
	if len(defaults) != 45 {
		t.Fatalf("seed defaults count = %d, want 45", len(defaults))
	}

	seen := make(map[string]struct{}, len(defaults))
	required := []string{
		"mysql", "mariadb", "postgresql", "sqlserver", "oracle", "clickhouse", "tidb",
		"mongodb", "redis", "memcached", "cassandra", "hbase", "neo4j", "influxdb",
		"elastic", "opensearch", "solr",
		"rabbitmq", "kafka", "rocketmq", "rocketmq-broker", "activemq", "pulsar", "nats",
		"zookeeper", "etcd", "consul", "nacos",
		"nginx", "openresty", "apache", "caddy", "traefik", "haproxy", "kong", "apisix",
		"tomcat", "jetty", "wildfly", "weblogic", "websphere",
		"minio", "docker", "ollama", "generic",
	}
	for _, item := range defaults {
		if _, exists := seen[item.Type]; exists {
			t.Errorf("duplicate default type %q", item.Type)
		}
		seen[item.Type] = struct{}{}
		if !item.Enabled {
			t.Errorf("default %q is disabled", item.Type)
		}
		if item.Label == "" || item.Icon == "" {
			t.Errorf("default %q is missing label or icon", item.Type)
		}
	}
	for _, serviceType := range required {
		if _, ok := seen[serviceType]; !ok {
			t.Errorf("missing default template %q", serviceType)
		}
	}
}

func TestNewServiceTypeDefaults(t *testing.T) {
	if got := NormalizeType("postgres"); got != "postgresql" {
		t.Fatalf("NormalizeType(postgres) = %q", got)
	}
	if got := DefaultIconForType("postgresql"); got != "postgresql" {
		t.Fatalf("DefaultIconForType(postgresql) = %q", got)
	}
	if got := DefaultIconForType("rocketmq-broker"); got != "rocketmq" {
		t.Fatalf("DefaultIconForType(rocketmq-broker) = %q", got)
	}
	if got := DefaultIconForType("generic"); got != "program" {
		t.Fatalf("DefaultIconForType(generic) = %q", got)
	}
	if got := DefaultPortsForType("postgresql"); len(got) != 1 || got[0] != "5432" {
		t.Fatalf("DefaultPortsForType(postgresql) = %#v", got)
	}
	if got := DefaultPortsForType("ollama"); len(got) != 1 || got[0] != "11434" {
		t.Fatalf("DefaultPortsForType(ollama) = %#v", got)
	}
	if got := DetectServiceType("PostgreSQL 16 Server"); got != "postgresql" {
		t.Fatalf("DetectServiceType(PostgreSQL) = %q", got)
	}
	if got := DetectServiceType("Apache RocketMQ Broker"); got != "rocketmq-broker" {
		t.Fatalf("DetectServiceType(RocketMQ Broker) = %q", got)
	}
}
