package domain

import (
	"fmt"
	"runtime"
)

const (
	dockerDesktopPath = `C:\Program Files\Docker\Docker\Docker Desktop.exe`
	dockerDesktopDir  = `C:\Program Files\Docker\Docker`
)

func NginxStatusCommand() string {
	return `tasklist /FI "IMAGENAME eq nginx.exe" | findstr /I "nginx.exe"`
}

func genericProgramStatusCommand() string {
	return `tasklist /FI "IMAGENAME eq your-app.exe" | findstr /I "your-app.exe"`
}

func DockerStartCommand() string {
	if runtime.GOOS == "windows" {
		return `powershell -Command "Start-Process 'Docker Desktop.exe'"`
	}
	if runtime.GOOS == "darwin" {
		return "open -a Docker"
	}
	return `systemctl --user start docker-desktop 2>/dev/null || sudo -n systemctl start docker`
}

func DockerStatusCommand() string {
	if runtime.GOOS == "windows" {
		return `docker info >nul 2>&1 && echo RUNNING || (tasklist /FI "IMAGENAME eq Docker Desktop.exe" 2>nul | findstr /I "Docker Desktop.exe" >nul && echo STARTING || echo NOT RUNNING)`
	}
	if runtime.GOOS == "darwin" {
		// The probe has to print the markers the detector understands; docker
		// info alone prints a report that would read as an unknown state.
		return `docker info >/dev/null 2>&1 && echo RUNNING || (pgrep -xq Docker && echo STARTING || echo "NOT RUNNING")`
	}
	return `docker info >/dev/null 2>&1 && echo RUNNING || echo "NOT RUNNING"`
}

func DockerStopCommand() string {
	if runtime.GOOS == "windows" {
		return "DockerCli.exe -Shutdown\r\ntimeout /t 3 >nul\r\n\r\ntaskkill /F /IM \"Docker Desktop.exe\" >nul 2>&1\r\ntaskkill /F /IM \"com.docker.backend.exe\" >nul 2>&1\r\ntaskkill /F /IM \"com.docker.build.exe\" >nul 2>&1\r\ntaskkill /F /IM \"com.docker.extensions.exe\" >nul 2>&1\r\ntaskkill /F /IM \"vpnkit.exe\" >nul 2>&1"
	}
	if runtime.GOOS == "darwin" {
		return `osascript -e 'quit app "Docker"'`
	}
	return `systemctl --user stop docker-desktop 2>/dev/null || sudo -n systemctl stop docker`
}

func dockerContainerStatusCommand(container string) string {
	return fmt.Sprintf(`docker inspect -f "{{.State.Running}}" %s | findstr /I true >nul && echo RUNNING || echo NOT RUNNING`, container)
}

func dockerContainerDefault(serviceType, label, icon string, ports []string, container, notes string) ManagedServiceDefaults {
	return ManagedServiceDefaults{
		Type:          serviceType,
		Label:         label,
		Icon:          icon,
		Ports:         ports,
		Path:          dockerDesktopPath,
		StartCommand:  fmt.Sprintf("docker start %s", container),
		StatusCommand: dockerContainerStatusCommand(container),
		StopCommand:   fmt.Sprintf("docker stop %s", container),
		WorkingDir:    dockerDesktopDir,
		Notes:         notes + "；默认按 Docker 容器 " + container + " 演示，请按实际容器名或本机部署方式调整。",
		Enabled:       true,
	}
}

// SeedManagedServices intentionally returns no services. A fresh installation
// starts empty; the user adds services manually or scans local services.
func SeedManagedServices() []ManagedService {
	return nil
}

func SeedDefaults() []ManagedServiceDefaults {
	defaults := []ManagedServiceDefaults{
		{
			Type:          "nginx",
			Label:         "Nginx",
			Icon:          "nginx",
			Ports:         []string{"80", "443"},
			Path:          `C:\nginx\nginx.exe`,
			StartCommand:  "nginx.exe",
			StatusCommand: NginxStatusCommand(),
			StopCommand:   "nginx -s stop",
			WorkingDir:    `C:\nginx`,
			LogPath:       `C:\nginx\logs\error.log`,
			Notes:         "Reverse proxy and static file server template.",
			Enabled:       true,
		},
		{
			Type:          "mysql",
			Label:         "MySQL",
			Icon:          "mysql",
			Ports:         []string{"3306"},
			Path:          `C:\Program Files\MySQL\bin\mysqld.exe`,
			StartCommand:  "mysqld.exe --console",
			StatusCommand: "mysqladmin ping",
			StopCommand:   "mysqladmin shutdown",
			WorkingDir:    `C:\Program Files\MySQL`,
			Notes:         "Relational database template.",
			Enabled:       true,
		},
		{
			Type:          "mariadb",
			Label:         "MariaDB",
			Icon:          "mariadb",
			Ports:         []string{"3306"},
			Path:          `C:\Program Files\MariaDB 11.4\bin\mariadbd.exe`,
			StartCommand:  "mariadbd.exe --console",
			StatusCommand: "mysqladmin ping -h 127.0.0.1 -P 3306",
			StopCommand:   "mysqladmin shutdown",
			WorkingDir:    `C:\Program Files\MariaDB 11.4`,
			Notes:         "MySQL 兼容的关系型数据库模板。",
			Enabled:       true,
		},
		{
			Type:          "postgresql",
			Label:         "PostgreSQL",
			Icon:          "postgresql",
			Ports:         []string{"5432"},
			Path:          `C:\Program Files\PostgreSQL\16\bin\postgres.exe`,
			StartCommand:  `postgres.exe -D "C:\Program Files\PostgreSQL\16\data"`,
			StatusCommand: "pg_isready -h 127.0.0.1 -p 5432",
			StopCommand:   `pg_ctl stop -D "C:\Program Files\PostgreSQL\16\data"`,
			WorkingDir:    `C:\Program Files\PostgreSQL\16`,
			Notes:         "关系型数据库模板，需按实际版本和 data 目录调整。",
			Enabled:       true,
		},
		{
			Type:          "sqlserver",
			Label:         "SQL Server",
			Icon:          "sqlserver",
			Ports:         []string{"1433"},
			Path:          `C:\Program Files\Microsoft SQL Server\MSSQL16.MSSQLSERVER\MSSQL\Binn\sqlservr.exe`,
			StartCommand:  "net start MSSQLSERVER",
			StatusCommand: `sc query MSSQLSERVER | findstr /I RUNNING`,
			StopCommand:   "net stop MSSQLSERVER",
			WorkingDir:    `C:\Program Files\Microsoft SQL Server\MSSQL16.MSSQLSERVER\MSSQL`,
			Notes:         "示例服务名为 MSSQLSERVER；请按本机实例名和安装版本调整。",
			Enabled:       true,
		},
		{
			Type:          "oracle",
			Label:         "Oracle Database",
			Icon:          "oracle",
			Ports:         []string{"1521"},
			Path:          `C:\app\oracle\product\21c\dbhome_1\bin\sqlplus.exe`,
			StartCommand:  "net start OracleServiceORCL",
			StatusCommand: `sc query OracleServiceORCL | findstr /I RUNNING`,
			StopCommand:   "net stop OracleServiceORCL",
			WorkingDir:    `C:\app\oracle\product\21c\dbhome_1`,
			Notes:         "示例服务名和 SID 为 ORCL；请按本机实例与版本调整。",
			Enabled:       true,
		},
		{
			Type:          "redis",
			Label:         "Redis",
			Icon:          "redis",
			Ports:         []string{"6379"},
			Path:          `C:\redis\redis-server.exe`,
			StartCommand:  "redis-server.exe redis.windows.conf",
			StatusCommand: "redis-cli ping",
			StopCommand:   "redis-cli shutdown",
			WorkingDir:    `C:\redis`,
			Notes:         "Cache and session service template.",
			Enabled:       true,
		},
		{
			Type:          "memcached",
			Label:         "Memcached",
			Icon:          "memcached",
			Ports:         []string{"11211"},
			Path:          `C:\memcached\memcached.exe`,
			StartCommand:  "memcached.exe -m 512",
			StatusCommand: `tasklist /FI "IMAGENAME eq memcached.exe" | findstr /I "memcached.exe"`,
			StopCommand:   "taskkill /IM memcached.exe /F",
			WorkingDir:    `C:\memcached`,
			Notes:         "内存缓存模板。",
			Enabled:       true,
		},
		{
			Type:          "mongodb",
			Label:         "MongoDB",
			Icon:          "mongodb",
			Ports:         []string{"27017"},
			Path:          `C:\mongodb\bin\mongod.exe`,
			StartCommand:  "mongod.exe --config mongod.cfg",
			StatusCommand: "mongosh --eval db.runCommand({ ping: 1 })",
			StopCommand:   "mongod.exe --shutdown",
			WorkingDir:    `C:\mongodb`,
			Notes:         "Document database template.",
			Enabled:       true,
		},
		{
			Type:          "elastic",
			Label:         "Elasticsearch",
			Icon:          "elastic",
			Ports:         []string{"9200"},
			Path:          `C:\elasticsearch\bin\elasticsearch.bat`,
			StartCommand:  "elasticsearch.bat",
			StatusCommand: "curl http://127.0.0.1:9200",
			StopCommand:   "taskkill /IM java.exe /F",
			WorkingDir:    `C:\elasticsearch`,
			Notes:         "Search engine template.",
			Enabled:       true,
		},
		{
			Type:          "opensearch",
			Label:         "OpenSearch",
			Icon:          "opensearch",
			Ports:         []string{"9200"},
			Path:          `C:\opensearch\bin\opensearch.bat`,
			StartCommand:  "opensearch.bat",
			StatusCommand: "curl http://127.0.0.1:9200",
			StopCommand:   "taskkill /IM java.exe /F",
			WorkingDir:    `C:\opensearch`,
			Notes:         "开源搜索与分析引擎模板。",
			Enabled:       true,
		},
		{
			Type:          "solr",
			Label:         "Apache Solr",
			Icon:          "solr",
			Ports:         []string{"8983"},
			Path:          `C:\solr\bin\solr.cmd`,
			StartCommand:  "solr.cmd start",
			StatusCommand: "solr.cmd status",
			StopCommand:   "solr.cmd stop -all",
			WorkingDir:    `C:\solr\bin`,
			Notes:         "搜索平台模板。",
			Enabled:       true,
		},
		dockerContainerDefault("clickhouse", "ClickHouse", "clickhouse", []string{"8123", "9000"}, "clickhouse", "列式分析数据库模板"),
		dockerContainerDefault("tidb", "TiDB", "tidb", []string{"4000", "10080"}, "tidb", "分布式 SQL 数据库模板"),
		dockerContainerDefault("cassandra", "Cassandra", "cassandra", []string{"9042"}, "cassandra", "宽列 NoSQL 数据库模板"),
		dockerContainerDefault("hbase", "HBase", "hbase", []string{"16010", "2181"}, "hbase", "宽列数据库模板"),
		{
			Type:          "neo4j",
			Label:         "Neo4j",
			Icon:          "neo4j",
			Ports:         []string{"7474", "7687"},
			Path:          `C:\neo4j\bin\neo4j.bat`,
			StartCommand:  "neo4j.bat console",
			StatusCommand: "neo4j.bat status",
			StopCommand:   "neo4j.bat stop",
			WorkingDir:    `C:\neo4j`,
			Notes:         "图数据库模板。",
			Enabled:       true,
		},
		dockerContainerDefault("influxdb", "InfluxDB", "influxdb", []string{"8086"}, "influxdb", "时序数据库模板"),
		{
			Type:          "rabbitmq",
			Label:         "RabbitMQ",
			Icon:          "rabbitmq",
			Ports:         []string{"5672", "15672"},
			Path:          `C:\rabbitmq\sbin\rabbitmq-server.bat`,
			StartCommand:  "rabbitmq-server.bat",
			StatusCommand: "rabbitmqctl status",
			StopCommand:   "rabbitmqctl stop",
			WorkingDir:    `C:\rabbitmq`,
			Notes:         "Message queue template.",
			Enabled:       true,
		},
		{
			Type:          "kafka",
			Label:         "Kafka",
			Icon:          "kafka",
			Ports:         []string{"9092"},
			Path:          `C:\kafka\bin\windows\kafka-server-start.bat`,
			StartCommand:  `kafka-server-start.bat ..\..\config\server.properties`,
			StatusCommand: "kafka-topics.bat --list --bootstrap-server 127.0.0.1:9092",
			StopCommand:   "taskkill /IM java.exe /F",
			WorkingDir:    `C:\kafka`,
			Notes:         "Streaming platform template.",
			Enabled:       true,
		},
		{
			Type:          "rocketmq",
			Label:         "RocketMQ NameServer",
			Icon:          "rocketmq",
			Ports:         []string{"9876"},
			Path:          `C:\rocketmq\bin\mqnamesrv.cmd`,
			StartCommand:  "mqnamesrv.cmd",
			StatusCommand: "netstat -ano | findstr :9876",
			StopCommand:   "mqshutdown.cmd namesrv",
			WorkingDir:    `C:\rocketmq\bin`,
			Notes:         "RocketMQ 名称服务模板；Broker 请单独添加 RocketMQ Broker 模板。",
			Enabled:       true,
		},
		{
			Type:          "rocketmq-broker",
			Label:         "RocketMQ Broker",
			Icon:          "rocketmq",
			Ports:         []string{"10911", "10909"},
			Path:          `C:\rocketmq\bin\mqbroker.cmd`,
			StartCommand:  "mqbroker.cmd -n 127.0.0.1:9876",
			StatusCommand: "netstat -ano | findstr :10911",
			StopCommand:   "mqshutdown.cmd broker",
			WorkingDir:    `C:\rocketmq\bin`,
			Notes:         "RocketMQ Broker 模板；需要先启动 NameServer。",
			Enabled:       true,
		},
		{
			Type:          "activemq",
			Label:         "ActiveMQ",
			Icon:          "activemq",
			Ports:         []string{"61616", "8161"},
			Path:          `C:\apache-activemq\bin\activemq.bat`,
			StartCommand:  "activemq.bat start",
			StatusCommand: "activemq.bat status",
			StopCommand:   "activemq.bat stop",
			WorkingDir:    `C:\apache-activemq\bin`,
			Notes:         "消息队列模板。",
			Enabled:       true,
		},
		{
			Type:          "pulsar",
			Label:         "Apache Pulsar",
			Icon:          "pulsar",
			Ports:         []string{"6650", "8080"},
			Path:          `C:\apache-pulsar\bin\pulsar.cmd`,
			StartCommand:  "pulsar.cmd standalone",
			StatusCommand: "curl http://127.0.0.1:8080",
			StopCommand:   "taskkill /IM java.exe /F",
			WorkingDir:    `C:\apache-pulsar\bin`,
			Notes:         "消息与流处理平台模板。",
			Enabled:       true,
		},
		{
			Type:          "nats",
			Label:         "NATS",
			Icon:          "nats",
			Ports:         []string{"4222", "8222"},
			Path:          `C:\nats-server\nats-server.exe`,
			StartCommand:  "nats-server.exe -m 8222",
			StatusCommand: "curl http://127.0.0.1:8222/varz",
			StopCommand:   "taskkill /IM nats-server.exe /F",
			WorkingDir:    `C:\nats-server`,
			Notes:         "轻量级消息系统模板。",
			Enabled:       true,
		},
		{
			Type:          "zookeeper",
			Label:         "ZooKeeper",
			Icon:          "zookeeper",
			Ports:         []string{"2181"},
			Path:          `C:\apache-zookeeper\bin\zkServer.cmd`,
			StartCommand:  "zkServer.cmd",
			StatusCommand: "netstat -ano | findstr :2181",
			StopCommand:   "zkServer.cmd stop",
			WorkingDir:    `C:\apache-zookeeper\bin`,
			Notes:         "分布式协调服务模板。",
			Enabled:       true,
		},
		{
			Type:          "etcd",
			Label:         "etcd",
			Icon:          "etcd",
			Ports:         []string{"2379", "2380"},
			Path:          `C:\etcd\etcd.exe`,
			StartCommand:  "etcd.exe",
			StatusCommand: "curl http://127.0.0.1:2379/health",
			StopCommand:   "taskkill /IM etcd.exe /F",
			WorkingDir:    `C:\etcd`,
			Notes:         "分布式键值存储与配置中心模板。",
			Enabled:       true,
		},
		{
			Type:          "consul",
			Label:         "Consul",
			Icon:          "consul",
			Ports:         []string{"8500", "8300"},
			Path:          `C:\consul\consul.exe`,
			StartCommand:  "consul.exe agent -dev",
			StatusCommand: "consul members",
			StopCommand:   "taskkill /IM consul.exe /F",
			WorkingDir:    `C:\consul`,
			Notes:         "服务发现与配置中心模板。",
			Enabled:       true,
		},
		{
			Type:          "nacos",
			Label:         "Nacos",
			Icon:          "nacos",
			Ports:         []string{"8848", "9848"},
			Path:          `C:\nacos\bin\startup.cmd`,
			StartCommand:  "startup.cmd -m standalone",
			StatusCommand: "curl http://127.0.0.1:8848/nacos",
			StopCommand:   "shutdown.cmd",
			WorkingDir:    `C:\nacos\bin`,
			Notes:         "服务发现与配置中心模板。",
			Enabled:       true,
		},
		{
			Type:          "openresty",
			Label:         "OpenResty",
			Icon:          "openresty",
			Ports:         []string{"80", "443"},
			Path:          `C:\openresty\nginx.exe`,
			StartCommand:  "nginx.exe",
			StatusCommand: NginxStatusCommand(),
			StopCommand:   "nginx.exe -s stop",
			WorkingDir:    `C:\openresty`,
			Notes:         "基于 Nginx 的 Web 平台模板。",
			Enabled:       true,
		},
		{
			Type:          "apache",
			Label:         "Apache HTTP Server",
			Icon:          "apache",
			Ports:         []string{"80", "443"},
			Path:          `C:\Apache24\bin\httpd.exe`,
			StartCommand:  "httpd.exe",
			StatusCommand: `tasklist /FI "IMAGENAME eq httpd.exe" | findstr /I "httpd.exe"`,
			StopCommand:   "httpd.exe -k stop",
			WorkingDir:    `C:\Apache24`,
			Notes:         "Apache HTTP Server 模板。",
			Enabled:       true,
		},
		{
			Type:          "caddy",
			Label:         "Caddy",
			Icon:          "caddy",
			Ports:         []string{"80", "443"},
			Path:          `C:\caddy\caddy.exe`,
			StartCommand:  "caddy.exe run --config Caddyfile",
			StatusCommand: "curl http://127.0.0.1:2019/config/",
			StopCommand:   "taskkill /IM caddy.exe /F",
			WorkingDir:    `C:\caddy`,
			Notes:         "自动 HTTPS Web 服务器模板。",
			Enabled:       true,
		},
		{
			Type:          "traefik",
			Label:         "Traefik",
			Icon:          "traefik",
			Ports:         []string{"80", "8080"},
			Path:          `C:\traefik\traefik.exe`,
			StartCommand:  "traefik.exe --configFile=traefik.yml",
			StatusCommand: `tasklist /FI "IMAGENAME eq traefik.exe" | findstr /I "traefik.exe"`,
			StopCommand:   "taskkill /IM traefik.exe /F",
			WorkingDir:    `C:\traefik`,
			Notes:         "云原生反向代理与网关模板。",
			Enabled:       true,
		},
		{
			Type:          "haproxy",
			Label:         "HAProxy",
			Icon:          "haproxy",
			Ports:         []string{"80", "8404"},
			Path:          `C:\haproxy\haproxy.exe`,
			StartCommand:  "haproxy.exe -f haproxy.cfg",
			StatusCommand: `tasklist /FI "IMAGENAME eq haproxy.exe" | findstr /I "haproxy.exe"`,
			StopCommand:   "taskkill /IM haproxy.exe /F",
			WorkingDir:    `C:\haproxy`,
			Notes:         "负载均衡与代理模板。",
			Enabled:       true,
		},
		dockerContainerDefault("kong", "Kong", "kong", []string{"8000", "8001", "8443"}, "kong", "API 网关模板"),
		dockerContainerDefault("apisix", "APISIX", "apisix", []string{"9080", "9180"}, "apisix", "API 网关模板"),
		{
			Type:          "tomcat",
			Label:         "Tomcat",
			Icon:          "tomcat",
			Ports:         []string{"8080", "8005"},
			Path:          `C:\apache-tomcat\bin\startup.bat`,
			StartCommand:  "startup.bat",
			StatusCommand: "curl http://127.0.0.1:8080",
			StopCommand:   "shutdown.bat",
			WorkingDir:    `C:\apache-tomcat\bin`,
			Notes:         "Java Servlet 容器模板。",
			Enabled:       true,
		},
		{
			Type:          "jetty",
			Label:         "Jetty",
			Icon:          "jetty",
			Ports:         []string{"8080"},
			Path:          `C:\jetty\start.jar`,
			StartCommand:  "java -jar start.jar",
			StatusCommand: "curl http://127.0.0.1:8080",
			StopCommand:   "taskkill /IM java.exe /F",
			WorkingDir:    `C:\jetty`,
			Notes:         "Java Web 容器模板。",
			Enabled:       true,
		},
		{
			Type:          "wildfly",
			Label:         "WildFly",
			Icon:          "wildfly",
			Ports:         []string{"8080", "9990"},
			Path:          `C:\wildfly\bin\standalone.bat`,
			StartCommand:  "standalone.bat",
			StatusCommand: "curl http://127.0.0.1:8080",
			StopCommand:   "jboss-cli.bat --connect --command=:shutdown",
			WorkingDir:    `C:\wildfly\bin`,
			Notes:         "WildFly / JBoss 应用服务器模板。",
			Enabled:       true,
		},
		{
			Type:          "weblogic",
			Label:         "WebLogic",
			Icon:          "weblogic",
			Ports:         []string{"7001"},
			Path:          `C:\Oracle\Middleware\Oracle_Home\user_projects\domains\base_domain\bin\startWebLogic.cmd`,
			StartCommand:  "startWebLogic.cmd",
			StatusCommand: "curl http://127.0.0.1:7001/console",
			StopCommand:   "stopWebLogic.cmd",
			WorkingDir:    `C:\Oracle\Middleware\Oracle_Home\user_projects\domains\base_domain\bin`,
			Notes:         "示例域名 base_domain、管理端口 7001；请按实际域调整。",
			Enabled:       true,
		},
		{
			Type:          "websphere",
			Label:         "WebSphere",
			Icon:          "websphere",
			Ports:         []string{"9080", "9060"},
			Path:          `C:\IBM\WebSphere\AppServer\bin\startServer.bat`,
			StartCommand:  "startServer.bat server1",
			StatusCommand: "serverStatus.bat server1",
			StopCommand:   "stopServer.bat server1",
			WorkingDir:    `C:\IBM\WebSphere\AppServer\bin`,
			Notes:         "示例节点 server1；请按实际配置调整。",
			Enabled:       true,
		},
		{
			Type:          "minio",
			Label:         "MinIO",
			Icon:          "minio",
			Ports:         []string{"9000", "9001"},
			Path:          `C:\minio\minio.exe`,
			StartCommand:  `minio.exe server C:\minio\data --console-address ":9001"`,
			StatusCommand: "curl http://127.0.0.1:9000/minio/health/live",
			StopCommand:   "taskkill /IM minio.exe /F",
			WorkingDir:    `C:\minio`,
			Notes:         "S3 兼容对象存储模板。",
			Enabled:       true,
		},
		{
			Type:          "docker",
			Label:         "Docker",
			Icon:          "docker",
			Ports:         nil,
			Path:          `C:\Program Files\Docker\Docker\Docker Desktop.exe`,
			StartCommand:  DockerStartCommand(),
			StatusCommand: DockerStatusCommand(),
			StopCommand:   DockerStopCommand(),
			WorkingDir:    `C:\Program Files\Docker\Docker`,
			Notes:         "Container runtime template.",
			Enabled:       true,
		},
		{
			Type:          TypeOllama,
			Label:         "Ollama",
			Icon:          "ollama",
			Ports:         []string{"11434"},
			Path:          `C:\Users\YourName\AppData\Local\Programs\Ollama\ollama.exe`,
			StartCommand:  "ollama.exe serve",
			StatusCommand: `curl.exe -fsS http://127.0.0.1:11434/api/tags >nul 2>&1`,
			StopCommand:   "taskkill /F /IM \"ollama app.exe\" >nul 2>&1\r\ntaskkill /F /IM ollama.exe >nul 2>&1\r\nexit /b 0",
			WorkingDir:    `C:\Users\YourName\AppData\Local\Programs\Ollama`,
			Notes:         OllamaModelsNotesPrefix + "：暂无",
			Enabled:       true,
		},
		{
			Type:          "generic",
			Label:         "通用服务",
			Icon:          "program",
			Path:          `C:\apps\your-app\your-app.exe`,
			StartCommand:  "your-app.exe",
			StatusCommand: genericProgramStatusCommand(),
			StopCommand:   "taskkill /IM your-app.exe /F",
			WorkingDir:    `C:\apps\your-app`,
			Notes:         "适用于普通 EXE、脚本启动器或自定义本地服务",
			Enabled:       true,
		},
	}

	// The templates below describe Windows layouts. Other platforms keep the
	// label, icon, ports and version as guidance but start from an empty path and
	// empty command lines, because a C:\ path or a tasklist probe would silently
	// produce a service that never works.
	if runtime.GOOS != "windows" {
		for index := range defaults {
			if defaults[index].Type == "docker" {
				// Docker's commands are generated per platform by DockerStartCommand
				// and friends, so they stay usable. The Windows install path and
				// working directory are not, and an invalid working directory makes
				// the start command fail.
				defaults[index].Path = ""
				defaults[index].WorkingDir = ""
				continue
			}
			defaults[index].Path = ""
			defaults[index].StartCommand = ""
			defaults[index].StatusCommand = ""
			defaults[index].StopCommand = ""
			defaults[index].WorkingDir = ""
			defaults[index].Args = ""
		}
	}
	return defaults
}
