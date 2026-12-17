package handler

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"wedding-planner-backend/backend/database"
	"wedding-planner-backend/backend/handlers"
	"wedding-planner-backend/backend/middleware"
	"wedding-planner-backend/backend/models"
)

var (
	dbMu       sync.Mutex
	migrated   bool
	httpRouter = buildRouter()
)

func ensureDB() error {
	dbMu.Lock()
	defer dbMu.Unlock()

	if database.DB != nil {
		return nil
	}

	dsn := database.ResolveDatabaseURL()
	if dsn == "" {
		return fmt.Errorf("database belum dikonfigurasi: set POSTGRES_URL atau DATABASE_URL di Vercel Environment Variables")
	}

	db, err := database.InitDB(dsn)
	if err != nil {
		return err
	}

	// Keep pool footprint small in serverless containers.
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(3 * time.Minute)

	if !migrated && os.Getenv("AUTO_MIGRATE") != "false" {
		if err := database.AutoMigrate(db); err != nil {
			log.Printf("⚠️ AutoMigrate warning: %v\n", err)
		} else {
			migrated = true
		}
	}

	return nil
}

func requireDB(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := ensureDB(); err != nil {
			handlers.SendJSON(w, http.StatusServiceUnavailable, models.APIResponse{
				Status:  "error",
				Message: err.Error(),
			})
			return
		}
		next(w, r)
	}
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	if err := ensureDB(); err != nil {
		handlers.SendJSON(w, http.StatusServiceUnavailable, map[string]interface{}{
			"status":       "error",
			"db_connected": false,
			"message":      err.Error(),
		})
		return
	}

	handlers.SendJSON(w, http.StatusOK, map[string]interface{}{
		"status":       "ok",
		"db_connected": true,
		"message":      "Wedding Planner Serverless API is running",
	})
}

func buildRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/api/health", healthHandler)

	mux.HandleFunc("/api/auth/login", requireDB(handlers.HandleLoginREST))
	mux.HandleFunc("/api/auth/register", requireDB(handlers.HandleRegisterREST))
	mux.HandleFunc("/api/rencana", requireDB(handlers.HandleRencanaREST))
	mux.HandleFunc("/api/transaksi", requireDB(handlers.HandleTransaksiREST))
	mux.HandleFunc("/api/tamu", requireDB(handlers.HandleTamuREST))
	mux.HandleFunc("/api/pengantin", requireDB(handlers.HandlePengantinREST))

	dispatcher := requireDB(handlers.Dispatcher)
	mux.HandleFunc("/api", dispatcher)
	mux.HandleFunc("/api/", dispatcher)
	mux.HandleFunc("/api/index", dispatcher)
	mux.HandleFunc("/api/index.go", dispatcher)
	mux.HandleFunc("/", dispatcher)

	return middleware.EnableCORS(mux)
}

// Handler is the Vercel Serverless Function entrypoint for /api routes.
func Handler(w http.ResponseWriter, r *http.Request) {
	httpRouter.ServeHTTP(w, r)
}
