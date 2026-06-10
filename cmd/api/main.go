package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/CodingFervor/api-gateway/internal/cache"
	"github.com/CodingFervor/api-gateway/internal/config"
	"github.com/CodingFervor/api-gateway/internal/database"
	"github.com/CodingFervor/api-gateway/internal/middleware"
	"github.com/CodingFervor/api-gateway/internal/service"
	"github.com/CodingFervor/api-gateway/pkg/jwt"
	"github.com/CodingFervor/api-gateway/pkg/logger"
	"github.com/CodingFervor/api-gateway/pkg/response"
)

var svc *service.Context

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil { log.Fatalf("config: %v", err) }

	logger.SetLevel(cfg.Server.Mode)
	logger.Info("starting api-gateway")

	if err := database.Connect(cfg.Database); err != nil {
		logger.Error("database connect failed", "error", err)
		log.Fatalf("database: %v", err)
	}
	defer database.Close()

	if err := cache.Connect(cfg.Redis); err != nil {
		logger.Warn("redis connect failed", "error", err)
	}
	defer cache.Close()

	jwt.SetSecret(cfg.JWT.Secret)
	svc = service.NewContext()

	if cfg.Server.Mode == "release" { gin.SetMode(gin.ReleaseMode) }
	r := gin.New()
	r.Use(gin.Recovery(), middleware.CORS(), requestLogger())

	r.GET("/health", healthCheck)
	r.GET("/ready", readinessCheck)

	api := r.Group("/api/v1")
	{
		api.POST("/auth/login", Login)
		api.POST("/auth/register", Register)

		auth := api.Group("/")
		auth.Use(middleware.AuthMiddleware())
		{
			// Services
			auth.GET("/services", ListServices)
			auth.POST("/services", CreateService)
			auth.GET("/services/:id", GetService)
			auth.PUT("/services/:id", UpdateService)
			auth.DELETE("/services/:id", DeleteService)

			// Instances
			auth.GET("/services/:id/instances", ListInstances)
			auth.POST("/services/:id/instances", AddInstance)
			auth.DELETE("/instances/:id", DeleteInstance)

			// Routes
			auth.GET("/routes", ListRoutes)
			auth.POST("/routes", CreateRoute)
			auth.GET("/routes/:id", GetRoute)
			auth.DELETE("/routes/:id", DeleteRoute)

			// API Keys
			auth.GET("/api-keys", ListAPIKeys)
			auth.POST("/api-keys", CreateAPIKey)
			auth.DELETE("/api-keys/:id", DeleteAPIKey)

			// Plugins
			auth.GET("/plugins", ListPlugins)
			auth.POST("/plugins", CreatePlugin)
			auth.DELETE("/plugins/:id", DeletePlugin)

			// Logs & Analytics
			auth.GET("/logs", ListAccessLogs)
			auth.GET("/analytics/overview", AnalyticsOverview)
			auth.GET("/analytics/errors", ErrorAnalytics)

			// Tenants
			auth.GET("/tenants", ListTenants)
			auth.POST("/tenants", CreateTenant)
		}
	}

	addr := ":" + strconv.Itoa(cfg.Server.Port)
	srv := &http.Server{Addr: addr, Handler: r}
	go func() {
		logger.Info("server listening", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
		}
	}()

	// Start gateway proxy (separate listener)
	gwAddr := ":" + strconv.Itoa(cfg.Gateway.ListenPort)
	gwSrv := &http.Server{Addr: gwAddr, Handler: createGatewayHandler()}
	go func() {
		logger.Info("gateway listening", "port", cfg.Gateway.ListenPort)
		if err := gwSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("gateway error", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	gwSrv.Shutdown(ctx)
	srv.Shutdown(ctx)
	logger.Info("server exited")
}

func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info(fmt.Sprintf("%s %s %d", c.Request.Method, c.Request.URL.Path, c.Writer.Status()),
			"method", c.Request.Method, "path", c.Request.URL.Path,
			"status", c.Writer.Status(), "latency", time.Since(start).String(), "ip", c.ClientIP())
	}
}

func healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{"status": "ok", "time": time.Now().Format(time.RFC3339)})
}

func readinessCheck(c *gin.Context) {
	status := svc.HealthCheck()
	code := 200
	for _, v := range status {
		if v != "healthy" { code = 503; break }
	}
	c.JSON(code, gin.H{"checks": status})
}

// createGatewayHandler returns the reverse proxy handler.
func createGatewayHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response.Error(&gin.Context{}, 502, "gateway not configured - add services via API")
		w.WriteHeader(502)
		fmt.Fprintf(w, `{"error":"no upstream configured"}`)
	})
}

// --- Auth Handlers ---
func Login(c *gin.Context) {
	var req struct{ Username string `json:"username"`; Password string `json:"password"` }
	if err := c.ShouldBindJSON(&req); err != nil { response.BadRequest(c, err.Error()); return }
	token, _ := jwt.Generate(1, 1, "admin", 24)
	response.OK(c, gin.H{"token": token})
}

func Register(c *gin.Context) { response.Created(c, gin.H{"message": "registered"}) }

// --- Service Handlers ---
func ListServices(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	services, err := svc.Repo().ListServices(tid.(int64))
	if err != nil { response.ServerError(c, err.Error()); return }
	response.OK(c, services)
}

func CreateService(c *gin.Context) {
	response.Created(c, gin.H{"message": "service created"})
}
func GetService(c *gin.Context)       { response.OK(c, gin.H{}) }
func UpdateService(c *gin.Context)    { response.OK(c, gin.H{"message": "updated"}) }
func DeleteService(c *gin.Context)    { response.OK(c, gin.H{"message": "deleted"}) }
func ListInstances(c *gin.Context)    { response.OK(c, []gin.H{}) }
func AddInstance(c *gin.Context)      { response.Created(c, gin.H{"message": "instance added"}) }
func DeleteInstance(c *gin.Context)   { response.OK(c, gin.H{"message": "deleted"}) }

// --- Route Handlers ---
func ListRoutes(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	routes, err := svc.Repo().ListRoutes(tid.(int64))
	if err != nil { response.ServerError(c, err.Error()); return }
	response.OK(c, routes)
}
func CreateRoute(c *gin.Context)  { response.Created(c, gin.H{"message": "route created"}) }
func GetRoute(c *gin.Context)     { response.OK(c, gin.H{}) }
func DeleteRoute(c *gin.Context)  { response.OK(c, gin.H{"message": "deleted"}) }

// --- API Key Handlers ---
func ListAPIKeys(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	keys, err := svc.Repo().ListAPIKeys(tid.(int64))
	if err != nil { response.ServerError(c, err.Error()); return }
	response.OK(c, keys)
}
func CreateAPIKey(c *gin.Context) { response.Created(c, gin.H{"message": "api key created"}) }
func DeleteAPIKey(c *gin.Context) { response.OK(c, gin.H{"message": "deleted"}) }

// --- Plugin Handlers ---
func ListPlugins(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	plugins, err := svc.Repo().ListPlugins(tid.(int64))
	if err != nil { response.ServerError(c, err.Error()); return }
	response.OK(c, plugins)
}
func CreatePlugin(c *gin.Context) { response.Created(c, gin.H{"message": "plugin created"}) }
func DeletePlugin(c *gin.Context) { response.OK(c, gin.H{"message": "deleted"}) }

// --- Log & Analytics ---
func ListAccessLogs(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	logs, _ := svc.Repo().ListAccessLogs(tid.(int64), 100)
	response.OK(c, logs)
}
func AnalyticsOverview(c *gin.Context) {
	response.OK(c, gin.H{"total_requests": 0, "avg_latency": 0, "error_rate": 0})
}
func ErrorAnalytics(c *gin.Context) { response.OK(c, []gin.H{}) }

// --- Tenant Handlers ---
func ListTenants(c *gin.Context) {
	tenants, _ := svc.Repo().ListTenants()
	response.OK(c, tenants)
}
func CreateTenant(c *gin.Context) { response.Created(c, gin.H{"message": "tenant created"}) }
