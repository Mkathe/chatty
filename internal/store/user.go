package store

import (
	"chatty/internal/model"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"

	"github.com/google/uuid"
	"github.com/hashicorp/go-hclog"
)

type StoreUser struct {
	db     *sql.DB
	logger hclog.Logger
}

func NewStoreUser(db *sql.DB, logger hclog.Logger) *StoreUser {
	return &StoreUser{db: db, logger: logger}
}

func (s *StoreUser) RegisterUser(username, password string) error {
	var user model.User
	user.Id = uuid.New()
	user.Username = username

	hash := sha256.Sum256([]byte(password))
	user.HashedPassword = hex.EncodeToString(hash[:])

	_, err := s.db.Exec("INSERT INTO users_data (id, username, hashed_password) VALUES ($1, $2, $3)",
		user.Id, user.Username, user.HashedPassword)
	if err != nil {
		s.logger.Error("failed to insert user", "error", err)
		return err
	}
	return nil
}

func (s *StoreUser) LoginUser(username, password string) (uuid.UUID, error) {
	return s.VerifyUser(username, password)
}

func (s *StoreUser) VerifyUser(username, password string) (uuid.UUID, error) {
	hash := sha256.Sum256([]byte(password))
	hashedPassword := hex.EncodeToString(hash[:])

	var id uuid.UUID

	err := s.db.QueryRow(`SELECT id FROM users_data WHERE username=$1 AND hashed_password=$2`,
		username, hashedPassword).Scan(&id)

	if err == sql.ErrNoRows {
		return uuid.Nil, errors.New("invalid user or password")
	}

	if err != nil {
		s.logger.Error("failed to query user", "error", err)
		return uuid.Nil, err
	}
	return id, nil
}
