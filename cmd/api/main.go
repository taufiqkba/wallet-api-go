package main

import (
	"log"
	"net/http"
	"os"
	"time"

	trxHTTP "github.com/taufiqkba/wallet-api/internal/transaction/delivery/http"
	trxDomain "github.com/taufiqkba/wallet-api/internal/transaction/domain"
	trxRepo "github.com/taufiqkba/wallet-api/internal/transaction/repository"
	trxUC "github.com/taufiqkba/wallet-api/internal/transaction/usecase"
	userHTTP "github.com/taufiqkba/wallet-api/internal/user/delivery/http"
	userDomain "github.com/taufiqkba/wallet-api/internal/user/domain"
	userRepo "github.com/taufiqkba/wallet-api/internal/user/repository"
	userUC "github.com/taufiqkba/wallet-api/internal/user/usecase"
	walletDomain "github.com/taufiqkba/wallet-api/internal/wallet/domain"
	walletRepo "github.com/taufiqkba/wallet-api/internal/wallet/repository"
	walletUC "github.com/taufiqkba/wallet-api/internal/wallet/usecase"

	"github.com/taufiqkba/wallet-api/internal/auth"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func main() {
	// load .env bila ada; abaikan error agar tetap jalan dengan env dari sistem
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			TablePrefix: "wallet.", // semua tabel berada di schema "wallet"
		},
	})
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}

	if err := db.Exec(`CREATE SCHEMA IF NOT EXISTS wallet`).Error; err != nil {
		log.Fatalf("failed to create schema: %v", err)
	}

	if err := db.AutoMigrate(
		&userDomain.User{},
		&walletDomain.Wallet{},
		&trxDomain.Transaction{},
	); err != nil {
		log.Fatalf("failed to migrate: %v", err)
	}

	timeout := 5 * time.Second

	uRepo := userRepo.NewPostgresUserRepository(db)
	wRepo := walletRepo.NewPostgresWalletRepository(db)
	tRepo := trxRepo.NewPostgresTransactionRepository(db)

	wUseCase := walletUC.NewWalletUseCase(wRepo, timeout)
	uUseCase := userUC.NewUserUseCase(uRepo, wUseCase, timeout)
	tUseCase := trxUC.NewTransactionUseCase(tRepo, timeout)

	userHandler := userHTTP.NewUserHandler(uUseCase)
	trxHandler := trxHTTP.NewTransactionHandler(tUseCase, wUseCase)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /register", userHandler.RegisterUser)
	mux.HandleFunc("POST /login", userHandler.Login)

	protected := http.NewServeMux()
	protected.HandleFunc("GET /wallet/balance", trxHandler.Balance)
	protected.HandleFunc("POST /wallet/deposit", trxHandler.Deposit)
	protected.HandleFunc("POST /wallet/withdraw", trxHandler.Withdraw)
	//protected.HandleFunc("POST /wallet/transfer", trxHandler.Transfer)
	protected.HandleFunc("GET /wallet/transactions", trxHandler.History)
	mux.Handle("/wallet/", auth.Middleware(protected))

	log.Println("server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
