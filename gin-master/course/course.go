package course

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type course struct {
	Name     string `form:"name" json:"name" binding:"required,alphaunicode"`
	Teacher  string `form:"teacher" json:"teacher" binding:"required,alphaunicode"`
	Duration int    `form:"duration" json:"duration" binding:"number"`
}

func Add(c *gin.Context) {
	req := &course{}
	err := c.ShouldBind(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	out := &AddCourseResponse{
		Name:     req.Name,
		Teacher:  req.Teacher,
		Duration: int32(req.Duration),
	}
	c.ProtoBuf(http.StatusOK, out)
	return
}

func Get(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"id": id,
	})
	return
}

func Edit(c *gin.Context) {
	req := &course{}
	err := c.Bind(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, req)
	return
}
func Delete(c *gin.Context) {
	id := c.Query("id")
	c.JSON(http.StatusOK, gin.H{
		"id": id,
	})
	return
}
