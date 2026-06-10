package repository

import (
	"database/sql"
	"github.com/CodingFervor/api-gateway/internal/model"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository { return &Repository{db: db} }

// --- Tenants ---
func (r *Repository) ListTenants() ([]model.Tenant, error) {
	rows, err := r.db.Query("SELECT id,name,code,plan,rate_limit,daily_quota,status,created_at FROM tenants ORDER BY id")
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.Tenant
	for rows.Next() {
		var t model.Tenant
		rows.Scan(&t.ID, &t.Name, &t.Code, &t.Plan, &t.RateLimit, &t.DailyQuota, &t.Status, &t.CreatedAt)
		items = append(items, t)
	}
	return items, nil
}

// --- Services ---
func (r *Repository) ListServices(tenantID int64) ([]model.APIService, error) {
	rows, err := r.db.Query("SELECT id,tenant_id,name,description,base_url,protocol,load_balance,health_check_path,health_check_interval,timeout,retry_count,status,created_at FROM api_services WHERE tenant_id=$1 ORDER BY id", tenantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.APIService
	for rows.Next() {
		var s model.APIService
		rows.Scan(&s.ID, &s.TenantID, &s.Name, &s.Description, &s.BaseURL, &s.Protocol, &s.LoadBalance, &s.HealthCheckPath, &s.HealthCheckInterval, &s.Timeout, &s.RetryCount, &s.Status, &s.CreatedAt)
		items = append(items, s)
	}
	return items, nil
}

func (r *Repository) CreateService(s *model.APIService) error {
	return r.db.QueryRow("INSERT INTO api_services (tenant_id,name,description,base_url,protocol,load_balance,health_check_path,health_check_interval,timeout,retry_count) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id",
		s.TenantID, s.Name, s.Description, s.BaseURL, s.Protocol, s.LoadBalance, s.HealthCheckPath, s.HealthCheckInterval, s.Timeout, s.RetryCount).Scan(&s.ID)
}

func (r *Repository) GetService(id int64) (*model.APIService, error) {
	s := &model.APIService{}
	err := r.db.QueryRow("SELECT id,tenant_id,name,description,base_url,protocol,load_balance,health_check_path,health_check_interval,timeout,retry_count,status,created_at FROM api_services WHERE id=$1", id).
		Scan(&s.ID, &s.TenantID, &s.Name, &s.Description, &s.BaseURL, &s.Protocol, &s.LoadBalance, &s.HealthCheckPath, &s.HealthCheckInterval, &s.Timeout, &s.RetryCount, &s.Status, &s.CreatedAt)
	return s, err
}

func (r *Repository) UpdateService(s *model.APIService) error {
	_, err := r.db.Exec("UPDATE api_services SET name=$1,description=$2,base_url=$3,load_balance=$4,timeout=$5,retry_count=$6,updated_at=NOW() WHERE id=$7",
		s.Name, s.Description, s.BaseURL, s.LoadBalance, s.Timeout, s.RetryCount, s.ID)
	return err
}

func (r *Repository) DeleteService(id int64) error {
	_, err := r.db.Exec("DELETE FROM api_services WHERE id=$1", id)
	return err
}

// --- Routes ---
func (r *Repository) ListRoutes(tenantID int64) ([]model.Route, error) {
	rows, err := r.db.Query("SELECT id,tenant_id,service_id,name,path,methods,strip_prefix,add_prefix,match_type,priority,auth_type,status FROM routes WHERE tenant_id=$1 ORDER BY priority DESC, id", tenantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.Route
	for rows.Next() {
		var rt model.Route
		rows.Scan(&rt.ID, &rt.TenantID, &rt.ServiceID, &rt.Name, &rt.Path, &rt.Methods, &rt.StripPrefix, &rt.AddPrefix, &rt.MatchType, &rt.Priority, &rt.AuthType, &rt.Status)
		items = append(items, rt)
	}
	return items, nil
}

func (r *Repository) CreateRoute(rt *model.Route) error {
	return r.db.QueryRow("INSERT INTO routes (tenant_id,service_id,name,path,methods,strip_prefix,add_prefix,match_type,priority,auth_type) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id",
		rt.TenantID, rt.ServiceID, rt.Name, rt.Path, rt.Methods, rt.StripPrefix, rt.AddPrefix, rt.MatchType, rt.Priority, rt.AuthType).Scan(&rt.ID)
}

func (r *Repository) GetRoute(id int64) (*model.Route, error) {
	rt := &model.Route{}
	err := r.db.QueryRow("SELECT id,tenant_id,service_id,name,path,methods,strip_prefix,add_prefix,match_type,priority,auth_type,status FROM routes WHERE id=$1", id).
		Scan(&rt.ID, &rt.TenantID, &rt.ServiceID, &rt.Name, &rt.Path, &rt.Methods, &rt.StripPrefix, &rt.AddPrefix, &rt.MatchType, &rt.Priority, &rt.AuthType, &rt.Status)
	return rt, err
}

func (r *Repository) DeleteRoute(id int64) error {
	_, err := r.db.Exec("DELETE FROM routes WHERE id=$1", id)
	return err
}

// --- API Keys ---
func (r *Repository) ListAPIKeys(tenantID int64) ([]model.APIKey, error) {
	rows, err := r.db.Query("SELECT id,tenant_id,name,api_key,rate_limit,daily_quota,status,last_used_at,created_at FROM api_keys WHERE tenant_id=$1 ORDER BY id", tenantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.APIKey
	for rows.Next() {
		var k model.APIKey
		rows.Scan(&k.ID, &k.TenantID, &k.Name, &k.APIKey, &k.RateLimit, &k.DailyQuota, &k.Status, &k.LastUsedAt, &k.CreatedAt)
		items = append(items, k)
	}
	return items, nil
}

func (r *Repository) CreateAPIKey(k *model.APIKey) error {
	return r.db.QueryRow("INSERT INTO api_keys (tenant_id,name,api_key,secret_hash,allowed_ips,rate_limit,daily_quota,scopes,expires_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id",
		k.TenantID, k.Name, k.APIKey, k.SecretHash, k.AllowedIPs, k.RateLimit, k.DailyQuota, k.Scopes, k.ExpiresAt).Scan(&k.ID)
}

func (r *Repository) GetAPIKeyByKey(key string) (*model.APIKey, error) {
	k := &model.APIKey{}
	err := r.db.QueryRow("SELECT id,tenant_id,name,api_key,secret_hash,rate_limit,daily_quota,status FROM api_keys WHERE api_key=$1 AND status='active'", key).
		Scan(&k.ID, &k.TenantID, &k.Name, &k.APIKey, &k.SecretHash, &k.RateLimit, &k.DailyQuota, &k.Status)
	return k, err
}

func (r *Repository) DeleteAPIKey(id int64) error {
	_, err := r.db.Exec("DELETE FROM api_keys WHERE id=$1", id)
	return err
}

// --- Instances ---
func (r *Repository) ListInstances(serviceID int64) ([]model.ServiceInstance, error) {
	rows, err := r.db.Query("SELECT id,service_id,host,port,weight,status,healthy,success_rate,avg_latency_ms,total_requests FROM service_instances WHERE service_id=$1", serviceID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.ServiceInstance
	for rows.Next() {
		var inst model.ServiceInstance
		rows.Scan(&inst.ID, &inst.ServiceID, &inst.Host, &inst.Port, &inst.Weight, &inst.Status, &inst.Healthy, &inst.SuccessRate, &inst.AvgLatencyMs, &inst.TotalReqs)
		items = append(items, inst)
	}
	return items, nil
}

func (r *Repository) CreateInstance(inst *model.ServiceInstance) error {
	return r.db.QueryRow("INSERT INTO service_instances (service_id,host,port,weight) VALUES ($1,$2,$3,$4) RETURNING id",
		inst.ServiceID, inst.Host, inst.Port, inst.Weight).Scan(&inst.ID)
}

func (r *Repository) DeleteInstance(id int64) error {
	_, err := r.db.Exec("DELETE FROM service_instances WHERE id=$1", id)
	return err
}

// --- Plugins ---
func (r *Repository) ListPlugins(tenantID int64) ([]model.Plugin, error) {
	rows, err := r.db.Query("SELECT id,tenant_id,name,type,config,enabled,priority FROM plugins WHERE tenant_id=$1 ORDER BY priority DESC", tenantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.Plugin
	for rows.Next() {
		var p model.Plugin
		rows.Scan(&p.ID, &p.TenantID, &p.Name, &p.Type, &p.Config, &p.Enabled, &p.Priority)
		items = append(items, p)
	}
	return items, nil
}

func (r *Repository) CreatePlugin(p *model.Plugin) error {
	return r.db.QueryRow("INSERT INTO plugins (tenant_id,name,type,config,enabled,priority) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id",
		p.TenantID, p.Name, p.Type, p.Config, p.Enabled, p.Priority).Scan(&p.ID)
}

func (r *Repository) DeletePlugin(id int64) error {
	_, err := r.db.Exec("DELETE FROM plugins WHERE id=$1", id)
	return err
}

// --- Access Logs ---
func (r *Repository) ListAccessLogs(tenantID int64, limit int) ([]model.AccessLog, error) {
	if limit <= 0 { limit = 100 }
	rows, err := r.db.Query("SELECT id,tenant_id,request_id,method,path,status_code,latency_ms,client_ip,created_at FROM access_logs WHERE tenant_id=$1 ORDER BY id DESC LIMIT $2", tenantID, limit)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.AccessLog
	for rows.Next() {
		var l model.AccessLog
		rows.Scan(&l.ID, &l.TenantID, &l.RequestID, &l.Method, &l.Path, &l.StatusCode, &l.LatencyMs, &l.ClientIP, &l.CreatedAt)
		items = append(items, l)
	}
	return items, nil
}
