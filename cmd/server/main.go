package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/GuhLavelli/campanello/internal/auth"
	"github.com/GuhLavelli/campanello/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

const jwtTTL = 3 * time.Hour

type config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("aviso: nenhum .env carregado (%v)", err)
	}

	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("config inválida: %v", err)
	}

	db, err := storage.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("abrir banco: %v", err)
	}
	defer db.Close()

	if err := storage.Migrate(db); err != nil {
		log.Fatalf("aplicar migrations: %v", err)
	}

	authRepo := auth.NewRepository(db)
	authSvc := auth.NewService(authRepo, []byte(cfg.JWTSecret), jwtTTL)
	authHandler := auth.NewHandler(authSvc)
	authMW := auth.Middleware([]byte(cfg.JWTSecret))

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", healthHandler)

	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", authHandler.Login)
		r.Group(func(r chi.Router) {
			r.Use(authMW)
			r.Post("/password", authHandler.ChangePassword)
		})
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("campanello escutando em :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("falha ao iniciar servidor: %v", err)
	}
}

func loadConfig() (config, error) {
	cfg := config{
		Port:        getenv("PORT", "3000"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
	}
	if cfg.DatabaseURL == "" {
		return cfg, errEnv("DATABASE_URL")
	}
	if cfg.JWTSecret == "" || cfg.JWTSecret == "troque-este-valor" {
		return cfg, errEnv("JWT_SECRET (vazio ou placeholder)")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func errEnv(name string) error {
	return &envError{name: name}
}

type envError struct{ name string }

func (e *envError) Error() string { return "variável obrigatória ausente: " + e.name }

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	})
}
