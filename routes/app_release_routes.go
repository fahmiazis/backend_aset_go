package routes

import (
	"backend-go/controllers"
	"backend-go/middleware"

	"github.com/gin-gonic/gin"
)

func SetupAppReleaseRoutes(rg *gin.RouterGroup) {
	releases := rg.Group("/app-releases")

	// Unduhan APK dibuka di browser HP (tanpa token)
	releases.GET("/:id/download", controllers.DownloadAppRelease)

	authed := releases.Group("")
	authed.Use(middleware.AuthMiddleware())
	{
		// dicek app mobile setiap dibuka
		authed.GET("/latest", controllers.GetLatestAppRelease)
		authed.GET("", controllers.GetAppReleases)
		authed.POST("", middleware.RequireRole("admin"), controllers.CreateAppRelease)
		authed.DELETE("/:id", middleware.RequireRole("admin"), controllers.DeleteAppRelease)
	}
}
