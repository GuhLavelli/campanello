package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/GuhLavelli/campanello/internal/auth"
	"github.com/GuhLavelli/campanello/internal/storage"
	"github.com/joho/godotenv"
	"github.com/mattn/go-sqlite3"
)

func main() {
	_ = godotenv.Load()

	email := flag.String("email", "", "email do usuário")
	password := flag.String("password", "", "senha em texto puro")
	flag.Parse()

	if err := run(*email, *password); err != nil {
		log.Fatalf("erro: %v", err)
	}
}

func run(email, password string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return errors.New("flags -email e -password são obrigatórias")
	}
	if len(password) < auth.MinPasswordLen || len(password) > auth.MaxPasswordLen {
		return fmt.Errorf("senha deve ter entre %d e %d caracteres", auth.MinPasswordLen, auth.MaxPasswordLen)
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL não definido (.env)")
	}

	db, err := storage.Open(dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := storage.Migrate(db); err != nil {
		return err
	}

	hash, err := auth.Hash(password)
	if err != nil {
		return fmt.Errorf("hash da senha: %w", err)
	}

	repo := auth.NewRepository(db)
	id, err := repo.Create(context.Background(), email, hash)
	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return fmt.Errorf("email %q já cadastrado", email)
		}
		return err
	}

	fmt.Printf("usuário criado: id=%d email=%s\n", id, email)
	return nil
}
