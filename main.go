package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"splitwise/handlers"
	"splitwise/repository"
	"splitwise/services"

	_ "github.com/lib/pq"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")

	if dbURL == "" {
		dbURL = "postgres://admin@localhost:5432/splitwise?sslmode=disable"
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database", err)
	}

	log.Println("Database connected succesfully")

	userRepo := repository.NewUserRepository(db)
	groupRepo := repository.NewGroupRepository(db)
	expenseRepo := repository.NewExpenseRepository(db)
	balanceRepo := repository.NewBalanceRepository(db)
	settlementRepo := repository.NewSettlementRepository(db)

	userService := services.NewUserService(userRepo)
	groupService := services.NewGroupService(groupRepo, userRepo)
	expenseService := services.NewExpenseService(expenseRepo, balanceRepo, groupRepo)
	balanceSerive := services.NewBalanceService(balanceRepo)
	settlementService := services.NewSettlementService(settlementRepo, balanceRepo)

	userHandler := handlers.NewUserHandler(userService)
	groupHandler := handlers.NewGroupHandler(groupService)
	expenseHandler := handlers.NewExpenseHandler(expenseService)
	balanceHandler := handlers.NewBalanceHandler(balanceSerive)
	settlementHandler := handlers.NewSettlementHandler(settlementService)

	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("./frontend")))
	mux.HandleFunc("/api/users", userHandler.HandleUsers)
	mux.HandleFunc("/api/users/", userHandler.HandleUserByID)

	mux.HandleFunc("/api/groups", groupHandler.HandleGroups)
	mux.HandleFunc("/api/groups/", groupHandler.HandleGroupByID)
	mux.HandleFunc("/api/groups/members", groupHandler.HandleGroupMembers)

	mux.HandleFunc("/api/expenses", expenseHandler.HandleExpenses)
	mux.HandleFunc("/api/expenses/", expenseHandler.HandleExpenseByID)

	mux.HandleFunc("/api/balances/group/", balanceHandler.HandleGroupBalances)
	mux.HandleFunc("/api/balance/user/", balanceHandler.HandleUserBalances)

	mux.HandleFunc("/api/settlements", settlementHandler.HandleSettlements)
	mux.HandleFunc("/api/settlements/group/", settlementHandler.HandleGroupSettlements)

	handler := enableCors(mux)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s\n", port)
	log.Printf("Frontend: http://localhost:%s\n", port)
	log.Printf("API: http://localhost:%s/api\n", port)

	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal("server failed", err)
	}
}

func enableCors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
