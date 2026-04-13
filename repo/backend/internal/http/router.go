package http

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"github.com/yoni/pharma-compliance-platform/internal/config"
)

func NewRouter(deps Dependencies) *gin.Engine {
	router := gin.Default()

	registerRoutes(router, deps)
	registerSPA(router, deps.Config)

	return router
}

func registerSPA(router *gin.Engine, cfg config.Config) {
	indexPath := filepath.Join(cfg.FrontendDist, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		router.NoRoute(func(c *gin.Context) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "frontend assets not available",
			})
		})
		return
	}

	router.Static("/assets", filepath.Join(cfg.FrontendDist, "assets"))
	router.StaticFile("/", indexPath)
	router.NoRoute(func(c *gin.Context) {
		c.File(indexPath)
	})
}
