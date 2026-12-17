package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"wedding-planner-backend/backend/database"
	"wedding-planner-backend/backend/handlers"
	"wedding-planner-backend/backend/middleware"
	"wedding-planner-backend/backend/models"
)

// loadEnv loads environment variables from a .env file if it exists
func loadEnv(files ...string) {
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				val := strings.TrimSpace(parts[1])
				val = strings.Trim(val, `"'`)
				if os.Getenv(key) == "" {
					_ = os.Setenv(key, val)
				}
			}
		}
	}
}

func main() {
	// Try loading .env from current directory or backend directory
	loadEnv(".env", filepath.Join("backend", ".env"))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	databaseURL := database.ResolveDatabaseURL()
	if databaseURL == "" {
		log.Println("⚠️  DATABASE_URL environment variable is not set!")
		log.Println("👉 Please set DATABASE_URL in backend/.env with your Supabase PostgreSQL connection string.")
		log.Println("   Example: postgresql://postgres.[project-ref]:[password]@aws-0-[region].pooler.supabase.com:6543/postgres?sslmode=require")
	} else {
		db, err := database.InitDB(databaseURL)
		if err != nil {
			log.Printf("⚠️  Database connection warning: %v\n", err)
		} else {
			defer db.Close()

			// Auto migrate tables if enabled (default true)
			if os.Getenv("AUTO_MIGRATE") != "false" {
				if err := database.AutoMigrate(db); err != nil {
					log.Printf("⚠️  AutoMigrate error: %v\n", err)
				}
			}
		}
	}

	mux := http.NewServeMux()

	// 1. Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		handlers.SendJSON(w, http.StatusOK, map[string]interface{}{
			"status":  "ok",
			"message": "Wedding Planner Golang Backend is running",
		})
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		handlers.SendJSON(w, http.StatusOK, map[string]interface{}{
			"status":  "ok",
			"message": "Wedding Planner Golang Backend is running",
		})
	})

	// 2. REST Endpoints
	mux.HandleFunc("/api/auth/login", handlers.HandleLoginREST)
	mux.HandleFunc("/api/auth/register", handlers.HandleRegisterREST)
	mux.HandleFunc("/api/rencana", handlers.HandleRencanaREST)
	mux.HandleFunc("/api/transaksi", handlers.HandleTransaksiREST)
	mux.HandleFunc("/api/tamu", handlers.HandleTamuREST)
	mux.HandleFunc("/api/pengantin", handlers.HandlePengantinREST)

	// 3. Backward-compatible Single-Endpoint Dispatcher (for existing Vue frontend)
	mux.HandleFunc("/api", handlers.Dispatcher)
	mux.HandleFunc("/api/", handlers.Dispatcher)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			handlers.Dispatcher(w, r)
			return
		}
		// If requesting unknown path
		handlers.SendJSON(w, http.StatusNotFound, models.APIResponse{
			Status:  "error",
			Message: "Endpoint not found: " + r.URL.Path,
		})
	})

	// Wrap with CORS middleware
	handler := middleware.EnableCORS(mux)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("🚀 Wedding Planner Golang Backend listening on http://localhost%s\n", addr)
	log.Printf("📌 Supabase Postgres ready | API endpoints: /api and REST routes\n")

	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
