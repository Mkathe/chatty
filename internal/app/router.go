package app

func (s *server) initRoutes() {
	s.app.Get("/healthz", s.HealthCheck)
	s.app.Get("/hubs", s.GetHubs)
	s.app.Post("/hubs", s.CreateHub)
	s.app.Post("/register", s.Register)
	s.app.Post("/login", s.Login)
	s.app.Post("/hubs/:hubId/join", s.JoinHub)
	s.app.Get("/ws/:hubId", s.ServeWs)
	s.app.Delete("/hubs/:hubId", s.DeleteHub)
}
