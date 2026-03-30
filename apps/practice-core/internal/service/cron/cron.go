package cron

import (
	"context"

	"practice-core/internal/service/config"
	"practice-core/internal/service/servermon"
	"practice-core/internal/service/session"
)

// Service manages all scheduled/cron tasks.
type Service struct {
	configSvc    *config.Service    // Configuration service
	serverMonSvc *servermon.Service // Server monitor service
	sessionStore session.Store      // Session store
}

// New creates and returns a new Service instance.
func New(sessionStore session.Store) *Service {
	return &Service{
		configSvc:    config.New(),
		serverMonSvc: servermon.New(),
		sessionStore: sessionStore,
	}
}

// Start registers and starts all cron jobs.
func (s *Service) Start(ctx context.Context) {
	s.startSessionCleanup(ctx)
	s.startServerMonitor(ctx)
}
