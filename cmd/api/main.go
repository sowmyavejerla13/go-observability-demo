package main

import (
	"context"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"github.com/sowmyavejerla13/go-observability-demo/internal/tracing"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
)

func main() {
	ctx := context.Background()

	shutdown, err := tracing.Init(ctx, "api-service")
	if err != nil {
		log.Fatal(err)
	}
	defer shutdown(ctx)

	r := gin.Default()
	r.Use(otelgin.Middleware("api-service"))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	r.POST("/orders", func(c *gin.Context) {
	tracer := otel.Tracer("api-service")

	ctx, span := tracer.Start(c.Request.Context(), "process-order")
	defer span.End()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"http://localhost:8082/process",
		nil,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	client := http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "order service unavailable",
		})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to read response",
		})
		return
	}

	c.Data(resp.StatusCode, "application/json", body)
})
	
	
	log.Println("API running on :8080")
	r.Run(":8080")
}