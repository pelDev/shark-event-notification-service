package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	config "github.com/commitshark/notification-svc/internal"
	"github.com/commitshark/notification-svc/internal/application/services"
	"github.com/commitshark/notification-svc/internal/domain/ports"
	"github.com/commitshark/notification-svc/internal/infrastructure/adapters/blogforger"
	grpcclient "github.com/commitshark/notification-svc/internal/infrastructure/adapters/grpc"
	"github.com/commitshark/notification-svc/internal/infrastructure/adapters/kafka"
	"github.com/commitshark/notification-svc/internal/infrastructure/adapters/providers"
	"github.com/commitshark/notification-svc/internal/infrastructure/adapters/sqlite"
	infrahttp "github.com/commitshark/notification-svc/internal/interfaces/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	log.Println("Notification worker starting…")

	// Load configuration
	cfg := config.LoadConfig()

	// Initialize SQLite repository
	repo, err := sqlite.NewSQLiteNotificationRepository(cfg.SQLite.Path)
	if err != nil {
		log.Fatalf("Failed to initialize repository: %v", err)
	}
	defer repo.Close()

	// Initialize gRPC connection
	conn, err := grpc.NewClient(cfg.UserGrpcTarget, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	userDataAdapter := grpcclient.NewUserDataGRPCClient(conn)

	// Initialize providers
	providerList := []ports.NotificationProvider{
		providers.NewHTTPEmailProvider(cfg.HTTPEmail.Url, cfg.HTTPEmail.APIKey),
		blogforger.NewBlogForgerEmailProvider(cfg.BlogForger.Url, cfg.BlogForger.Bearer, cfg.BlogForger.SenderID),
		providers.NewSMSProvider(),
		providers.NewPushProvider(),
	}

	// Initialize service
	notificationService := services.NewNotificationService(repo, providerList, cfg.BlogForger.TicketPurchaseWithLocation, cfg.BlogForger.RSVPReadyEmail)

	// Kafka handler & consumer
	kafkaHandler := kafka.NewKafkaMessageHandler(notificationService, userDataAdapter)
	consumer := kafka.NewKafkaConsumer(cfg.Kafka, kafkaHandler)

	// Start retry worker
	go startRetryWorker(ctx, notificationService, cfg.Service)

	// Start Kafka consumer. Any return before shutdown is fatal.
	consumerErr := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				consumerErr <- fmt.Errorf("kafka consumer panic: %v", r)
			}
		}()
		err := consumer.Start(ctx)
		if err == nil && ctx.Err() == nil {
			err = fmt.Errorf("kafka consumer stopped unexpectedly")
		}
		consumerErr <- err
	}()

	router := infrahttp.NewRouter(repo)

	// HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%v", cfg.HttpPort),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("🚀 Server listening on :%v", cfg.HttpPort)
		serverErr <- server.ListenAndServe()
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	exitCode := 0
	serverDone := false
	select {
	case sig := <-sigChan:
		log.Printf("Received signal: %v", sig)
	case err := <-consumerErr:
		log.Printf("Kafka consumer failed: %v", err)
		exitCode = 1
	case err := <-serverErr:
		serverDone = true
		log.Printf("HTTP server failed: %v", err)
		exitCode = 1
	}

	cancel() // stop workers (kafka, retry, etc.)

	log.Println("Shutting down HTTP server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	// Wait for server goroutine to exit
	if !serverDone {
		if err := <-serverErr; err != nil && err != http.ErrServerClosed {
			log.Printf("Server failed: %v", err)
			exitCode = 1
		}
	}

	if exitCode != 0 {
		// Explicit cleanup since os.Exit skips deferred calls.
		conn.Close()
		repo.Close()
		log.Println("Exiting with error to trigger restart")
		os.Exit(exitCode)
	}

	log.Println("Shutdown complete")
}

func startRetryWorker(ctx context.Context, service *services.NotificationService, config struct {
	RetryBatchSize int           `mapstructure:"retry_batch_size"`
	RetryInterval  time.Duration `mapstructure:"retry_interval"`
}) {
	ticker := time.NewTicker(config.RetryInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := service.RetryFailedNotifications(ctx, config.RetryBatchSize); err != nil {
				log.Printf("Retry worker error: %v", err)
			}
		}
	}
}
