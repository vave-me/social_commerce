package main

import (
	"database/sql"

	_ "github.com/jackc/pgx/v4/stdlib"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"middleman/internal/config"
	"middleman/internal/system"
	"middleman/internal/web"
	"middleman/tickets"
	"middleman/tickets/migrations"
	"net/http"
	"os"
	"time"
)

func main() {
	// Configure zerolog for console output
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

	if err := run(); err != nil {
		log.Fatal().Err(err).Msg("tickets service exited abnormally")
	}
}

// AI ADD PRODUCT BASE ON THIS IMAGE
func run() (err error) {
	log.Info().Msg("initializing tickets service")

	var cfg config.AppConfig
	cfg, err = config.InitConfig()
	publicMethods := []string{
		"/ticketspb.TicketsService/GetTickets",
		"/ticketspb.TicketsService/GetTicketsWithFilters",
		"/ticketspb.TicketsService/GetTicketsByCategory",
		"/ticketspb.TicketsService/GetTicketsByCategorySlug",
		"/ticketspb.TicketsService/GetTicket",
		"/ticketspb.TicketsService/GetVariants",
		"/ticketspb.TicketsService/GetPublicCatalog",
		// Add other public methods if any
	}
	if err != nil {
		log.Error().Err(err).Msg("failed to initialize config")
		return err
	}

	log.Info().Msg("creating system instance")
	s, err := system.NewSystem(cfg, publicMethods)
	if err != nil {
		log.Error().Err(err).Msg("failed to create system")
		return err
	}
	defer func(db *sql.DB) {
		log.Info().Msg("closing database connection")
		if err = db.Close(); err != nil {
			log.Error().Err(err).Msg("failed to close database")
			return
		}
	}(s.DB())
	log.Info().Msg("running database migrations")
	if err = s.MigrateDB(migrations.FS); err != nil {
		log.Error().Err(err).Msg("failed to migrate database")
		return err
	}
	log.Info().Msg("database migrations completed successfully")
	log.Info().Msg("mounting web UI")
	s.Mux().Mount("/", http.FileServer(http.FS(web.WebUI)))

	log.Info().Msg("initializing tickets module")
	// call the module composition root
	if err = tickets.Root(s.Waiter().Context(), s); err != nil {
		log.Error().Err(err).Msg("failed to initialize tickets module")
		return err
	}

	log.Info().
		Str("nats_url", cfg.Nats.URL).
		Msg("tickets service started successfully")
	defer log.Info().Msg("tickets service stopped")

	log.Info().Msg("starting service components")
	s.Waiter().Add(
		s.WaitForWeb,
		s.WaitForRPC,
		s.WaitForStream,
	)

	// go func() {
	// 	for {
	// 		var mem runtime.MemStats
	// 		runtime.ReadMemStats(&mem)
	// 		m.logger.Debug().Msgf("Alloc = %v  TotalAlloc = %v  Sys = %v  NumGC = %v", mem.Alloc/1024, mem.TotalAlloc/1024, mem.Sys/1024, mem.NumGC)
	// 		time.Sleep(10 * time.Second)
	// 	}
	// }()

	log.Info().Msg("waiting for service shutdown")
	err = s.Waiter().Wait()
	if err != nil {
		log.Error().Err(err).Msg("service shutdown with error")
	} else {
		log.Info().Msg("service shutdown completed successfully")
	}
	return err
}
