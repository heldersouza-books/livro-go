package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"go.opentelemetry.io/otel"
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

func manipuladorPedido(
	w http.ResponseWriter, r *http.Request,
) {
	ctx := r.Context()
	ctx, span := tracer.Start(ctx, "processar-pedido")
	defer span.End()

	var pedido struct {
		Cliente string  `json:"cliente"`
		Valor   float64 `json:"valor"`
	}
	if err := json.NewDecoder(r.Body).
		Decode(&pedido); err != nil {
		http.Error(w, "json invalido", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":"processado",`+
		`"pedidoID":1,"cliente":"%s"}`,
		pedido.Cliente)
}

func main() {
	tp, err := initTracer("servico-pedidos")
	if err != nil {
		log.Fatal("erro ao inicializar tracer", err)
	}
	defer tp.Shutdown(context.Background())

	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}

	http.HandleFunc("/pedido", manipuladorPedido)

	slog.Info("servico-pedidos iniciado", "porta", porta)
	if err := http.ListenAndServe(
		":"+porta, nil,
	); err != nil {
		log.Fatal("erro ao iniciar servidor", err)
	}
}
