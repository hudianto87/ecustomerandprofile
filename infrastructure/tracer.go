package infrastructure

import (
	infrastructureconfiguration "E-CustomerAndProfile-Service/infrastructure/configuration"
	"context"
	"fmt"
	"log"
	"strings"

	"time"

	texporter "github.com/GoogleCloudPlatform/opentelemetry-operations-go/exporter/trace"
	"go.opentelemetry.io/contrib/detectors/gcp"
	"go.opentelemetry.io/otel"

	//"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"

	stdout "go.opentelemetry.io/otel/exporters/stdout/stdouttrace"

	"go.opentelemetry.io/otel/exporters/jaeger"

	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

var TRACER = otel.Tracer(infrastructureconfiguration.ServiceName)
var TRACEPROVIDER *sdktrace.TracerProvider

func InitializeTracer() {
	if strings.TrimSpace(infrastructureconfiguration.TracingTool) == "" {
		fmt.Println("TracingTool is empty, skipping tracer initialization")
		return
	}

	ctx := context.Background()
	stdoutExporter, err := stdout.New(stdout.WithPrettyPrint())
	jaegerExporter, err := jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint(infrastructureconfiguration.JaegerEndpoint)))
	otlpTraceHttpExporterForAspecto, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint("collector.aspecto.io"),
		otlptracehttp.WithHeaders(map[string]string{"Authorization": infrastructureconfiguration.AspectoKey}))

	if err != nil {
		log.Fatal(err)
	}

	var tp *sdktrace.TracerProvider
	if strings.Contains(infrastructureconfiguration.TracingTool, "STDOUT") {
		tp = sdktrace.NewTracerProvider(
			sdktrace.WithSampler(sdktrace.AlwaysSample()),
			sdktrace.WithBatcher(stdoutExporter),
			sdktrace.WithResource(
				resource.NewWithAttributes(
					semconv.SchemaURL,
					semconv.ServiceNameKey.String(infrastructureconfiguration.ServiceName),
					attribute.String("environment", infrastructureconfiguration.Environment),
					attribute.String("module", infrastructureconfiguration.ModuleName),
				)),
		)
	}

	if strings.Contains(infrastructureconfiguration.TracingTool, "JAEGER") {
		tp = sdktrace.NewTracerProvider(
			sdktrace.WithSampler(sdktrace.AlwaysSample()),
			sdktrace.WithBatcher(jaegerExporter),
			sdktrace.WithResource(
				resource.NewWithAttributes(
					semconv.SchemaURL,
					semconv.ServiceNameKey.String(infrastructureconfiguration.ServiceName),
					attribute.String("environment", infrastructureconfiguration.Environment),
					attribute.String("module", infrastructureconfiguration.ModuleName),
				)),
		)
	}

	if infrastructureconfiguration.TracingTool == "GCP" && strings.TrimSpace(infrastructureconfiguration.GoogleCloudProject) != "" {
		// Initialize GCP Trace Exporter
		exporter, err := texporter.New(texporter.WithProjectID(infrastructureconfiguration.GoogleCloudProject))
		if err != nil {
			fmt.Println("Failed to create GCP Trace exporter:", err)
			return
		}

		// Identify your application using resource detection
		res, err := resource.New(ctx,
			// Use the GCP resource detector to detect information about the GCP platform
			resource.WithDetectors(gcp.NewDetector()),
			// Keep the default detectors
			resource.WithTelemetrySDK(),
			// Add your own custom attributes to identify your application
			resource.WithAttributes(
				semconv.ServiceNameKey.String(infrastructureconfiguration.ServiceName),
				attribute.String("environment", infrastructureconfiguration.Environment),
				attribute.String("module", infrastructureconfiguration.ModuleName),
			),
		)
		if err != nil {
			fmt.Println("Failed to create GCP tracer resource:", err)
			return
		}

		tp = sdktrace.NewTracerProvider(
			sdktrace.WithSampler(sdktrace.AlwaysSample()),
			sdktrace.WithBatcher(exporter),
			sdktrace.WithResource(res),
		)
		if tp == nil {
			fmt.Println("Failed to create GCP tracer provider:", err)
			return
		} else {
			fmt.Println("GCP Tracer Provider created successfully")
		}
	}

	if strings.Contains(infrastructureconfiguration.TracingTool, "STDOUT") && strings.Contains(infrastructureconfiguration.TracingTool, "JAEGER") {
		fmt.Println("infrastructureconfiguration.TracingTool CCC: ", infrastructureconfiguration.TracingTool)
		tp = sdktrace.NewTracerProvider(
			sdktrace.WithSampler(sdktrace.AlwaysSample()),
			sdktrace.WithBatcher(jaegerExporter),
			sdktrace.WithBatcher(stdoutExporter),
			sdktrace.WithResource(
				resource.NewWithAttributes(
					semconv.SchemaURL,
					semconv.ServiceNameKey.String(infrastructureconfiguration.ServiceName),
					attribute.String("environment", infrastructureconfiguration.Environment),
					attribute.String("module", infrastructureconfiguration.ModuleName),
				)),
		)
	}

	if strings.Contains(infrastructureconfiguration.TracingTool, "STDOUT") && strings.Contains(infrastructureconfiguration.TracingTool, "JAEGER") && strings.Contains(infrastructureconfiguration.TracingTool, "ASPECTO") {
		tp = sdktrace.NewTracerProvider(
			sdktrace.WithSampler(sdktrace.AlwaysSample()),
			sdktrace.WithBatcher(jaegerExporter),
			sdktrace.WithBatcher(otlpTraceHttpExporterForAspecto),
			sdktrace.WithBatcher(stdoutExporter),
			sdktrace.WithResource(
				resource.NewWithAttributes(
					semconv.SchemaURL,
					semconv.ServiceNameKey.String(infrastructureconfiguration.ServiceName),
					attribute.String("environment", infrastructureconfiguration.Environment),
					attribute.String("module", infrastructureconfiguration.ModuleName),
				)),
		)
	}

	if tp != nil {
		otel.SetTracerProvider(tp)
		otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

		// Test the tracer
		tr := tp.Tracer("InitializeTracer")
		_, span := tr.Start(context.Background(), "InitializeTracerSpan")
		span.AddEvent("Tracer initialized successfully")
		span.End()
	}
	TRACEPROVIDER = tp
}

func CloseTracer(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	// Cleanly shutdown and flush telemetry when the application exits.
	// Do not make the application hang when it is shutdown.
	ctx, cancel = context.WithTimeout(ctx, time.Second*5)
	defer cancel()
	if err := TRACEPROVIDER.Shutdown(ctx); err != nil {
		log.Fatal(err)
	}
}
