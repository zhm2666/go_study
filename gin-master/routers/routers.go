package routers

import (
	"gin/middleware"
	"github.com/gin-gonic/gin"
)

func InitRouters(r *gin.Engine) {
	api := r.Group("/api")
	api.Use(middleware.Cors(), middleware.Auth())
	initCourse(api)
	initUser(api)
	initUpload(api)

	notAuthApi := r.Group("/api")
	notAuthApi.Use(middleware.Cors())
	initLogin(notAuthApi)
}
