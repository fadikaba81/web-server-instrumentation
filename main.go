package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"go.opentelemetry.io/otel"
	otlptracehttp "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0" // version may vary
)

func initTrace(ctx context.Context) (func(context.Context) error, error) {

	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint("localhost:4318"),
		otlptracehttp.WithInsecure(),
	)

	if err != nil {
		log.Fatal(err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName("simple-http-server"),
		)),
	)

	otel.SetTracerProvider(tp)
	return tp.Shutdown, nil
}

func main() {

	ctx := context.Background()
	shutdown, err := initTrace(ctx)
	if err != nil {
		log.Fatalf("failed to initialize trace provider: %v", err)
	}

	defer func() {
		if err := shutdown(ctx); err != nil {
			log.Fatalf("failed to shutdown trace provider: %v", err)
		}
	}()

	tracer := otel.Tracer("simple-http_server")

	m, h, a, c := count(), count(), count(), count()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Main, Page! %d", m())
		_, span := tracer.Start(r.Context(), "Main Page")
		defer span.End()

	})

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, World! %d", h())

		_, span := tracer.Start(r.Context(), "Hello Page")
		defer span.End()

	})
	http.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "About Page %d", a())

		_, span := tracer.Start(r.Context(), "About Page")
		defer span.End()
	})
	http.HandleFunc("/contact", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Contact Page %d", c())
		_, span := tracer.Start(r.Context(), "Hello Page")
		defer span.End()

	})

	http.ListenAndServe(":8080", nil)
}

func count() func() int {
	i := 0
	return func() int {
		i++
		return i
	}
}
