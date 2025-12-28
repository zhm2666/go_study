package user

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type user struct {
	Name  string `json:"name" binding:"required,alphaunicode"`
	Age   int    `json:"age" binding:"omitempty,number"`
	Phone string `json:"phone" binding:"omitempty,e164"`
	Email string `json:"email" binding:"omitempty,email"`
}

func Add(c *gin.Context) {
	req := &user{}
	err := c.ShouldBindJSON(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, req)
}

func Get(c *gin.Context) {
	id := c.Query("id")
	c.JSON(http.StatusOK, gin.H{
		"id": id,
	})
	return
}
