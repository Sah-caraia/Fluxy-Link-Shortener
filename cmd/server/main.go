package main

import (
	"fmt"
	"shortener/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.LoadHTMLGlob("./fallback/*.html")
	r.Static("./static", "./fallback")
	r.GET("/:url", routes.BaseRoute)
	r.POST("/post", routes.InsertUrl)
	r.NoRoute(func(c *gin.Context) {
		c.HTML(404, "index.html", nil)
	})




	url := "http://localhost:8080/"
	fmt.Printf("Rodando em: %s", url)
	r.Run("localhost:8080")
}
