package http

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/wyw14/cry036/internal/application"
	"github.com/wyw14/cry036/internal/domain"
	"github.com/wyw14/cry036/internal/middleware"
	"go.uber.org/zap"
	"net/http"
)

type publishRequest struct {
	Category string `json:"category" validate:"required"`
	Scene    string `json:"scene" validate:"required,oneof=category detail search mobile desktop"`
	AssetID  string `json:"asset_id" validate:"required"`
	Version  uint64 `json:"version"`
}

func NewRouter(app *application.CoverGovernance, log *zap.Logger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestID(), middleware.SecurityHeaders())
	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/readyz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })
	v := validator.New()
	api := r.Group("/api/v1")
	api.POST("/covers/publish", func(c *gin.Context) {
		var req publishRequest
		if c.ShouldBindJSON(&req) != nil || v.Struct(req) != nil {
			c.JSON(422, gin.H{"code": "VALIDATION_FAILED", "message": "请求字段不合法", "request_id": c.GetString("request_id")})
			return
		}
		asset := domain.Asset{ID: req.AssetID, AllowedScenes: map[string]bool{req.Scene: true}, Copyright: "demo"}
		slot, err := app.Publish(c, req.Category, req.Scene, asset, req.Version)
		if err != nil {
			log.Info("publish rejected", zap.Error(err))
			c.JSON(409, gin.H{"code": "COVER_CONFLICT", "message": err.Error(), "request_id": c.GetString("request_id")})
			return
		}
		c.JSON(200, slot)
	})
	return r
}
