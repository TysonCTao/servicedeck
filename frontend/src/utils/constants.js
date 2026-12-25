import { t } from "../i18n";

export const NAVIGATE_VIEW_EVENT = "servicedeck:navigate-view";

export const NAV_ITEMS = [
  { key: "virtualmachines", get label() { return t("nav.servers"); }, icon: "server" },
  { key: "environments", get label() { return t("nav.environments"); }, icon: "environment" },
  { key: "logs", get label() { return t("nav.logs"); }, icon: "log" },
  { key: "settings", get label() { return t("nav.settings"); }, icon: "gear" },
];

export const ENVIRONMENT_TYPES = [
  { key: "git", label: "Git", icon: "git" },
  { key: "node", label: "Node.js", icon: "node" },
  { key: "nvm", label: "NVM", icon: "nvm" },
  { key: "python", label: "Python", icon: "python" },
  { key: "java", label: "Java", icon: "java" },
  { key: "go", label: "Go", icon: "go" },
  { key: "rust", label: "Rust", icon: "rust" },
  { key: "dotnet", label: ".NET", icon: "dotnet" },
  { key: "ruby", label: "Ruby", icon: "ruby" },
  { key: "php", label: "PHP", icon: "php" },
  { key: "deno", label: "Deno", icon: "deno" },
  { key: "bun", label: "Bun", icon: "bun" },
  { key: "kotlin", label: "Kotlin", icon: "kotlin" },
  { key: "scala", label: "Scala", icon: "scala" },
  { key: "cpp", label: "C/C++", icon: "cpp" },
  { key: "r", label: "R", icon: "r" },
  { key: "dart", label: "Dart", icon: "dart" },
  { key: "lua", label: "Lua", icon: "lua" },
  { key: "perl", label: "Perl", icon: "perl" },
  { key: "elixir", label: "Elixir", icon: "elixir" },
  { key: "maven", label: "Maven", icon: "maven" },
  { key: "gradle", label: "Gradle", icon: "gradle" },
  { key: "agent", label: "Agent", icon: "agent" },
  { key: "other", get label() { return t("environment.type.other"); }, icon: "program" },
];

export const SERVICE_TEMPLATE_GROUPS = [
  { key: "database", get label() { return t("services.group.database"); } },
  { key: "middleware", get label() { return t("services.group.middleware"); } },
  { key: "ai", get label() { return t("services.group.ai"); } },
];

// The array order is also the popularity order inside each group.
export const SERVICE_TEMPLATES = [
  { key: "mysql", label: "MySQL", icon: "mysql", category: "database", enabled: true },
  { key: "postgresql", label: "PostgreSQL", icon: "postgresql", category: "database", enabled: true },
  { key: "oracle", label: "Oracle Database", icon: "oracle", category: "database", enabled: true },
  { key: "sqlserver", label: "SQL Server", icon: "sqlserver", category: "database", enabled: true },
  { key: "mongodb", label: "MongoDB", icon: "mongodb", category: "database", enabled: true },
  { key: "redis", label: "Redis", icon: "redis", category: "database", enabled: true },
  { key: "mariadb", label: "MariaDB", icon: "mariadb", category: "database", enabled: true },
  { key: "elastic", label: "Elasticsearch", icon: "elastic", category: "database", enabled: true },
  { key: "clickhouse", label: "ClickHouse", icon: "clickhouse", category: "database", enabled: true },
  { key: "memcached", label: "Memcached", icon: "memcached", category: "database", enabled: true },
  { key: "tidb", label: "TiDB", icon: "tidb", category: "database", enabled: true },
  { key: "cassandra", label: "Cassandra", icon: "cassandra", category: "database", enabled: true },
  { key: "neo4j", label: "Neo4j", icon: "neo4j", category: "database", enabled: true },
  { key: "influxdb", label: "InfluxDB", icon: "influxdb", category: "database", enabled: true },
  { key: "hbase", label: "HBase", icon: "hbase", category: "database", enabled: true },
  { key: "opensearch", label: "OpenSearch", icon: "opensearch", category: "database", enabled: true },
  { key: "solr", label: "Apache Solr", icon: "solr", category: "database", enabled: true },

  { key: "nginx", label: "Nginx", icon: "nginx", category: "middleware", enabled: true },
  { key: "tomcat", label: "Tomcat", icon: "tomcat", category: "middleware", enabled: true },
  { key: "kafka", label: "Kafka", icon: "kafka", category: "middleware", enabled: true },
  { key: "rabbitmq", label: "RabbitMQ", icon: "rabbitmq", category: "middleware", enabled: true },
  { key: "zookeeper", label: "ZooKeeper", icon: "zookeeper", category: "middleware", enabled: true },
  { key: "apache", label: "Apache HTTP Server", icon: "apache", category: "middleware", enabled: true },
  { key: "nacos", label: "Nacos", icon: "nacos", category: "middleware", enabled: true },
  { key: "docker", label: "Docker", icon: "docker", category: "middleware", enabled: true },
  { key: "haproxy", label: "HAProxy", icon: "haproxy", category: "middleware", enabled: true },
  { key: "traefik", label: "Traefik", icon: "traefik", category: "middleware", enabled: true },
  { key: "consul", label: "Consul", icon: "consul", category: "middleware", enabled: true },
  { key: "etcd", label: "etcd", icon: "etcd", category: "middleware", enabled: true },
  { key: "rocketmq", label: "RocketMQ NameServer", icon: "rocketmq", category: "middleware", enabled: true },
  { key: "rocketmq-broker", label: "RocketMQ Broker", icon: "rocketmq", category: "middleware", enabled: true },
  { key: "activemq", label: "ActiveMQ", icon: "activemq", category: "middleware", enabled: true },
  { key: "pulsar", label: "Apache Pulsar", icon: "pulsar", category: "middleware", enabled: true },
  { key: "nats", label: "NATS", icon: "nats", category: "middleware", enabled: true },
  { key: "openresty", label: "OpenResty", icon: "openresty", category: "middleware", enabled: true },
  { key: "caddy", label: "Caddy", icon: "caddy", category: "middleware", enabled: true },
  { key: "kong", label: "Kong", icon: "kong", category: "middleware", enabled: true },
  { key: "apisix", label: "APISIX", icon: "apisix", category: "middleware", enabled: true },
  { key: "jetty", label: "Jetty", icon: "jetty", category: "middleware", enabled: true },
  { key: "wildfly", label: "WildFly", icon: "wildfly", category: "middleware", enabled: true },
  { key: "weblogic", label: "WebLogic", icon: "weblogic", category: "middleware", enabled: true },
  { key: "websphere", label: "WebSphere", icon: "websphere", category: "middleware", enabled: true },
  { key: "minio", label: "MinIO", icon: "minio", category: "middleware", enabled: true },
  { key: "ollama", label: "Ollama", icon: "ollama", category: "ai", enabled: true },
  { key: "generic", get label() { return t("services.template.generic"); }, icon: "program", category: "middleware", enabled: true },
];

const SERVICE_TEMPLATE_BY_KEY = new Map(SERVICE_TEMPLATES.map((item) => [item.key, item]));
const SERVICE_TEMPLATE_ORDER = new Map(SERVICE_TEMPLATES.map((item, index) => [item.key, index]));

export function getServiceTemplateGroupKey(type) {
  return SERVICE_TEMPLATE_BY_KEY.get(type)?.category || "middleware";
}

export function getServiceTemplateOrder(type) {
  return SERVICE_TEMPLATE_ORDER.has(type) ? SERVICE_TEMPLATE_ORDER.get(type) : Number.MAX_SAFE_INTEGER;
}

export function groupServiceTemplates(items) {
  const groups = SERVICE_TEMPLATE_GROUPS.map((group) => ({ ...group, items: [] }));
  const groupMap = new Map(groups.map((group) => [group.key, group]));

  for (const item of items) {
    const type = item.type ?? item.key;
    const groupKey = getServiceTemplateGroupKey(type);
    const target = groupMap.get(groupKey) || groupMap.get("middleware");
    target.items.push(item);
  }

  for (const group of groups) {
    group.items.sort((left, right) => {
      const leftType = left.type ?? left.key;
      const rightType = right.type ?? right.key;
      return getServiceTemplateOrder(leftType) - getServiceTemplateOrder(rightType);
    });
  }

  return groups;
}

const ICON_LABEL_OVERRIDES = {
  rocketmq: "RocketMQ",
};

export const SERVICE_ICON_OPTIONS = (() => {
  const seen = new Set();
  const options = [];
  for (const item of SERVICE_TEMPLATES) {
    if (!item.icon || seen.has(item.icon)) continue;
    seen.add(item.icon);
    options.push({ key: item.icon, label: ICON_LABEL_OVERRIDES[item.icon] || item.label });
  }
  if (!seen.has("service")) options.push({ key: "service", get label() { return t("services.icon.default"); } });
  return options;
})();

export const LOG_REFRESH_INTERVAL_MS = 2000;
export const METRICS_REFRESH_INTERVAL_MS = 5000;
