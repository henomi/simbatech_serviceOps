package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/henomi/simbatech-serviceOps.git/internal/config"
	"github.com/henomi/simbatech-serviceOps.git/internal/database"
	"github.com/henomi/simbatech-serviceOps.git/internal/handler"
	"github.com/henomi/simbatech-serviceOps.git/internal/repository"
	"github.com/henomi/simbatech-serviceOps.git/internal/repository/memory"
	"github.com/henomi/simbatech-serviceOps.git/internal/repository/postgres"
	"github.com/henomi/simbatech-serviceOps.git/internal/server"
	"github.com/henomi/simbatech-serviceOps.git/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var (
		authRepo       repository.AuthRepository
		tenantRepo     repository.TenantRepository
		customerRepo   repository.CustomerRepository
		locationRepo   repository.LocationRepository
		assetRepo      repository.AssetRepository
		requestRepo    repository.ServiceRequestRepository
		workOrderRepo  repository.WorkOrderRepository
		technicianRepo repository.TechnicianRepository
		teamRepo       repository.TeamRepository
		scheduleRepo   repository.ScheduleRepository
		dbPinger       handler.DBPinger
	)

	if cfg.DatabaseURL != "" {
		pool, err := database.Connect(ctx, cfg.DatabaseURL)
		if err != nil {
			logger.Error("failed to connect to PostgreSQL", "error", err)
			os.Exit(1)
		}
		defer pool.Close()

		if err := database.Migrate(ctx, pool); err != nil {
			logger.Error("failed to run database migrations", "error", err)
			os.Exit(1)
		}

		authRepo = postgres.NewAuthPostgresRepository(pool)
		tenantRepo = postgres.NewTenantPostgresRepository(pool)
		customerRepo = postgres.NewCustomerPostgresRepository(pool)
		locationRepo = postgres.NewLocationPostgresRepository(pool)
		assetRepo = postgres.NewAssetPostgresRepository(pool)
		workOrderRepo = postgres.NewWorkOrderPostgresRepository(pool)
		requestRepo = postgres.NewServiceRequestPostgresRepository(pool)
		technicianRepo = postgres.NewTechnicianPostgresRepository(pool)
		teamRepo = postgres.NewTeamPostgresRepository(pool)
		scheduleRepo = postgres.NewSchedulePostgresRepository(pool)
		dbPinger = pool
		logger.Info("connected to PostgreSQL and applied migrations")
	} else {
		if cfg.Env == "production" {
			logger.Error("DATABASE_URL or DB_HOST is required in production")
			os.Exit(1)
		}
		memRepo := memory.NewAuthMemoryRepository()
		memCustomerRepo := memory.NewCustomerMemoryRepository()
		memLocationRepo := memory.NewLocationMemoryRepository(memCustomerRepo)
		memAssetRepo := memory.NewAssetMemoryRepository(memCustomerRepo, memLocationRepo)
		memWorkOrderRepo := memory.NewWorkOrderMemoryRepository()
		memRequestRepo := memory.NewServiceRequestMemoryRepository(memWorkOrderRepo)
		memLocationRepo.SetAssetRepository(memAssetRepo)
		authRepo = memRepo
		tenantRepo = memRepo
		customerRepo = memCustomerRepo
		locationRepo = memLocationRepo
		assetRepo = memAssetRepo
		workOrderRepo = memWorkOrderRepo
		requestRepo = memRequestRepo
		technicianRepo = memory.NewTechnicianMemoryRepository()
		teamRepo = memory.NewTeamMemoryRepository()
		scheduleRepo = memory.NewScheduleMemoryRepository(memWorkOrderRepo)
		logger.Warn("DATABASE_URL not set; using in-memory repository (non-persistent, development only)")
	}

	var mailer service.PasswordResetNotifier
	if cfg.MailerDriver == "smtp" {
		mailer = service.NewSMTPMailer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPFrom)
	} else {
		mailer = service.LogResetNotifier{Logger: logger}
	}
	authSvc := service.NewAuthService(
		authRepo,
		mailer,
		service.AuthConfig{
			JWTSecret:                  cfg.JWTSecret,
			AccessTokenTTL:             cfg.AccessTokenTTL,
			RefreshTokenTTL:            cfg.RefreshTokenTTL,
			ResetTokenTTL:              cfg.ResetTokenTTL,
			RegistrationOTPTTL:         cfg.RegistrationOTPTTL,
			RegistrationOTPMaxAttempts: cfg.RegistrationOTPMaxAttempts,
		},
	)

	tenantSvc := service.NewTenantService(tenantRepo)
	userSvc := service.NewUserService(authRepo)
	customerSvc := service.NewCustomerService(customerRepo, locationRepo, assetRepo, requestRepo, workOrderRepo)
	locationSvc := service.NewLocationService(locationRepo)
	assetSvc := service.NewAssetService(assetRepo, requestRepo, workOrderRepo)
	serviceRequestSvc := service.NewServiceRequestService(requestRepo, customerRepo, locationRepo, assetRepo)
	workOrderSvc := service.NewWorkOrderService(workOrderRepo, customerRepo, locationRepo, assetRepo)
	technicianSvc := service.NewTechnicianService(technicianRepo, authRepo, workOrderRepo)
	teamSvc := service.NewTeamService(teamRepo, technicianRepo)
	scheduleSvc := service.NewScheduleService(scheduleRepo, workOrderRepo, technicianRepo)
	fieldOperationSvc := service.NewFieldOperationService(workOrderSvc, workOrderRepo)

	authHandler := handler.NewAuthHandler(authSvc, logger, cfg.RefreshTokenTTL, cfg.CookieSecure)
	tenantHandler := handler.NewTenantHandler(tenantSvc, logger)
	userHandler := handler.NewUserHandler(userSvc, logger)
	customerHandler := handler.NewCustomerHandler(customerSvc, logger)
	locationHandler := handler.NewLocationHandler(locationSvc, logger)
	assetHandler := handler.NewAssetHandler(assetSvc, logger)
	serviceRequestHandler := handler.NewServiceRequestHandler(serviceRequestSvc, logger)
	workOrderHandler := handler.NewWorkOrderHandler(workOrderSvc, logger)
	technicianHandler := handler.NewTechnicianHandler(technicianSvc, logger)
	teamHandler := handler.NewTeamHandler(teamSvc, logger)
	scheduleHandler := handler.NewScheduleHandler(scheduleSvc, logger)
	fieldOperationHandler := handler.NewFieldOperationHandler(fieldOperationSvc, logger)
	healthHandler := handler.NewHealthHandler(dbPinger)

	router := server.NewRouter(authSvc, authHandler, tenantHandler, userHandler, customerHandler, locationHandler, assetHandler, serviceRequestHandler, workOrderHandler, technicianHandler, teamHandler, scheduleHandler, fieldOperationHandler, healthHandler, cfg.CORSOrigins, logger)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("starting HTTP server", "port", cfg.Port, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server error", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down HTTP server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("HTTP server stopped")
}
