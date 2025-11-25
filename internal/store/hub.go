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

type StoreHub struct {
	db     *sql.DB
	logger hclog.Logger
}

func NewStoreHub(db *sql.DB, logger hclog.Logger) *StoreHub {
	return &StoreHub{db: db, logger: logger}
}

func (s *StoreHub) GetHubs() ([]model.Hub, error) {
	rows, err := s.db.Query("SELECT id, name, is_private, password_hash FROM hubs")
	if err != nil {
		s.logger.Error("error getting hubs", "error", err)
		return nil, err
	}
	defer rows.Close()

	var hubs []model.Hub

	for rows.Next() {
		var hub model.Hub
		err = rows.Scan(&hub.Id, &hub.Name, &hub.IsPrivate, &hub.Password)
		if err != nil {
			s.logger.Error("error getting hubs", "error", err)
			return nil, err
		}
		hubs = append(hubs, hub)
	}

	err = rows.Err()
	if err != nil {
		s.logger.Error("error getting hubs", "error", err)
		return nil, err
	}

	return hubs, nil
}

func (s *StoreHub) CreateHub(name string, isPrivate bool, password string) error {
	var hub model.Hub
	hub.Id = uuid.New()
	hub.Name = name
	hub.IsPrivate = isPrivate

	if password == "" {
		hub.Password = ""
	} else {
		sum := sha256.Sum256([]byte(password))
		hub.Password = hex.EncodeToString(sum[:])
	}

	_, err := s.db.Exec("INSERT INTO hubs (id,name, is_private, password_hash) VALUES ($1, $2, $3, $4) RETURNING *",
		hub.Id, hub.Name, hub.IsPrivate, hub.Password)
	if err != nil {
		s.logger.Error("error creating hub", "error", err)
		return err
	}

	return nil
}

func (s *StoreHub) FindHubByName(name string) (model.Hub, error) {
	var hub model.Hub
	err := s.db.QueryRow("SELECT * FROM hubs WHERE name = $1", name).
		Scan(&hub.Id, &hub.Name, &hub.IsPrivate, &hub.Password)
	if err != nil {
		s.logger.Error("error finding hub", "error", err)
		return hub, err
	}
	return hub, nil
}

func (s *StoreHub) AllowUser(userId, hubId uuid.UUID) error {
	_, err := s.db.Exec("INSERT INTO hub_access (user_id, hub_id) VALUES ($1, $2) ON CONFLICT DO NOTHING",
		userId, hubId)
	if err != nil {
		s.logger.Error("error allowing user", "error", err)
		return err
	}
	return nil
}

func (s *StoreHub) UserHasAccess(userId, hubId uuid.UUID) (bool, error) {
	var u uuid.UUID
	var h uuid.UUID

	err := s.db.QueryRow(
		"SELECT user_id, hub_id FROM hub_access WHERE user_id=$1 AND hub_id=$2",
		userId, hubId,
	).Scan(&u, &h)

	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (s *StoreHub) DeleteHub(id uuid.UUID) error {
	result, err := s.db.Exec("DELETE FROM hubs WHERE id = $1", id)
	if err != nil {
		s.logger.Error("error deleting hub", "error", err)
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		s.logger.Error("error getting hub rows affected", "error", err)
	}
	if count == 0 {
		return errors.New("hub not found")
	}
	return nil
}
