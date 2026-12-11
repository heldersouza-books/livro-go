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

func initTracer() (*sdktrace.TracerProvider, error) {
	exporter, err := otlptracehttp.New(context.Background())
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName("servico-b"),
		)),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	tracer = tp.Tracer("servico-b")
	return tp, nil
}

func main() {
	tp, err := initTracer()
	if err != nil {
		log.Fatal("erro ao inicializar tracer", err)
	}
	defer tp.Shutdown(context.Background())

	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8082"
	}

	http.HandleFunc("/processar",
		func(w http.ResponseWriter, r *http.Request) {
			// Extrai o traceparent do cabecalho:
			// sem isso, B comeca um trace novo.
			ctx := otel.GetTextMapPropagator().Extract(
				r.Context(),
				propagation.HeaderCarrier(r.Header))
			ctx, span := tracer.Start(ctx,
				"servico_b.processar")
			defer span.End()

			span.SetAttributes(
				attribute.String("servico", "b"))

			traceID := trace.SpanFromContext(ctx).
				SpanContext().TraceID().String()
			slog.Info("processar iniciado",
				"trace_id", traceID)

			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintln(w, `{"status":"processado","servico":"b"}`)
		})

	slog.Info("servico B iniciado", "porta", porta)
	if err := http.ListenAndServe(":"+porta, nil); err != nil {
		log.Fatal("erro ao iniciar servidor", err)
	}
}
