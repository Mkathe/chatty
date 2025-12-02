package app

import (
	"chatty/internal/model"
	"chatty/pkg/auth"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/valyala/fasthttp/fasthttpadaptor"
)

type HubRepository interface {
	CreateHub(name string, isPrivate bool, password string) error
	GetHubs() ([]model.Hub, error)
	FindHubByName(name string) (model.Hub, error)
	AllowUser(userId, hubId uuid.UUID) error
	UserHasAccess(userId, hubId uuid.UUID) (bool, error)
	DeleteHub(id uuid.UUID) error
}

type UserRepository interface {
	RegisterUser(username, password string) error
	LoginUser(username, password string) (uuid.UUID, error)
	VerifyUser(username, password string) (uuid.UUID, error)
}
type MessageRepository interface {
	SaveMessage(ctx context.Context, msg *model.Message) error
	GetLastMessage(ctx context.Context, hubId uuid.UUID, limit int) ([]*model.Message, error)
}

func (s *server) HealthCheck(ctx *fiber.Ctx) error {
	err := s.db.Ping()
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON("Db Ping failed")
	}
	return ctx.Status(fiber.StatusOK).JSON("OK")
}

func (s *server) GetHubs(ctx *fiber.Ctx) error {
	response := make([]model.HubResponse, 0, len(s.hubs))
	for _, hub := range s.hubs {
		response = append(response, model.HubToResponse(hub))
	}
	return ctx.Status(fiber.StatusOK).JSON(response)
}

func (s *server) CreateHub(ctx *fiber.Ctx) error {
	var body struct {
		Name      string `json:"name"`
		IsPrivate bool   `json:"is_private"`
		Password  string `json:"password,omitempty"`
	}
	err := ctx.BodyParser(&body)
	if err != nil {
		s.logger.Error("Error parsing body", "error", err)
		return ctx.Status(fiber.StatusBadRequest).JSON("Error parsing body")
	}

	if body.IsPrivate && body.Password == "" {
		s.logger.Error("Error while creating private hub without password", "error", body)
		return ctx.Status(fiber.StatusBadRequest).JSON("Password is required")
	}

	err = s.storeHub.CreateHub(body.Name, body.IsPrivate, body.Password)
	if err != nil {
		s.logger.Error("Error creating hub", "error", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON("Error creating hub")
	}

	hubFromDB, err := s.storeHub.FindHubByName(body.Name)
	if err != nil {
		s.logger.Error("Error fetching newly created hub", "error", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON("Error fetching hub")
	}

	hub := &model.Hub{
		Id:         hubFromDB.Id,
		Name:       hubFromDB.Name,
		IsPrivate:  hubFromDB.IsPrivate,
		Password:   hubFromDB.Password,
		Clients:    make(map[*model.Client]bool),
		Register:   make(chan *model.Client),
		Unregister: make(chan *model.Client),
		Broadcast:  make(chan []byte),
	}

	s.hubs[hub.Id] = hub
	go hub.Run()

	return ctx.Status(fiber.StatusOK).JSON(model.HubToResponse(hub))
}

func (s *server) ServeWs(ctx *fiber.Ctx) error {
	tokenString := ctx.Query("token")
	if tokenString == "" {
		return ctx.Status(fiber.StatusUnauthorized).JSON("Missing token")
	}

	userId, err := auth.ParseToken(tokenString)
	if err != nil {
		s.logger.Error("Error parsing token", "error", err)
		return ctx.Status(fiber.StatusUnauthorized).JSON("Missing token")
	}

	hubId := ctx.Params("hubId")
	id, err := uuid.Parse(hubId)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON("HubId must be a valid UUID")
	}

	hub, ok := s.hubs[id]
	if !ok {
		s.logger.Warn("Hub Not Found", "hubId", id)
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Hub not found"})
	}

	allowed, err := s.storeHub.UserHasAccess(userId, id)
	if err != nil {
		s.logger.Error("failed to check user access", "error", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON("User access check failed")
	}

	if !allowed {
		s.logger.Error("failed to check user access", "userId", userId, "hubId", id)
		return ctx.Status(fiber.StatusForbidden).JSON("User do not have an access to this hub ")
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.RunWs(hub, userId, w, r)
	})

	fasthttpadaptor.NewFastHTTPHandler(handler)(ctx.Context())
	return nil
}

func (s *server) JoinHub(ctx *fiber.Ctx) error {
	hubIdStr := ctx.Params("hubId")
	hubId, err := uuid.Parse(hubIdStr)
	if err != nil {
		s.logger.Error("failed to parse hub id", "error", err)
		return ctx.Status(fiber.StatusBadRequest).JSON("HubId must be a valid UUID")
	}

	userId := ctx.Locals("user_id").(uuid.UUID)
	hub := s.hubs[hubId]
	if hub == nil {
		s.logger.Error("Hub not found", "error", err)
		return ctx.Status(fiber.StatusNotFound).JSON("Hub not found")
	}

	if !hub.IsPrivate {
		err = s.storeHub.AllowUser(userId, hubId)
		if err != nil {
			s.logger.Error("failed to allow user", "error", err)
			return ctx.Status(fiber.StatusInternalServerError).JSON("Failed to allow user")
		}
		return ctx.Status(fiber.StatusOK).JSON("Joined")
	}

	var body struct {
		Password string `json:"password"`
	}
	if err = ctx.BodyParser(&body); err != nil {
		s.logger.Error("failed to parse body", "error", err)
		return ctx.Status(fiber.StatusBadRequest).JSON("Invalid body")
	}

	hash := sha256.Sum256([]byte(body.Password))
	hashedPassword := hex.EncodeToString(hash[:])

	if hashedPassword != hub.Password {
		s.logger.Info("invalid password", "error", err)
		return ctx.Status(fiber.StatusBadRequest).JSON("Invalid body")
	}

	err = s.storeHub.AllowUser(userId, hubId)
	if err != nil {
		s.logger.Error("failed to allow user", "error", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON("Failed to allow user")
	}
	return ctx.Status(fiber.StatusOK).JSON("Joined")
}

func (s *server) Register(ctx *fiber.Ctx) error {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	err := ctx.BodyParser(&body)
	if err != nil {
		s.logger.Error("failed to parse body", "error", err)
		return ctx.Status(fiber.StatusBadRequest).JSON("Invalid body")
	}
	err = s.storeUser.RegisterUser(body.Username, body.Password)
	if err != nil {
		s.logger.Error("failed to register user", "error", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON("Failed to register user")
	}
	return ctx.Status(fiber.StatusOK).JSON("User registered")
}

func (s *server) Login(ctx *fiber.Ctx) error {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	err := ctx.BodyParser(&body)
	if err != nil {
		s.logger.Error("failed to parse body", "error", err)
		return ctx.Status(fiber.StatusBadRequest).JSON("Invalid body")
	}
	userId, err := s.storeUser.LoginUser(body.Username, body.Password)
	if err != nil {
		s.logger.Error("failed to login", "error", err)
		if err.Error() == "invalid username or password" {
			s.logger.Error("invalid username or password", "error", err)
			return ctx.Status(fiber.StatusUnauthorized).JSON("invalid credentials")
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON("Failed to login")
	}

	token, err := auth.GenerateToken(userId)
	if err != nil {
		s.logger.Error("failed to generate token", "error", err)
		return ctx.Status(fiber.StatusInternalServerError).JSON("Failed to generate token")
	}
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"token": token,
	})
}

func (s *server) DeleteHub(ctx *fiber.Ctx) error {
	hubId := ctx.Params("hubId")
	hubIdUUID, err := uuid.Parse(hubId)
	if err != nil {
		s.logger.Error("failed to parse hub id", "error", err)
		return ctx.Status(fiber.StatusBadRequest).JSON("Invalid url")
	}
	err = s.storeHub.DeleteHub(hubIdUUID)
	if err != nil {
		s.logger.Error("failed to delete hub", "error", err)
		if err.Error() == "hub not found" {
			return ctx.Status(fiber.StatusNotFound).JSON("Hub not found")
		}
		return ctx.Status(fiber.StatusInternalServerError).JSON("Failed to delete hub")
	}

	delete(s.hubs, hubIdUUID)
	return ctx.Status(fiber.StatusOK).JSON("Hub deleted")
}
