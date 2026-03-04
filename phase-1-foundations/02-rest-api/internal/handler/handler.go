package handler

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/hyunseung1119/backend-phase1/internal/model"
	"github.com/hyunseung1119/backend-phase1/internal/service"
)

// Handler is the HTTP layer — translates HTTP requests to service calls.
type Handler struct {
	eventSvc *service.EventService
}

func NewHandler(eventSvc *service.EventService) *Handler {
	return &Handler{eventSvc: eventSvc}
}

// SetupRouter configures all routes and middleware.
func (h *Handler) SetupRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()

	// 미들웨어
	r.Use(gin.Recovery())
	r.Use(requestLogger())
	r.Use(cors())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().UTC(),
		})
	})

	// API v1
	v1 := r.Group("/api/v1")
	{
		events := v1.Group("/events")
		{
			events.POST("", h.CreateEvent)
			events.GET("", h.ListEvents)
			events.GET("/:id", h.GetEvent)
			events.PUT("/:id", h.UpdateEvent)
			events.DELETE("/:id", h.DeleteEvent)
		}
	}

	return r
}

// requestLogger logs each request with duration.
func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		duration := time.Since(start)
		statusCode := c.Writer.Status()

		log.Printf("%s %s %d %s",
			c.Request.Method, path, statusCode, duration)
	}
}

// cors adds CORS headers.
func cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// respondError sends a structured error response.
func respondError(c *gin.Context, appErr *model.AppError) {
	c.JSON(appErr.Code, appErr)
}
