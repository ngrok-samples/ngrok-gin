package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	ngrokgin "github.com/ngrok-samples/ngrok-gin"
)

func main() {
	router := gin.Default()
	router.GET("/", func(c *gin.Context) {
		c.String(200, "hello")
	})

	if err := ngrokgin.Serve(context.Background(), router, ngrokgin.Config{}); err != nil {
		log.Fatal(err)
	}
}
