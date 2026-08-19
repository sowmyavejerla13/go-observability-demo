# OpenTelemetry Implementation Guide

## Overview

This project demonstrates distributed tracing across two Go services using OpenTelemetry and Jaeger.

The request flow is:

Client → API Service → Order Service → Jaeger

The API Service runs on port `8080` and the Order Service runs on port `8082`.

## Project Structure

```text
go-observability-demo/
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── order-service/
│       └── main.go
├── internal/
│   ├── handler/
│   └── tracing/
│       └── tracing.go
├── go.mod
├── go.sum
├── README.md
└── IMPLEMENTATION.md
````

## 1. OpenTelemetry Dependencies

OpenTelemetry packages were added to the project for tracing and instrumentation.

The main packages used are:

* OpenTelemetry SDK
* OTLP gRPC exporter
* Gin instrumentation
* HTTP client instrumentation

Dependencies were updated using:

```powershell
go mod tidy
```

The project was verified using:

```powershell
go test ./...
```

## 2. Tracing Package

A reusable tracing package was created under:

```text
internal/tracing/tracing.go
```

The tracing package is responsible for initializing OpenTelemetry for each service.

It performs the following:

* Creates the OTLP gRPC exporter.
* Creates the tracer provider.
* Configures the service name.
* Registers the tracer provider.
* Configures W3C trace context propagation.
* Returns a shutdown function.

Each service initializes tracing with its own service name.

For the API Service:

```go
tracing.Init(ctx, "api-service")
```

For the Order Service:

```go
tracing.Init(ctx, "order-service")
```

## 3. Service Name

The OpenTelemetry resource is configured with the service name:

```go
resource.NewSchemaless(
    attribute.String("service.name", serviceName),
)
```

This allows Jaeger to identify the services correctly.

Instead of displaying:

```text
unknown_service:api.exe
```

Jaeger displays:

```text
api-service
```

and:

```text
order-service
```

## 4. OTLP Exporter

The project uses the OTLP gRPC exporter:

```go
exporter, err := otlptracegrpc.New(ctx)
```

Jaeger receives the traces through the OTLP gRPC endpoint:

```text
http://localhost:4317
```

The endpoint is configured using:

```powershell
$env:OTEL_EXPORTER_OTLP_ENDPOINT="http://localhost:4317"
```

The HTTP endpoint is used because the local Jaeger setup does not use TLS.

## 5. Gin Instrumentation

Both services use OpenTelemetry Gin middleware.

API Service:

```go
r.Use(otelgin.Middleware("api-service"))
```

Order Service:

```go
r.Use(otelgin.Middleware("order-service"))
```

This automatically creates spans for incoming HTTP requests.

For example, the API request creates:

```text
api-service POST /orders
```

and the Order Service creates:

```text
order-service POST /process
```

## 6. API Service

The API Service exposes:

```text
POST /orders
```

When an order request is received, the API Service creates a custom business span called:

```text
process-order
```

The span is created using:

```go
tracer := otel.Tracer("api-service")

ctx, span := tracer.Start(
    c.Request.Context(),
    "process-order",
)
defer span.End()
```

The API Service then calls the Order Service.

The Order Service endpoint is:

```text
http://localhost:8082/process
```

## 7. HTTP Client Instrumentation

The API Service uses OpenTelemetry HTTP instrumentation:

```go
client := http.Client{
    Transport: otelhttp.NewTransport(http.DefaultTransport),
}
```

The outgoing HTTP request uses the current request context:

```go
req, err := http.NewRequestWithContext(
    c.Request.Context(),
    http.MethodPost,
    "http://localhost:8082/process",
    nil,
)
```

This allows OpenTelemetry to create an HTTP client span and propagate the trace context to the Order Service.

## 8. Trace Context Propagation

Distributed tracing requires the trace context to be passed from one service to another.

The project configures the W3C Trace Context propagator:

```go
otel.SetTextMapPropagator(
    propagation.NewCompositeTextMapPropagator(
        propagation.TraceContext{},
        propagation.Baggage{},
    ),
)
```

The trace context is propagated using the HTTP `traceparent` header.

The flow is:

```text
API Service
    |
    | traceparent
    v
Order Service
```

Initially, the Order Service was receiving an empty `traceparent` header.

After configuring the global propagator, the trace context was successfully passed to the Order Service.

This allowed both services to appear under the same Trace ID.

## 9. Order Service

The Order Service runs on:

```text
localhost:8082
```

It exposes:

```text
POST /process
```

The service uses:

```go
r.Use(otelgin.Middleware("order-service"))
```

The incoming trace context is automatically extracted by the OpenTelemetry middleware.

The resulting span is:

```text
order-service POST /process
```

## 10. Jaeger Setup

Jaeger is used to receive and visualize the traces.

The required ports are:

```text
16686 - Jaeger UI
4317  - OTLP gRPC
```

Jaeger UI:

```text
http://localhost:16686
```

If Jaeger is not already running, it can be started using:

```bash
docker run -d \
  --name jaeger \
  -p 16686:16686 \
  -p 4317:4317 \
  jaegertracing/all-in-one:latest
```

## 11. Running the API Service

Open a terminal in the project root and run:

```powershell
$env:OTEL_EXPORTER_OTLP_ENDPOINT="http://localhost:4317"
go run ./cmd/api
```

The API Service starts on:

```text
http://localhost:8080
```

## 12. Running the Order Service

Open a second terminal and run:

```powershell
$env:OTEL_EXPORTER_OTLP_ENDPOINT="http://localhost:4317"
go run ./cmd/order-service
```

The Order Service starts on:

```text
http://localhost:8082
```

Both services need to be running at the same time.

## 13. Testing

The API health endpoint can be tested using:

```powershell
curl.exe http://localhost:8080/health
```

Expected response:

```json
{
  "status": "ok"
}
```

To test the distributed request:

```powershell
curl.exe -X POST http://localhost:8080/orders
```

Expected response:

```json
{
  "status": "processed"
}
```

This request triggers the complete API → Order Service flow.

## 14. Viewing the Trace

Open Jaeger:

```text
http://localhost:16686
```

Select the `api-service` service and search for the latest trace.

The final trace contains:

```text
api-service POST /orders
    |
    +-- process-order
    |
    +-- api-service HTTP POST
            |
            +-- order-service POST /process
```

The API Service and Order Service appear under the same distributed trace.

## 15. Issues Encountered During Implementation

### Unknown Service Name

Initially Jaeger displayed:

```text
unknown_service:api.exe
```

The service name was not configured in the OpenTelemetry resource.

This was fixed by adding:

```go
attribute.String("service.name", serviceName)
```

The service was then displayed correctly as:

```text
api-service
```

### OTLP TLS Error

Initially the application reported:

```text
tls: first record does not look like a TLS handshake
```

The local Jaeger OTLP endpoint was running without TLS.

The exporter endpoint was therefore configured as:

```text
http://localhost:4317
```

instead of using a TLS connection.

### Separate Traces

Initially the API Service and Order Service appeared as separate traces.

The Order Service was receiving an empty trace context.

The issue was fixed by configuring the W3C Trace Context propagator:

```go
otel.SetTextMapPropagator(
    propagation.NewCompositeTextMapPropagator(
        propagation.TraceContext{},
        propagation.Baggage{},
    ),
)
```

After restarting both services, the trace context was successfully propagated.

The two services then appeared in the same distributed trace.

## 16. Final Result

The final implementation successfully demonstrates distributed tracing across two Go services.

A single request flows through:

```text
Client
  |
  v
API Service
  |
  | HTTP + traceparent
  v
Order Service
  |
  v
OpenTelemetry
  |
  v
Jaeger
```

The final Jaeger trace contains:

```text
api-service POST /orders
    |
    +-- process-order
    |
    +-- api-service HTTP POST
            |
            +-- order-service POST /process
```

This demonstrates the core OpenTelemetry concepts used in a distributed Go application:

* OpenTelemetry SDK initialization
* Service identification
* HTTP instrumentation
* Custom business spans
* OTLP trace export
* W3C trace context propagation
* Distributed tracing
* Jaeger visualization

```
