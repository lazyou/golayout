package router

import (
	"github.com/gin-gonic/gin"
	"golayout/internal/container"
	"golayout/internal/controller"
	"golayout/internal/middleware"
)

type Router struct {
	container  *container.Container
	middleware *middleware.Middleware
	controller *controller.Controller
}

func New(container *container.Container, middleware *middleware.Middleware) *Router {
	return &Router{
		container:  container,
		middleware: middleware,
		controller: controller.New(container),
	}
}

// Registry initialize routing information
func (r *Router) Registry() *gin.Engine {
	app := gin.New()
	app.ForwardedByClientIP = true
	app.RemoteIPHeaders = []string{"X-Forwarded-For", "X-Real-IP"}
	app.Use(gin.Recovery())
	v1 := app.Group("/v1")
	{
		v1.GET("/report", r.controller.V1.DemoController.Report)

		// for local develop
		if r.container.Config.Server.RunMode == "debug" {
			v1.GET("/debug/report", r.controller.V1.DemoController.Report)
			v1.POST("/debug/report", r.controller.V1.DemoController.Report)
		}
	}

	app.NoRoute(func(c *gin.Context) {
		c.String(404, "404 page not found")
	})

	return app
}
