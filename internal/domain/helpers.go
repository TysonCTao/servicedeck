package domain

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"time"
)

func NormalizeType(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "elasticsearch":
		return "elastic"
	case "postgres", "psql", "postgresql":
		return "postgresql"
	case "mssql", "sql-server", "sql server", "sqlserver":
		return "sqlserver"
	case "mongo":
		return "mongodb"
	case "rocket-mq":
		return "rocketmq"
	case "active-mq":
		return "activemq"
	case "httpd", "apache2", "apache24", "apache-http-server":
		return "apache"
	case "zoo-keeper":
		return "zookeeper"
	case "open-resty":
		return "openresty"
	default:
		return value
	}
}

func DetectServiceType(target string) string {
	target = strings.ToLower(strings.TrimSpace(target))
	switch {
	case strings.Contains(target, "openresty"):
		return "openresty"
	case strings.Contains(target, "nginx"):
		return "nginx"
	case strings.Contains(target, "mariadb"):
		return "mariadb"
	case strings.Contains(target, "mysql"):
		return "mysql"
	case strings.Contains(target, "postgres"):
		return "postgresql"
	case strings.Contains(target, "mssql"), strings.Contains(target, "sql server"), strings.Contains(target, "sqlservr"):
		return "sqlserver"
	case strings.Contains(target, "oracleservice"), strings.Contains(target, "oracle database"), strings.Contains(target, "oracleinstance"):
		return "oracle"
	case strings.Contains(target, "ollama"):
		return TypeOllama
	case strings.Contains(target, "clickhouse"):
		return "clickhouse"
	case strings.Contains(target, "tidb"):
		return "tidb"
	case strings.Contains(target, "memcached"):
		return "memcached"
	case strings.Contains(target, "cassandra"):
		return "cassandra"
	case strings.Contains(target, "hbase"):
		return "hbase"
	case strings.Contains(target, "neo4j"):
		return "neo4j"
	case strings.Contains(target, "influx"):
		return "influxdb"
	case strings.Contains(target, "opensearch"):
		return "opensearch"
	case strings.Contains(target, "elastic"):
		return "elastic"
	case strings.Contains(target, "solr"):
		return "solr"
	case strings.Contains(target, "rocketmq") && strings.Contains(target, "broker"):
		return "rocketmq-broker"
	case strings.Contains(target, "rocketmq"):
		return "rocketmq"
	case strings.Contains(target, "activemq"):
		return "activemq"
	case strings.Contains(target, "pulsar"):
		return "pulsar"
	case strings.Contains(target, "nats"):
		return "nats"
	case strings.Contains(target, "zookeeper"):
		return "zookeeper"
	case strings.Contains(target, "etcd"):
		return "etcd"
	case strings.Contains(target, "consul"):
		return "consul"
	case strings.Contains(target, "nacos"):
		return "nacos"
	case strings.Contains(target, "traefik"):
		return "traefik"
	case strings.Contains(target, "haproxy"):
		return "haproxy"
	case strings.Contains(target, "kong"):
		return "kong"
	case strings.Contains(target, "apisix"):
		return "apisix"
	case strings.Contains(target, "caddy"):
		return "caddy"
	case strings.Contains(target, "tomcat"):
		return "tomcat"
	case strings.Contains(target, "jetty"):
		return "jetty"
	case strings.Contains(target, "wildfly"), strings.Contains(target, "jboss"):
		return "wildfly"
	case strings.Contains(target, "weblogic"):
		return "weblogic"
	case strings.Contains(target, "websphere"):
		return "websphere"
	case strings.Contains(target, "minio"):
		return "minio"
	case strings.Contains(target, "redis"):
		return "redis"
	case strings.Contains(target, "mongo"):
		return "mongodb"
	case strings.Contains(target, "rabbitmq"):
		return "rabbitmq"
	case strings.Contains(target, "kafka"):
		return "kafka"
	case strings.Contains(target, "apache"), strings.Contains(target, "httpd"):
		return "apache"
	case strings.Contains(target, "docker"):
		return "docker"
	default:
		return "generic"
	}
}

func CleanPorts(ports []string) []string {
	if len(ports) == 0 {
		return nil
	}

	cleaned := make([]string, 0, len(ports))
	seen := make(map[string]struct{}, len(ports))
	for _, part := range ports {
		value := strings.TrimSpace(part)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		cleaned = append(cleaned, value)
	}
	return cleaned
}

func DefaultPortsForType(serviceType string) []string {
	switch NormalizeType(serviceType) {
	case "nginx", "openresty", "apache", "caddy":
		return []string{"80", "443"}
	case TypeOllama:
		return []string{"11434"}
	case "mysql", "mariadb":
		return []string{"3306"}
	case "postgresql":
		return []string{"5432"}
	case "sqlserver":
		return []string{"1433"}
	case "oracle":
		return []string{"1521"}
	case "clickhouse":
		return []string{"8123", "9000"}
	case "tidb":
		return []string{"4000", "10080"}
	case "redis":
		return []string{"6379"}
	case "memcached":
		return []string{"11211"}
	case "mongodb":
		return []string{"27017"}
	case "cassandra":
		return []string{"9042"}
	case "hbase":
		return []string{"16010", "2181"}
	case "neo4j":
		return []string{"7474", "7687"}
	case "influxdb":
		return []string{"8086"}
	case "rabbitmq":
		return []string{"5672", "15672"}
	case "elastic":
		return []string{"9200"}
	case "opensearch":
		return []string{"9200"}
	case "solr":
		return []string{"8983"}
	case "kafka":
		return []string{"9092"}
	case "rocketmq":
		return []string{"9876"}
	case "rocketmq-broker":
		return []string{"10911", "10909"}
	case "activemq":
		return []string{"61616", "8161"}
	case "pulsar":
		return []string{"6650", "8080"}
	case "nats":
		return []string{"4222", "8222"}
	case "zookeeper":
		return []string{"2181"}
	case "etcd":
		return []string{"2379", "2380"}
	case "consul":
		return []string{"8500", "8300"}
	case "nacos":
		return []string{"8848", "9848"}
	case "traefik":
		return []string{"80", "8080"}
	case "haproxy":
		return []string{"80", "8404"}
	case "kong":
		return []string{"8000", "8001", "8443"}
	case "apisix":
		return []string{"9080", "9180"}
	case "tomcat":
		return []string{"8080", "8005"}
	case "jetty":
		return []string{"8080"}
	case "wildfly":
		return []string{"8080", "9990"}
	case "weblogic":
		return []string{"7001"}
	case "websphere":
		return []string{"9080", "9060"}
	case "minio":
		return []string{"9000", "9001"}
	default:
		return nil
	}
}

// DefaultIconForType returns the real product icon key for a service type.
func DefaultIconForType(serviceType string) string {
	normalized := NormalizeType(serviceType)
	switch normalized {
	case "rocketmq-broker":
		return "rocketmq"
	case "generic":
		return "program"
	default:
		return normalized
	}
}

func NormalizeDefaults(input ManagedServiceDefaults) (ManagedServiceDefaults, error) {
	serviceType := NormalizeType(input.Type)
	if serviceType == "" {
		return ManagedServiceDefaults{}, errors.New("service type is required")
	}

	label := strings.TrimSpace(input.Label)
	if label == "" {
		label = strings.ToUpper(serviceType[:1]) + serviceType[1:]
	}

	icon := strings.TrimSpace(input.Icon)
	if icon == "" {
		icon = DefaultIconForType(serviceType)
	}

	defaults := ManagedServiceDefaults{
		Type:          serviceType,
		Label:         label,
		Version:       strings.TrimSpace(input.Version),
		Icon:          icon,
		Ports:         CleanPorts(input.Ports),
		Path:          strings.TrimSpace(input.Path),
		StartCommand:  strings.TrimSpace(input.StartCommand),
		StatusCommand: strings.TrimSpace(input.StatusCommand),
		StopCommand:   strings.TrimSpace(input.StopCommand),
		WorkingDir:    strings.TrimSpace(input.WorkingDir),
		Args:          strings.TrimSpace(input.Args),
		LogPath:       strings.TrimSpace(input.LogPath),
		IsService:     input.IsService,
		ServiceName:   strings.TrimSpace(input.ServiceName),
		Notes:         strings.TrimSpace(input.Notes),
		Enabled:       input.Enabled,
	}

	if runtime.GOOS == "windows" && serviceType == "docker" {
		defaults.StartCommand = DockerStartCommand()
		defaults.StatusCommand = DockerStatusCommand()
		defaults.StopCommand = DockerStopCommand()
	}
	if !defaults.IsService {
		defaults.ServiceName = ""
	}

	return defaults, nil
}

func EnforcePlatformDefaults(item ManagedService) ManagedService {
	if runtime.GOOS == "windows" && NormalizeType(item.Type) == "docker" {
		item.StartCommand = DockerStartCommand()
		item.StatusCommand = DockerStatusCommand()
		item.StopCommand = DockerStopCommand()
	}
	if !item.IsService {
		item.ServiceName = ""
	}
	return item
}

// IsRegisteredWindowsService reports whether the item is controlled through the
// Windows SCM instead of its start/stop commands.
func IsRegisteredWindowsService(item ManagedService) bool {
	return runtime.GOOS == "windows" && item.IsService && strings.TrimSpace(item.ServiceName) != ""
}

// UsesWindowsServiceControl reports whether lifecycle operations should be
// delegated to the Windows Service Control Manager. Docker Desktop is managed
// through Docker CLI commands even when it was discovered as a Windows service
// such as com.docker.service.
func UsesWindowsServiceControl(item ManagedService) bool {
	if NormalizeType(item.Type) == "docker" {
		return false
	}
	return IsRegisteredWindowsService(item)
}

func DefaultBasicSettings() BasicSettings {
	return BasicSettings{
		StatusRefreshDelaySeconds: 3,
		LaunchAtStartup:           false,
		LaunchCompactOnStartup:    false,
		AutoCheckUpdates:          false,
		Language:                  LanguageSystem,
	}
}

// NormalizeLanguage returns a supported language preference. Empty and unknown
// values fall back to LanguageSystem so a hand-edited state file cannot leave
// the interface in a language the backend cannot render.
func NormalizeLanguage(value string) string {
	value = strings.TrimSpace(value)
	switch value {
	case LanguageZhCN, LanguageEnUS:
		return value
	default:
		return LanguageSystem
	}
}

func NormalizeBasicSettings(input BasicSettings) BasicSettings {
	settings := DefaultBasicSettings()
	if input.StatusRefreshDelaySeconds > 0 {
		settings.StatusRefreshDelaySeconds = input.StatusRefreshDelaySeconds
	}
	if input.StatusRefreshDelaySeconds == 0 {
		settings.StatusRefreshDelaySeconds = 0
	}
	if settings.StatusRefreshDelaySeconds < 0 {
		settings.StatusRefreshDelaySeconds = 0
	}
	if settings.StatusRefreshDelaySeconds > 600 {
		settings.StatusRefreshDelaySeconds = 600
	}
	settings.LaunchAtStartup = input.LaunchAtStartup
	settings.LaunchCompactOnStartup = input.LaunchCompactOnStartup
	settings.AutoCheckUpdates = input.AutoCheckUpdates
	settings.Language = NormalizeLanguage(input.Language)
	return settings
}

func NormalizeCompactWindowBounds(bounds CompactWindowBounds) CompactWindowBounds {
	if bounds.Width == 0 {
		bounds.Width = CompactWidth
	}
	if bounds.Width < CompactMinWidth {
		bounds.Width = CompactMinWidth
	}
	if bounds.Width > CompactMaxWidth {
		bounds.Width = CompactMaxWidth
	}
	if bounds.Height < CompactMinHeight {
		bounds.Height = CompactHeight
	}
	return bounds
}

// CompactWindowHeightForCounts returns the compact window height needed to
// show every running service and environment card without an internal
// scrollbar. These measurements mirror CompactOverlay.css: 2px border, 8px top
// and 12px side/bottom card padding, a 48px header, a 32px target selector
// bar, three 16px gaps, 20px section headers with 8px gaps, 60px service
// cards with 8px gaps, 44px two-column environment cards with 8px gaps, and a
// 4px safety allowance. Empty service and environment states use their 48px
// and 44px placeholder heights.
func CompactWindowHeightForCounts(serviceCount, environmentGroupCount int) int {
	const (
		baseChromeHeight     = 2 + 20 + 48 + 32 + 16 + 16 + 16 + 4
		serviceRowHeight     = 60
		serviceRowGap        = 8
		emptyServiceHeight   = 48
		environmentRowHeight = 44
		environmentRowGap    = 8
		environmentColumns   = 2
		sectionHeaderHeight  = 20
		sectionContentGap    = 8
	)

	serviceListHeight := emptyServiceHeight
	if serviceCount > 0 {
		serviceListHeight = serviceCount*serviceRowHeight + (serviceCount-1)*serviceRowGap
	}

	environmentRows := (environmentGroupCount + environmentColumns - 1) / environmentColumns
	if environmentRows < 1 {
		environmentRows = 1
	}
	environmentHeight := environmentRows*environmentRowHeight + (environmentRows-1)*environmentRowGap

	height := baseChromeHeight +
		sectionHeaderHeight + sectionContentGap + serviceListHeight +
		sectionHeaderHeight + sectionContentGap + environmentHeight
	if height < CompactHeight {
		return CompactHeight
	}
	return height
}

func UniqueNonEmpty(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func FirstNonEmpty(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}

func Slugify(input string) string {
	replacer := strings.NewReplacer(" ", "-", "_", "-", "/", "-", `\\`, "-")
	value := strings.ToLower(strings.TrimSpace(replacer.Replace(input)))
	value = strings.Trim(value, "-")
	if value == "" {
		return fmt.Sprintf("service-%d", time.Now().UnixNano())
	}
	return value
}
