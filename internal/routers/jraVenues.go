package routers

import (
	"github.com/gin-gonic/gin"

	"jra/internal/handler"
)

func init() {
	apiV1RouterFns = append(apiV1RouterFns, func(group *gin.RouterGroup) {
		jraVenuesRouter(group, handler.NewJraVenuesHandler())
	})
}

func jraVenuesRouter(group *gin.RouterGroup, h handler.JraVenuesHandler) {
	g := group.Group("/jraVenues")

	// JWT authentication reference: https://go-sponge.com/component/transport/gin.html#jwt-authorization-middleware

	// All the following routes use jwt authentication, you also can use middleware.Auth(middleware.WithExtraVerify(fn))
	//g.Use(middleware.Auth())

	// If jwt authentication is not required for all routes, authentication middleware can be added
	// separately for only certain routes. In this case, g.Use(middleware.Auth()) above should not be used.

	g.POST("/", h.Create)          // [post] /api/v1/jraVenues
	g.DELETE("/:id", h.DeleteByID) // [delete] /api/v1/jraVenues/:id
	g.PUT("/:id", h.UpdateByID)    // [put] /api/v1/jraVenues/:id
	g.GET("/:id", h.GetByID)       // [get] /api/v1/jraVenues/:id
	g.POST("/list", h.List)        // [post] /api/v1/jraVenues/list
}
