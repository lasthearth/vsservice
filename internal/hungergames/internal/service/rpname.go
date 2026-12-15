package service

import (
	"context"

	"github.com/lasthearth/vsservice/internal/pkg/logger"
	"go.uber.org/zap"
)

// RPNameResolver is the consumer port for the shared verification_requests read.
type RPNameResolver interface {
	Resolve(ctx context.Context, userIDs []string) (map[string]string, error)
}

// rpNameMap is fail-open: historical Hunger Games rows stay readable when the
// profile collection is unavailable, and clients fall back to player_name.
func (s *Service) rpNameMap(ctx context.Context, l logger.Logger, playerIDs []string) map[string]string {
	names, err := s.rpNames.Resolve(ctx, playerIDs)
	if err != nil {
		l.Warn("failed to resolve role-play names; responses fall back to player_name", zap.Error(err))
		return map[string]string{}
	}
	return names
}
