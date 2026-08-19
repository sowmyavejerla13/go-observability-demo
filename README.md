# Go Observability Demo

A simple distributed tracing project built with Go, OpenTelemetry, and Jaeger.

This project demonstrates how a request can be traced across multiple Go services and how trace context is propagated between services.

## Architecture

```text
Client
  |
  | POST /orders
  v
API Service (:8080)
  |
  | HTTP + Trace Context
  v
Order Service (:8082)
  |
  v
OpenTelemetry
  |
  v
Jaeger (:16686)