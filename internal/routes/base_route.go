package routes

import (
	"shortener/internal/dbhandler"

	"github.com/gin-gonic/gin"
)

func BaseRoute(c *gin.Context) {
	reqUrl := c.Param("url")
	if len(reqUrl) <= 0 {
		c.JSON(400, gin.H{
			"error": "invalid url",
		})
		return
	}
	shortUrl, err := dbhandler.GetLongURL(reqUrl)
	if err != nil {
		c.JSON(int(err.Code), gin.H{
			"error": err.Message,
		})
		return
	}
	c.Redirect(302, shortUrl)
}
