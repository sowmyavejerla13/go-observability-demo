package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/sowmyavejerla13/go-observability-demo/internal/tracing"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func main() {
	ctx := context.Background()

	shutdown, err := tracing.Init(ctx, "order-service")
	if err != nil {
		log.Fatal(err)
	}
	defer shutdown(ctx)

	r := gin.Default()

	r.Use(otelgin.Middleware("order-service"))

	r.POST("/process", func(c *gin.Context) {
	log.Println("traceparent:", c.GetHeader("traceparent"))

	c.JSON(200, gin.H{
		"status": "processed",
	})
})

	log.Println("Order service running on :8082")
	r.Run(":8082")
}