package rest

import (
	"context"
	"fmt"
	"github.com/go-chi/chi/v5"
	"middleman/streams/streamspb"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func RegisterGateway(ctx context.Context, mux *chi.Mux, grpcAddr string) error {
	const apiRoot = "/api/streams"

	// Create gateway with production-ready options
	gateway := runtime.NewServeMux(
		// Add custom error handler for better error responses
		runtime.WithErrorHandler(func(ctx context.Context, mux *runtime.ServeMux, marshaler runtime.Marshaler, w http.ResponseWriter, r *http.Request, err error) {
			// Custom error handling for production
			const fallback = `{"error": "internal server error"}`
			
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(runtime.HTTPStatusFromCode(grpc.Code(err)))
			
			if marshaler != nil {
				if err := marshaler.NewEncoder(w).Encode(map[string]interface{}{
					"error": grpc.ErrorDesc(err),
					"code":  grpc.Code(err).String(),
				}); err != nil {
					w.Write([]byte(fallback))
				}
			} else {
				w.Write([]byte(fallback))
			}
		}),
		// Add custom header matcher for authentication headers
		runtime.WithIncomingHeaderMatcher(func(header string) (string, bool) {
			canonical := http.CanonicalHeaderKey(header)
			if canonical == "Authorization" || canonical == "X-User-Id" || canonical == "X-Request-Id" {
				return canonical, true
			}
			return runtime.DefaultHeaderMatcher(header)
		}),
	)
	
	// Register the service handler with connection options
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(50*1024*1024), // 50MB max message size
			grpc.MaxCallSendMsgSize(50*1024*1024),
		),
	}
	
	err := streamspb.RegisterStreamsServiceHandlerFromEndpoint(ctx, gateway, grpcAddr, opts)
	if err != nil {
		return fmt.Errorf("failed to register gateway: %w", err)
	}

	// Production-ready middleware chain
	mux.Mount(apiRoot, gateway)

	return nil
}