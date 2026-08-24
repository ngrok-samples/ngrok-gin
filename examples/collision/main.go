package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	ngrokgin "github.com/ngrok-samples/ngrok-gin"
)

func main() {
	err := ngrokgin.ServeMany(context.Background(), []ngrokgin.Endpoint{
		{Router: gin.New(), Config: ngrokgin.Config{URL: "porttest.ngrok.app"}},
		{Router: gin.New(), Config: ngrokgin.Config{URL: "porttest.ngrok.app"}},
	})
	if err != nil {
		log.Fatal(err)
	}
}
