package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yoni/pharma-compliance-platform/internal/admin"
	"github.com/yoni/pharma-compliance-platform/internal/auth"
	"github.com/yoni/pharma-compliance-platform/internal/config"
	"github.com/yoni/pharma-compliance-platform/internal/db"
	"github.com/yoni/pharma-compliance-platform/internal/files"
	"github.com/yoni/pharma-compliance-platform/internal/recruitment"
	"github.com/yoni/pharma-compliance-platform/internal/scope"
)

type Dependencies struct {
	Config             config.Config
	DB                 *db.DB
	AuthService        *auth.Service
	AdminService       *admin.Service
	RecruitmentService *recruitment.Service
	FilesService       *files.Service
	AuditService       *audit.Service
}

func registerRoutes(router *gin.Engine, deps Dependencies) {
	authHandler := auth.NewHandler(deps.AuthService)
	adminHandler := admin.NewHandler(deps.AdminService)
	recruitmentHandler := recruitment.NewHandler(deps.RecruitmentService)

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "backend",
			"env":     deps.Config.AppEnv,
		})
	})

	router.GET("/readyz", func(c *gin.Context) {
		if err := deps.DB.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "degraded",
				"db":     "unavailable",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"db":     "ready",
		})
	})

	api := router.Group("/api")
	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	authGroup := api.Group("/auth")
	authGroup.POST("/login", authHandler.Login)
	authGroup.POST("/logout", authHandler.RequireAuth(), authHandler.Logout)

	api.GET("/me", authHandler.RequireAuth(), authHandler.Me)
	api.GET("/users/visible", authHandler.RequireAuth(), adminHandler.VisibleUsers)
	api.GET("/dashboard/summary", authHandler.RequireAuth(), recruitmentHandler.DashboardSummary)

	adminGroup := api.Group("/admin")
	adminGroup.Use(authHandler.RequireAuth(), scope.RequirePermission("admin.manage"))
	adminGroup.GET("/roles", adminHandler.Roles)
	adminGroup.GET("/organization", adminHandler.Organization)
	adminGroup.PUT("/users/:id/roles", adminHandler.UpdateUserRoles)
	adminGroup.PUT("/users/:id/scopes", adminHandler.UpdateUserScopes)

	files.RegisterRoutes(api, authHandler.RequireAuth(), deps.FilesService)

	// Audit routes
	auditHandler := audit.NewHandler(deps.AuditService)
	audit.RegisterRoutes(api, authHandler.RequireAuth())

	recruitmentGroup := api.Group("/recruitment")
	recruitmentGroup.Use(authHandler.RequireAuth(), scope.RequireAnyPermission("recruitment.view", "admin.manage"))
	recruitmentGroup.GET("/candidates", recruitmentHandler.ListCandidates)
	recruitmentGroup.POST("/candidates", recruitmentHandler.CreateCandidate)
	recruitmentGroup.PUT("/candidates/:id", recruitmentHandler.UpdateCandidate)
	recruitmentGroup.GET("/positions", recruitmentHandler.ListPositions)
	recruitmentGroup.POST("/positions", recruitmentHandler.CreatePosition)
	recruitmentGroup.PUT("/positions/:id", recruitmentHandler.UpdatePosition)
	recruitmentGroup.GET("/merge-events", recruitmentHandler.ListMergeEvents)
	recruitmentGroup.POST("/candidates/:id/merge", recruitmentHandler.MergeCandidate)
	recruitmentGroup.GET("/candidates/:id/matches", recruitmentHandler.CandidateMatches)
	recruitmentGroup.GET("/positions/:id/matches", recruitmentHandler.PositionMatches)

	recruitmentGroup.POST("/imports", recruitmentHandler.CreateImportJob)
	recruitmentGroup.GET("/imports/:id", recruitmentHandler.GetImportJob)
	recruitmentGroup.POST("/imports/:id/items/:item/commit", recruitmentHandler.CommitImportItem)
}
