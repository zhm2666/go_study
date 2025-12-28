package routers

import (
	"gin/upload"
	"github.com/gin-gonic/gin"
)

func initUpload(group *gin.RouterGroup) {
	v1 := group.Group("/v1")
	v1.POST("/upload", upload.Upload)
	v1.POST("/upload/mult", upload.UploadMultiple)
}
