package main

import (
	"context"
	"fmt"
	"io"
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
			semconv.ServiceName("servico-a"),
		)),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	tracer = tp.Tracer("servico-a")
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
		porta = "8081"
	}

	http.HandleFunc("/processar",
		func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			ctx, span := tracer.Start(ctx,
				"servico_a.processar")
			defer span.End()

			span.SetAttributes(
				attribute.String("cliente", "Ana"))

			traceID := trace.SpanFromContext(ctx).
				SpanContext().TraceID().String()
			slog.Info("processar iniciado",
				"trace_id", traceID)

			req, err := http.NewRequestWithContext(ctx,
				"GET",
				"http://localhost:8082/processar",
				nil)
			if err != nil {
				http.Error(w, err.Error(),
					http.StatusInternalServerError)
				return
			}
			// Injeta o traceparent no cabecalho:
			// DefaultClient nao propaga sozinho.
			otel.GetTextMapPropagator().Inject(ctx,
				propagation.HeaderCarrier(req.Header))
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				http.Error(w, err.Error(),
					http.StatusInternalServerError)
				return
			}
			defer resp.Body.Close()
			io.Copy(io.Discard, resp.Body)

			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintln(w, `{"status":"processado","servico":"a"}`)
		})

	slog.Info("servico A iniciado", "porta", porta)
	if err := http.ListenAndServe(":"+porta, nil); err != nil {
		log.Fatal("erro ao iniciar servidor", err)
	}
}
