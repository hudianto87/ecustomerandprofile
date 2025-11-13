package infrastructureutilities

import (
	applicationmodel "E-CustomerAndProfile-Service/application/model"
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

func ConstructNewBackgroundContext(ctx context.Context) context.Context {
	// Use the global TracerProvider.
	tr := otel.Tracer("infrastructureutilities-ConstructNewBackgroundContext()")
	ctx, span := tr.Start(ctx, "ConstructNewBackgroundContext")
	defer span.End()

	correlationID := ""
	if v := ctx.Value("CorrelationID"); v != nil {
		correlationID = v.(string)
	}
	tenantCode := ""
	if v := ctx.Value("TenantCode"); v != nil {
		tenantCode = v.(string)
	}

	newCtx := context.Background()
	newCtx = context.WithValue(newCtx, "CorrelationID", correlationID)
	newCtx = context.WithValue(newCtx, "TenantCode", tenantCode)

	var spanContextConfig trace.SpanContextConfig
	spanContextConfig.TraceID = span.SpanContext().TraceID()
	spanContextConfig.SpanID = span.SpanContext().SpanID()
	spanContextConfig.TraceFlags = 01
	spanContextConfig.Remote = false
	spanContext := trace.NewSpanContext(spanContextConfig)

	requestContext := trace.ContextWithSpanContext(newCtx, spanContext)

	return requestContext
}

func ConstructNewRequestContext(auditInfo applicationmodel.AuditInfo) (context.Context, error) {
	ctx := context.WithValue(context.TODO(), "CorrelationID", auditInfo.CorrelationID)
	ctx = context.WithValue(ctx, "TenantCode", auditInfo.TenantCode)

	var traceID trace.TraceID
	traceID, err := trace.TraceIDFromHex(auditInfo.TraceID)
	if err != nil {
		return ctx, err
	}
	var spanID trace.SpanID
	spanID, err = trace.SpanIDFromHex(auditInfo.SpanID)
	if err != nil {
		return ctx, err
	}
	var spanContextConfig trace.SpanContextConfig
	spanContextConfig.TraceID = traceID
	spanContextConfig.SpanID = spanID
	spanContextConfig.TraceFlags = 01
	spanContextConfig.Remote = false
	spanContext := trace.NewSpanContext(spanContextConfig)

	requestContext := trace.ContextWithSpanContext(ctx, spanContext)

	return requestContext, err
}
