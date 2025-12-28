package routers

import (
	"gin/course"
	"github.com/gin-gonic/gin"
)

func initCourse(group *gin.RouterGroup) {
	v1 := group.Group("/v1")
	{
		// 路径携带参数
		v1.GET("/course/:id", course.Get)
		v1.POST("/course", course.Add)
		v1.PUT("/course", course.Edit)
		v1.DELETE("/course", course.Delete)

	}
}
