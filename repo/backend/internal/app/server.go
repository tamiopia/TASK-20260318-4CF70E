package app

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/yoni/pharma-compliance-platform/internal/admin"
	"github.com/yoni/pharma-compliance-platform/internal/audit"
	"github.com/yoni/pharma-compliance-platform/internal/auth"
	"github.com/yoni/pharma-compliance-platform/internal/config"
	"github.com/yoni/pharma-compliance-platform/internal/db"
	"github.com/yoni/pharma-compliance-platform/internal/files"
	apphttp "github.com/yoni/pharma-compliance-platform/internal/http"
	"github.com/yoni/pharma-compliance-platform/internal/recruitment"
)

type Runtime struct {
	Server *gin.Engine
	DB     *db.DB
}

func Bootstrap(ctx context.Context, cfg config.Config) (*Runtime, error) {
	database, err := db.Open(cfg)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := database.Migrate(cfg.MigrationsDir); err != nil {
		database.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	authService := auth.NewService(database, cfg)
	if err := authService.Seed(ctx); err != nil {
		database.Close()
		return nil, fmt.Errorf("seed phase 1 data: %w", err)
	}
	recruitmentService := recruitment.NewService(database)
	if err := recruitmentService.Seed(ctx); err != nil {
		database.Close()
		return nil, fmt.Errorf("seed recruitment data: %w", err)
	}
	adminService := admin.NewService(database)
	filesService := files.NewService(database.SQL, cfg.StorageRoot)
	auditRepo := audit.NewRepository(database.SQL)
	auditService := audit.NewService(auditRepo)

	server := apphttp.NewRouter(apphttp.Dependencies{
		Config:             cfg,
		DB:                 database,
		AuthService:        authService,
		AdminService:       adminService,
		RecruitmentService: recruitmentService,
		FilesService:       filesService,
		AuditService:        auditService,
	})

	return &Runtime{
		Server: server,
		DB:     database,
	}, nil
}
