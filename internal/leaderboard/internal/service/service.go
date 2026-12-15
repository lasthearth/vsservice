package service

import (
	"context"
	"time"

	"github.com/go-faster/errors"
	leaderboardv1 "github.com/lasthearth/vsservice/gen/leaderboard/v1"
	"github.com/lasthearth/vsservice/internal/leaderboard/internal/model"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const entriesLimit = 25

var _ leaderboardv1.LeaderboardServiceServer = (*Service)(nil)

type Repository interface {
	ListEntriesSortByDeath(ctx context.Context, limit int) ([]*model.Entry, error)
	ListEntriesSortByKills(ctx context.Context, limit int) ([]*model.Entry, error)
	ListEntriesSortByOnline(ctx context.Context, limit int) ([]*model.Entry, error)
}

func (s *Service) ListEntries(ctx context.Context, req *leaderboardv1.LeaderboardRequest) (*leaderboardv1.LeaderboardResponse, error) {
	var (
		entries []*model.Entry
		err     error
	)

	if req.GetLimit() <= 0 {
		req.Limit = entriesLimit
	}

	switch req.GetFilter() {
	case leaderboardv1.LeaderboardRequest_LEADERBOARD_FILTER_DEATHS:
		entries, err = s.repo.ListEntriesSortByDeath(ctx, int(req.GetLimit()))
	case leaderboardv1.LeaderboardRequest_LEADERBOARD_FILTER_KILLS:
		entries, err = s.repo.ListEntriesSortByKills(ctx, int(req.GetLimit()))
	case leaderboardv1.LeaderboardRequest_LEADERBOARD_FILTER_ONLINE:
		entries, err = s.repo.ListEntriesSortByOnline(ctx, int(req.GetLimit()))
	default:
		return nil, errors.New("unknown filter")
	}
	if err != nil {
		return nil, err
	}

	response := lo.Map(entries, func(entry *model.Entry, index int) *leaderboardv1.LeaderboardEntry {
		out := &leaderboardv1.LeaderboardEntry{
			Name:        entry.Name,
			UserRpName:  entry.UserRpName,
			Deaths:      int32(entry.TotalDeaths),
			Kills:       int32(entry.TotalKills),
			HoursPlayed: float32(entry.TotalHours),
			UserId:      entry.UserId,
		}
		out.LastOnline = timestampOrNil(entry.LastOnline)
		return out
	})

	return &leaderboardv1.LeaderboardResponse{
		Entries: response,
	}, nil
}

// timestampOrNil drops a mark that a protobuf Timestamp cannot carry. protojson
// rejects seconds outside 0001-01-01..9999-12-31, and last_online comes from a
// collection this service does not write, so one corrupt stored value would
// otherwise fail the whole public response instead of just that row.
func timestampOrNil(t *time.Time) *timestamppb.Timestamp {
	if t == nil || t.Year() < 1 || t.Year() > 9999 {
		return nil
	}
	return timestamppb.New(*t)
}
