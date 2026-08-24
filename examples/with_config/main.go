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
		c.String(200, "hello from ngrok-gin!")
	})

	config := ngrokgin.Config{
		URL: "testregion.ngrok.app",
	}

	if err := ngrokgin.Serve(context.Background(), router, config); err != nil {
		log.Fatal(err)
	}
}
