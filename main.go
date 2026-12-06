// @title						SewaKos API
// @version					1.0
// @description				API untuk sistem pencarian dan pemesanan kamar kos
// @host						localhost:8080
// @BasePath					/api/v1
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Ketik "Bearer" diikuti token JWT, contoh: "Bearer {token}"
package main

import (
	"context"
	"flag"
	"log"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/repository"
	"github.com/ananda1farelas/sewakos-backend/app/service"
	"github.com/ananda1farelas/sewakos-backend/config"
	"github.com/ananda1farelas/sewakos-backend/database"
	"github.com/ananda1farelas/sewakos-backend/helper"
	"github.com/ananda1farelas/sewakos-backend/middleware"
	"github.com/ananda1farelas/sewakos-backend/route"
)

func main() {
	role := flag.String("role", "api", "jalankan sebagai 'api' atau 'worker'")
	flag.Parse()

	cfg := config.LoadEnv()
	config.InitLogger()

	pgPool := database.ConnectPostgres(cfg.DatabaseURL)
	defer pgPool.Close()

	mongoCtx, mongoCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer mongoCancel()
	if _, err := database.ConnectMongo(cfg.MongoURI, cfg.MongoDB); err != nil {
		log.Fatalf("failed to connect mongo: %v", err)
	}
	defer database.CloseMongo(mongoCtx)

	txManager := repository.NewTxManager(pgPool)

	// repository
	userRepo := repository.NewUserRepository(pgPool)
	tokenRepo := repository.NewTokenRepository(pgPool)
	roleRepo := repository.NewRoleRepository(pgPool)
	roomRepo := repository.NewRoomRepository(pgPool, txManager)
	reviewRepo := repository.NewReviewRepository(database.MongoDB)
	rentalRepo := repository.NewRentalRepository(pgPool)
	rentalLogRepo := repository.NewRentalLogRepository(pgPool)
	outboxRepo := repository.NewOutboxRepository(pgPool)
	notificationRepo := repository.NewNotificationRepository(pgPool)

	// permission set
	rolePermissions, err := roleRepo.LoadRolePermissions(context.Background())
	if err != nil {
		log.Fatalf("failed to load role permissions: %v", err)
	}
	permissionSet := helper.NewPermissionSet(rolePermissions)

	if *role == "worker" {
		// TODO: Orang 3 — jalanin NotificationWorker.HandleSend di sini,
		// pake config.NewQueueServer() + outboxRepo.FetchUnrelayed() relay tiap 1 detik
		log.Println("worker role belum diimplementasikan, menunggu NotificationWorker dari Orang 3")
		return
	}

	// service
	authService := service.NewAuthService(userRepo, tokenRepo, cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL)
	userService := service.NewUserService(userRepo)
	roomService := service.NewRoomService(roomRepo)
	reviewService := service.NewReviewService(reviewRepo, rentalRepo, roomRepo)
	rentalService := service.NewRentalService(roomRepo, rentalRepo, rentalLogRepo, outboxRepo)

	_ = notificationRepo // dipakai nanti di route notifikasi (GET /notifications/mine) dan worker

	app := config.NewFiberApp()
	middleware.Register(app)

	route.RegisterHealth(app)
	route.RegisterSwagger(app)

	apiGroup := route.APIGroup(app)
	route.RegisterAuthRoutes(apiGroup, authService)
	route.RegisterUserRoutes(apiGroup, userService, permissionSet)
	route.RegisterRoomRoutes(apiGroup, roomService, permissionSet)
	route.RegisterReviewRoutes(apiGroup, reviewService, reviewRepo, permissionSet)
	route.RegisterRentalRoutes(apiGroup, rentalService, permissionSet)

	// TODO: Orang 3 — route.RegisterNotificationRoutes(apiGroup, notificationRepo, permissionSet)

	// graceful shutdown
	go func() {
		if err := app.Listen(":" + cfg.AppPort); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	slog.Info("shutting down server gracefully")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}

	slog.Info("server stopped")
}
