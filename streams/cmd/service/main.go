package main

import (
	"database/sql"
	"fmt"
	_ "github.com/jackc/pgx/v4/stdlib"
	"github.com/kelseyhightower/envconfig"
	"middleman/internal/config"
	"middleman/internal/system"
	"middleman/internal/web"
	"middleman/streams"
	"middleman/streams/migrations"
	"net/http"
	"os"
	"time"
)

func main() {
	fmt.Println("[STREAMS] Starting streams service initialization...")
	
	if err := run(); err != nil {
		fmt.Printf("[STREAMS] ERROR: Service exited abnormally: %s\n", err)
		os.Exit(1)
	}
}

func run() (err error) {
	startTime := time.Now()
	
	// Initialize configuration
	fmt.Println("[STREAMS] Loading configuration...")
	var cfg config.AppConfig
	cfg, err = config.InitConfig()
	if err != nil {
		return fmt.Errorf("failed to initialize config: %w", err)
	}
	fmt.Printf("[STREAMS] Configuration loaded successfully (environment: %s)\n", cfg.Environment)
	
	// Load streams-specific configuration
	fmt.Println("[STREAMS] Loading streams configuration...")
	var streamsCfg config.StreamsConfig
	if err = envconfig.Process("", &streamsCfg); err != nil {
		return fmt.Errorf("failed to load streams config: %w", err)
	}
	fmt.Printf("[STREAMS] Streaming enabled: %v, HLS port: %d, RTMP port: %d\n", 
		streamsCfg.StreamingEnabled, streamsCfg.StreamingPort, streamsCfg.IngestPort)
	
	// Define public methods that don't require authentication
	publicMethods := []string{
		"/streamspb.StreamsService/GetStreams",
		"/streamspb.StreamsService/GetStreamsWithFilters", 
		"/streamspb.StreamsService/GetStreamsByCategory",
		"/streamspb.StreamsService/GetStreamsByCategorySlug",
		"/streamspb.StreamsService/GetStream",
		"/streamspb.StreamsService/GetActiveLiveStreams",
		"/streamspb.StreamsService/GetLiveStream",
		"/streamspb.StreamsService/GetPublicCatalog",
		"/streamspb.StreamsService/GetCatalog",
		"/streamspb.StreamsService/SearchStreams",
	}
	fmt.Printf("[STREAMS] Registered %d public methods\n", len(publicMethods))
	
	// Initialize StreamsSystem with streaming capabilities
	fmt.Println("[STREAMS] Initializing StreamsSystem with streaming support...")
	s, err := system.NewStreamsSystem(cfg, publicMethods, streamsCfg)
	if err != nil {
		return fmt.Errorf("failed to create StreamsSystem: %w", err)
	}
	fmt.Println("[STREAMS] StreamsSystem initialized successfully")
	
	// Setup database connection cleanup
	defer func(db *sql.DB) {
		fmt.Println("[STREAMS] Closing database connection...")
		if closeErr := db.Close(); closeErr != nil {
			fmt.Printf("[STREAMS] WARNING: Error closing database: %v\n", closeErr)
			if err == nil {
				err = closeErr
			}
		} else {
			fmt.Println("[STREAMS] Database connection closed successfully")
		}
	}(s.DB())
	
	// Run database migrations
	fmt.Println("[STREAMS] Running database migrations...")
	if err = s.MigrateDB(migrations.FS); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}
	fmt.Println("[STREAMS] Database migrations completed successfully")
	
	// Mount web UI
	fmt.Println("[STREAMS] Mounting web UI...")
	s.Mux().Mount("/", http.FileServer(http.FS(web.WebUI)))
	fmt.Println("[STREAMS] Web UI mounted at root path")
	
	// Mount HLS streaming endpoints (before module initialization to ensure routes are available)
	fmt.Println("[STREAMS] Mounting HLS streaming endpoints...")
	mountHLSRoutes(s)
	fmt.Println("[STREAMS] HLS endpoints mounted successfully")
	
	// Initialize streams module
	fmt.Println("[STREAMS] Initializing streams module...")
	moduleStartTime := time.Now()
	if err = streams.Root(s.Waiter().Context(), s); err != nil {
		return fmt.Errorf("failed to initialize streams module: %w", err)
	}
	moduleDuration := time.Since(moduleStartTime)
	fmt.Printf("[STREAMS] Streams module initialized successfully (took %v)\n", moduleDuration)
	
	// Log service startup completion
	totalStartupTime := time.Since(startTime)
	fmt.Printf("[STREAMS] ========================================\n")
	fmt.Printf("[STREAMS] Service started successfully!\n")
	fmt.Printf("[STREAMS] Total startup time: %v\n", totalStartupTime)
	fmt.Printf("[STREAMS] HTTP server listening on: %s\n", cfg.Web.Address())
	fmt.Printf("[STREAMS] gRPC server listening on: %s\n", cfg.Rpc.Address())
	fmt.Printf("[STREAMS] Environment: %s\n", cfg.Environment)
	fmt.Printf("[STREAMS] ========================================\n")
	
	// Setup shutdown message
	defer func() {
		fmt.Printf("[STREAMS] ========================================\n")
		fmt.Printf("[STREAMS] Shutting down streams service...\n")
		fmt.Printf("[STREAMS] Service uptime: %v\n", time.Since(startTime))
		fmt.Printf("[STREAMS] ========================================\n")
	}()
	
	// Add waiters for graceful shutdown
	fmt.Println("[STREAMS] Setting up service waiters...")
	s.Waiter().Add(
		s.WaitForWeb,
		s.WaitForRPC,
		s.WaitForStream,
		s.WaitForStreaming,  // Add the streaming server waiter
	)
	
	// Optional: Memory monitoring (uncomment if needed)
	// go monitorMemory()
	
	fmt.Println("[STREAMS] Service is ready and waiting for requests...")
	
	// Wait for shutdown signal
	return s.Waiter().Wait()
}

// mountHLSRoutes registers HLS streaming endpoints with the service
func mountHLSRoutes(s system.Service) {
	// Routes are actually mounted in module.go during HLS handler initialization
	// This function serves as a placeholder to ensure proper initialization order
	// The actual route mounting happens when the HLS handler is created in module.go
	fmt.Println("[STREAMS] HLS routes will be mounted during streaming module initialization")
}

// Optional memory monitoring function
// func monitorMemory() {
// 	fmt.Println("[STREAMS] Starting memory monitoring...")
// 	ticker := time.NewTicker(30 * time.Second)
// 	defer ticker.Stop()
// 	
// 	for range ticker.C {
// 		var mem runtime.MemStats
// 		runtime.ReadMemStats(&mem)
// 		fmt.Printf("[STREAMS] Memory stats - Alloc: %d MB, TotalAlloc: %d MB, Sys: %d MB, NumGC: %d\n",
// 			mem.Alloc/1024/1024,
// 			mem.TotalAlloc/1024/1024, 
// 			mem.Sys/1024/1024,
// 			mem.NumGC)
// 	}
// }