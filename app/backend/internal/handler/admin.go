package handler

import (
	"api/internal/frameworks/obj"
	"api/internal/frameworks/realtime"
	"net/http"

	"github.com/cockroachdb/errors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TODO: it's a private controller, In Kubernetes, requests should be controllable.
type adminController struct {
	logger  *zap.Logger
	manager *obj.Manager
}

func (c *adminController) Register(rg *gin.RouterGroup) {
	// health endpoints (K8s)
	rg.GET("/healthz", c.Healthz)
	rg.GET("/readyz", c.Readyz)
	rg.GET("/livez", c.Livez)
	rg.POST("/shutdown", c.shutdown)
	rg.GET("/cert", c.getCertHash)
}

func (a *adminController) shutdown(c *gin.Context) {
	defer a.manager.Shutdown("close by api")
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (*adminController) Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (*adminController) Readyz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}

func (*adminController) Livez(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "alive"})
}

func (a *adminController) getCertHash(ctx *gin.Context) {
	servers := a.manager.FindServers(func(s obj.Server) bool {
		return s.Name() == realtime.ServerName
	})
	if len(servers) == 0 {
		ctx.AbortWithError(http.StatusInternalServerError, errors.New("lost realtime server"))
		return
	}
	server, ok := servers[0].(*realtime.Server)
	if !ok {
		ctx.AbortWithError(http.StatusInternalServerError, errors.New("unexpected realtime server type"))
		return
	}
	if hash, ok := server.CertHash(); ok {
		ctx.String(http.StatusOK, hash)
	} else {
		ctx.AbortWithError(http.StatusNotFound, errors.Errorf("transport %q has no certificate hash", server.TransportName()))
	}
}

func NewAdminController(logger *zap.Logger, m *obj.Manager) *adminController {
	return &adminController{
		logger:  logger,
		manager: m,
	}
}
