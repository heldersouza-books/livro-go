package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"
)

var tracer trace.Tracer

func initTracer(
	nomeServico string,
) (*sdktrace.TracerProvider, error) {
	exporter, err := otlptracehttp.New(context.Background())
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(nomeServico),
		)),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	tracer = tp.Tracer(nomeServico)
	return tp, nil
}

func manipuladorEstoque(
	w http.ResponseWriter, r *http.Request,
) {
	ctx := r.Context()
	ctx, span := tracer.Start(ctx, "reservar-estoque")
	defer span.End()

	span.SetAttributes(
		attribute.String("servico", "estoque"))

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, `{"status":"estoque-reservado"}`)
}

func main() {
	tp, err := initTracer("servico-estoque")
	if err != nil {
		log.Fatal("erro ao inicializar tracer", err)
	}
	defer tp.Shutdown(context.Background())

	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8082"
	}

	http.HandleFunc(
		"/reservar-estoque", manipuladorEstoque)

	slog.Info("servico-estoque iniciado", "porta", porta)
	if err := http.ListenAndServe(
		":"+porta, nil,
	); err != nil {
		log.Fatal("erro ao iniciar servidor", err)
	}
}
