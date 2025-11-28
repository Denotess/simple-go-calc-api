package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PageData struct {
	Result int
}

func main() {

	// gin router with default middleware
	r := gin.Default()
	r.LoadHTMLGlob("templates/*")

	r.GET("/index", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "Main website",
		})
	})

	// health endpoint GET
	r.GET("/ping", func(c *gin.Context) {
		// return JSON
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.POST("/index", func(c *gin.Context) {
		a, err1 := strconv.Atoi(c.PostForm("num1"))
		b, err2 := strconv.Atoi(c.PostForm("num2"))
		if err1 != nil || err2 != nil {
			c.HTML(http.StatusBadRequest, "index.html", gin.H{
				"error": "Invalid input, please enter valid numbers.",
			})
			return
		}

		result := a + b
		c.HTML(200, "index.html", gin.H{"result": result})
	})
	r.Run()
}
