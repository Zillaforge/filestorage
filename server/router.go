package server

import (
	cnt "filestorage/constants"
	"filestorage/eventpublish"
	mid "filestorage/middlewares/api"
	"path"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	tkMid "github.com/Zillaforge/toolkits/middleware"
	"github.com/Zillaforge/toolkits/mviper"
)

func router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	if mviper.GetBool("filestorage.developer") {
		gin.SetMode(gin.DebugMode)
	}
	router := gin.New()
	router.UseRawPath = true
	router.UnescapePathValues = false
	router.Use(mid.GinLogger)
	router.Use(cors.New(cors.Config{
		AllowOrigins:     mviper.GetStringSlice("filestorage.http.access_control.allow_origins"),
		AllowMethods:     mviper.GetStringSlice("filestorage.http.access_control.allow_methods"),
		AllowHeaders:     mviper.GetStringSlice("filestorage.http.access_control.allow_headers"),
		ExposeHeaders:    mviper.GetStringSlice("filestorage.http.access_control.expose_headers"),
		AllowCredentials: mviper.GetBool("filestorage.http.access_control.allow_credentials"),
	}))

	router.Use(mid.APIOperationMiddleware, tkMid.RequestIDGenerator, mid.SetExtraHeaders)
	// Base Path: /fs/api/v1
	rootRG := router.Group(path.Join(cnt.APIPrefix, cnt.APIVersion))
	eventpublish.EnableHTTPRouters(rootRG)

	return router
}
