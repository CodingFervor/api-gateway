-- API Gateway Platform - Database Schema
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 租户
CREATE TABLE tenants (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    code VARCHAR(50) UNIQUE NOT NULL,
    plan VARCHAR(20) DEFAULT 'free',
    rate_limit INT DEFAULT 100,
    daily_quota BIGINT DEFAULT 100000,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 用户
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    username VARCHAR(50) NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(100), email VARCHAR(100), phone VARCHAR(30),
    role VARCHAR(20) DEFAULT 'developer',
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, username)
);

-- API服务 (上游)
CREATE TABLE api_services (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    name VARCHAR(200) NOT NULL,
    description TEXT,
    base_url VARCHAR(500) NOT NULL,
    protocol VARCHAR(10) DEFAULT 'http' CHECK (protocol IN ('http','https','grpc')),
    load_balance VARCHAR(20) DEFAULT 'round_robin' CHECK (load_balance IN ('round_robin','random','least_conn','ip_hash','weighted')),
    health_check_path VARCHAR(200) DEFAULT '/health',
    health_check_interval INT DEFAULT 30,
    timeout INT DEFAULT 30,
    retry_count INT DEFAULT 3,
    circuit_breaker JSONB,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, name)
);

-- 服务实例 (上游节点)
CREATE TABLE service_instances (
    id BIGSERIAL PRIMARY KEY,
    service_id BIGINT NOT NULL REFERENCES api_services(id) ON DELETE CASCADE,
    host VARCHAR(200) NOT NULL,
    port INT NOT NULL,
    weight INT DEFAULT 100,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','draining','unhealthy','down')),
    healthy BOOLEAN DEFAULT TRUE,
    last_check_at TIMESTAMP,
    success_rate DECIMAL(5,2) DEFAULT 100.00,
    avg_latency_ms INT DEFAULT 0,
    total_requests BIGINT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(service_id, host, port)
);

-- 路由规则
CREATE TABLE routes (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    service_id BIGINT NOT NULL REFERENCES api_services(id),
    name VARCHAR(200) NOT NULL,
    path VARCHAR(500) NOT NULL,
    methods VARCHAR(200) DEFAULT 'GET,POST,PUT,DELETE',
    strip_prefix BOOLEAN DEFAULT FALSE,
    add_prefix VARCHAR(200),
    match_type VARCHAR(20) DEFAULT 'prefix' CHECK (match_type IN ('prefix','exact','regex')),
    priority INT DEFAULT 0,
    plugins JSONB,
    rate_limit JSONB,
    auth_type VARCHAR(20) DEFAULT 'none' CHECK (auth_type IN ('none','jwt','api_key','oauth2','basic')),
    cors JSONB,
    timeout INT,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_routes_tenant ON routes(tenant_id);
CREATE INDEX idx_routes_path ON routes(path);

-- API Key
CREATE TABLE api_keys (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    name VARCHAR(200) NOT NULL,
    api_key VARCHAR(64) UNIQUE NOT NULL,
    secret_hash VARCHAR(128),
    allowed_ips JSONB,
    rate_limit INT DEFAULT 100,
    daily_quota BIGINT DEFAULT 100000,
    scopes JSONB,
    expires_at TIMESTAMP,
    status VARCHAR(20) DEFAULT 'active',
    last_used_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_api_keys_key ON api_keys(api_key);

-- 插件
CREATE TABLE plugins (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    name VARCHAR(100) NOT NULL,
    type VARCHAR(50) NOT NULL CHECK (type IN ('rate_limit','ip_whitelist','ip_blacklist','cors','transform','auth','cache','logging','gzip','mock','header_inject','rewrite')),
    config JSONB NOT NULL,
    enabled BOOLEAN DEFAULT TRUE,
    priority INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 访问日志
CREATE TABLE access_logs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT REFERENCES tenants(id),
    request_id VARCHAR(64) NOT NULL,
    method VARCHAR(10) NOT NULL,
    path VARCHAR(500) NOT NULL,
    query TEXT,
    status_code INT NOT NULL,
    upstream_host VARCHAR(200),
    upstream_status INT,
    latency_ms DECIMAL(10,2),
    request_size BIGINT DEFAULT 0,
    response_size BIGINT DEFAULT 0,
    client_ip VARCHAR(50),
    user_agent TEXT,
    api_key_id BIGINT,
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_access_logs_time ON access_logs(created_at);
CREATE INDEX idx_access_logs_tenant ON access_logs(tenant_id);
CREATE INDEX idx_access_logs_status ON access_logs(status_code);

-- 分析统计 (按小时聚合)
CREATE TABLE analytics_hourly (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    service_id BIGINT REFERENCES api_services(id),
    route_id BIGINT REFERENCES routes(id),
    hour TIMESTAMP NOT NULL,
    total_requests BIGINT DEFAULT 0,
    success_count BIGINT DEFAULT 0,
    error_4xx BIGINT DEFAULT 0,
    error_5xx BIGINT DEFAULT 0,
    total_latency_ms BIGINT DEFAULT 0,
    avg_latency_ms DECIMAL(10,2),
    max_latency_ms DECIMAL(10,2),
    p95_latency_ms DECIMAL(10,2),
    total_bytes_in BIGINT DEFAULT 0,
    total_bytes_out BIGINT DEFAULT 0,
    UNIQUE(tenant_id, service_id, route_id, hour)
);
CREATE INDEX idx_analytics_hour ON analytics_hourly(hour);
