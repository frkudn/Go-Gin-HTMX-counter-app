package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Tell Gin where your templates are
	r.LoadHTMLGlob("templates/*")

	count := 0

	// Initial Load: Renders the WHOLE page
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "full_page", gin.H{
			"Count": count,
		})
	})

	// HTMX Update: Renders ONLY the partial snippet
	r.POST("/increment", func(c *gin.Context) {
		count++
		
		// IMPORTANT: We only render the "counter_partial" block. 
		// HTMX takes this small bit of HTML and swaps it into the target div.
		c.HTML(http.StatusOK, "counter_partial", gin.H{
			"Count": count,
		})
	})

	r.Run(":7000")
}


