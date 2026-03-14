package routes

import (
	"fmt"
	"path/filepath"
	"shortener/internal/dbhandler"
	"strings"

	"github.com/gin-gonic/gin"
)

func InsertUrl(c *gin.Context) {
	longUrl := c.Query("url")
	if len(longUrl) <= 0 {
		c.JSON(400, gin.H{
			"error": "Parameter 'url' Is Missing!",
		})
		return
	}
	if !strings.HasPrefix(longUrl, "http") {
		c.JSON(400, gin.H{
			"error": "Send A Valid Url! Example: https://google.com",
		})
		return
	}
	shortUrl, err := dbhandler.InsertUrl(longUrl)
	if err != nil {
		c.JSON(int(err.Code), gin.H{
			"error": err.Message,
		})
		return
	}
	urlCompleta := filepath.Join(string(c.Request.Host), shortUrl)
	c.JSON(200, gin.H{
		"ok": fmt.Sprintf("Your URL: %s", urlCompleta),
	})
}
