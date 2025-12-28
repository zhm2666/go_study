package upload

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func Upload(c *gin.Context) {
	//此处file为字段名
	file, _ := c.FormFile("file")
	dst := "upload_files/" + file.Filename
	c.SaveUploadedFile(file, dst)
	c.JSON(http.StatusOK, gin.H{
		"file": file.Filename,
	})
	return
}
func UploadMultiple(c *gin.Context) {
	form, _ := c.MultipartForm()
	//此处files为字段名
	files := form.File["files"]
	fileNames := make([]string, len(files))
	for i := 0; i < len(files); i++ {
		file := files[i]
		dst := "upload_files/" + file.Filename
		c.SaveUploadedFile(file, dst)
		fileNames[i] = file.Filename
	}
	c.JSON(http.StatusOK, gin.H{
		"files": fileNames,
	})
	return
}
