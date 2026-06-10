package model

import "time"

type Tenant struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Code       string    `json:"code"`
	Plan       string    `json:"plan"`
	RateLimit  int       `json:"rate_limit"`
	DailyQuota int64     `json:"daily_quota"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type User struct {
	ID        int64     `json:"id"`
	TenantID  int64     `json:"tenant_id"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type APIService struct {
	ID               int64      `json:"id"`
	TenantID         int64      `json:"tenant_id"`
	Name             string     `json:"name"`
	Description      string     `json:"description"`
	BaseURL          string     `json:"base_url"`
	Protocol         string     `json:"protocol"`
	LoadBalance      string     `json:"load_balance"`
	HealthCheckPath  string     `json:"health_check_path"`
	HealthCheckInterval int     `json:"health_check_interval"`
	Timeout          int        `json:"timeout"`
	RetryCount       int        `json:"retry_count"`
	CircuitBreaker   string     `json:"circuit_breaker"`
	Status           string     `json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
}

type ServiceInstance struct {
	ID           int64      `json:"id"`
	ServiceID    int64      `json:"service_id"`
	Host         string     `json:"host"`
	Port         int        `json:"port"`
	Weight       int        `json:"weight"`
	Status       string     `json:"status"`
	Healthy      bool       `json:"healthy"`
	LastCheckAt  *time.Time `json:"last_check_at"`
	SuccessRate  float64    `json:"success_rate"`
	AvgLatencyMs int        `json:"avg_latency_ms"`
	TotalReqs    int64      `json:"total_requests"`
}

type Route struct {
	ID         int64  `json:"id"`
	TenantID   int64  `json:"tenant_id"`
	ServiceID  int64  `json:"service_id"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	Methods    string `json:"methods"`
	StripPrefix bool  `json:"strip_prefix"`
	AddPrefix  string `json:"add_prefix"`
	MatchType  string `json:"match_type"`
	Priority   int    `json:"priority"`
	Plugins    string `json:"plugins"`
	RateLimit  string `json:"rate_limit"`
	AuthType   string `json:"auth_type"`
	CORS       string `json:"cors"`
	Timeout    *int   `json:"timeout"`
	Status     string `json:"status"`
}

type APIKey struct {
	ID          int64      `json:"id"`
	TenantID    int64      `json:"tenant_id"`
	Name        string     `json:"name"`
	APIKey      string     `json:"api_key"`
	SecretHash  string     `json:"-"`
	AllowedIPs  string     `json:"allowed_ips"`
	RateLimit   int        `json:"rate_limit"`
	DailyQuota  int64      `json:"daily_quota"`
	Scopes      string     `json:"scopes"`
	ExpiresAt   *time.Time `json:"expires_at"`
	Status      string     `json:"status"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Plugin struct {
	ID       int64  `json:"id"`
	TenantID int64  `json:"tenant_id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Config   string `json:"config"`
	Enabled  bool   `json:"enabled"`
	Priority int    `json:"priority"`
}

type AccessLog struct {
	ID             int64      `json:"id"`
	TenantID       int64      `json:"tenant_id"`
	RequestID      string     `json:"request_id"`
	Method         string     `json:"method"`
	Path           string     `json:"path"`
	Query          string     `json:"query"`
	StatusCode     int        `json:"status_code"`
	UpstreamHost   string     `json:"upstream_host"`
	UpstreamStatus int        `json:"upstream_status"`
	LatencyMs      float64    `json:"latency_ms"`
	RequestSize    int64      `json:"request_size"`
	ResponseSize   int64      `json:"response_size"`
	ClientIP       string     `json:"client_ip"`
	UserAgent      string     `json:"user_agent"`
	APIKeyID       *int64     `json:"api_key_id"`
	ErrorMessage   string     `json:"error_message"`
	CreatedAt      time.Time  `json:"created_at"`
}
