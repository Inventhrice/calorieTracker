package controllers

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func initStaticRoutes(router *gin.Engine) {
	router.StaticFile("/", "/app/public/index.html")
	router.StaticFile("/favicon.ico", "/app/public/favicon.ico")
	router.StaticFile("/serviceworker.js", "/app/public/serviceworker.js")
	router.StaticFS("/assets", http.Dir("/app/public/assets"))
}

func InitRouter() *gin.Engine {
	router := gin.Default()
	router.GET("/api/settings", RefreshSettings)
	initStaticRoutes(router)

	router.POST("/login", Login)
	router.POST("/logout", CheckAuthenticated, Logout)

	authorizedRoutes := router.Group("/api", CheckAuthenticated)

	InitFoodDBApi(authorizedRoutes.Group("/foodDB"))
	InitEntriesApi(authorizedRoutes.Group("/entries"))
	InitWeightAPI(authorizedRoutes.Group("/weight"))
	InitProfileAPI(authorizedRoutes.Group("/profile"))
	InitGoalsAPI(authorizedRoutes.Group("/goals"))
	InitTemplateRoutes(authorizedRoutes.Group("/template"))

	return router
}

func Serve() {
	Settings = map[string]string{}
	router := InitRouter()
	router.Run()
}
