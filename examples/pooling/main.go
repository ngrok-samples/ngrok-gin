package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	ngrokgin "github.com/ngrok-samples/ngrok-gin"
)

func main() {
	appA := gin.Default()
	appA.GET("/", func(c *gin.Context) { c.String(200, "app A") })

	appB := gin.Default()
	appB.GET("/", func(c *gin.Context) { c.String(200, "app B") })

	err := ngrokgin.ServeMany(context.Background(), []ngrokgin.Endpoint{
		{Router: appA, Config: ngrokgin.Config{URL: "porttest.ngrok.app", Pooling: true}},
		{Router: appB, Config: ngrokgin.Config{URL: "porttest.ngrok.app", Pooling: true}},
	})
	if err != nil {
		log.Fatal(err)
	}
}
