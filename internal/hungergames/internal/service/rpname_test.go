package service

import (
	"context"
	"reflect"
	"testing"
	"time"

	hgv1 "github.com/lasthearth/vsservice/gen/hungergames/v1"
	"github.com/lasthearth/vsservice/internal/hungergames/internal/model"
	"github.com/lasthearth/vsservice/internal/pkg/logger"
	"go.uber.org/zap"
)

type recordingRPNames struct {
	names map[string]string
	calls [][]string
}

func (r *recordingRPNames) Resolve(_ context.Context, ids []string) (map[string]string, error) {
	r.calls = append(r.calls, append([]string(nil), ids...))
	return r.names, nil
}

type rpNameRepo struct {
	Repository
	stats   []*model.PlayerStats
	results []*model.SeasonResult
	season  *model.Season
}

func (r *rpNameRepo) ListPlayerStatsByELO(context.Context, int) ([]*model.PlayerStats, error) {
	return r.stats, nil
}

func (r *rpNameRepo) GetSeasonByID(context.Context, string) (*model.Season, error) {
	return r.season, nil
}

func (r *rpNameRepo) ListSeasonResults(context.Context, string) ([]*model.SeasonResult, error) {
	return r.results, nil
}

func (r *rpNameRepo) GetPlayerStats(context.Context, string, string) (*model.PlayerStats, error) {
	return r.stats[0], nil
}

func (r *rpNameRepo) GetPlayerSeasonResult(context.Context, string, string) (*model.SeasonResult, error) {
	return r.results[0], nil
}

func newRPNameService(t *testing.T, repo Repository, names RPNameResolver) *Service {
	t.Helper()
	zc := zap.NewProductionConfig()
	log, err := logger.New(&zc)
	if err != nil {
		t.Fatal(err)
	}
	return New(Opts{Repo: repo, RPNames: names, Logger: log})
}

func testPlayerStats(playerID, playerName string) *model.PlayerStats {
	return model.ReconstitutePlayerStats(
		"stats-"+playerID, playerID, playerName, 1200, 2, 3, "s1", time.Now(), time.Now(),
	)
}

func TestLeaderboardJoinsRPNamesInOneBatch(t *testing.T) {
	repo := &rpNameRepo{stats: []*model.PlayerStats{
		testPlayerStats("p1", "GameOne"),
		testPlayerStats("p2", "GameTwo"),
	}}
	names := &recordingRPNames{names: map[string]string{"p1": "CharacterOne"}}
	svc := newRPNameService(t, repo, names)

	resp, err := svc.ListLeaderboard(context.Background(), &hgv1.ListLeaderboardRequest{})
	if err != nil {
		t.Fatalf("ListLeaderboard: %v", err)
	}
	if len(names.calls) != 1 || !reflect.DeepEqual(names.calls[0], []string{"p1", "p2"}) {
		t.Fatalf("resolver calls = %v, want one batch for p1 and p2", names.calls)
	}
	if got := resp.GetEntries()[0]; got.GetPlayerName() != "GameOne" || got.GetUserRpName() != "CharacterOne" {
		t.Fatalf("first entry = %v, want stored game name and resolved RP name", got)
	}
	if got := resp.GetEntries()[1].GetUserRpName(); got != "" {
		t.Fatalf("missing profile RP name = %q, want empty fallback", got)
	}
}

func TestSeasonLeaderboardJoinsRPNamesInOneBatch(t *testing.T) {
	repo := &rpNameRepo{
		season: model.ReconstituteSeason("s1", 1, time.Now(), nil),
		results: []*model.SeasonResult{
			{PlayerID: "p1", PlayerName: "GameOne", Rank: 1},
			{PlayerID: "p2", PlayerName: "GameTwo", Rank: 2},
		},
	}
	names := &recordingRPNames{names: map[string]string{
		"p1": "CharacterOne",
		"p2": "CharacterTwo",
	}}
	svc := newRPNameService(t, repo, names)

	resp, err := svc.GetSeasonLeaderboard(context.Background(), &hgv1.GetSeasonLeaderboardRequest{SeasonId: "s1"})
	if err != nil {
		t.Fatalf("GetSeasonLeaderboard: %v", err)
	}
	if len(names.calls) != 1 || !reflect.DeepEqual(names.calls[0], []string{"p1", "p2"}) {
		t.Fatalf("resolver calls = %v, want one batch for p1 and p2", names.calls)
	}
	for i, want := range []string{"CharacterOne", "CharacterTwo"} {
		if got := resp.GetEntries()[i].GetUserRpName(); got != want {
			t.Errorf("entry %d RP name = %q, want %q", i, got, want)
		}
	}
}

func TestGetPlayerStatsJoinsRPNameForActiveAndArchivedSeasons(t *testing.T) {
	ended := time.Now()
	for _, tc := range []struct {
		name   string
		season *model.Season
	}{
		{name: "active", season: model.ReconstituteSeason("s1", 1, time.Now(), nil)},
		{name: "archived", season: model.ReconstituteSeason("s1", 1, time.Now(), &ended)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &rpNameRepo{
				season:  tc.season,
				stats:   []*model.PlayerStats{testPlayerStats("p1", "GameOne")},
				results: []*model.SeasonResult{{PlayerID: "p1", PlayerName: "GameOne", Rank: 1}},
			}
			names := &recordingRPNames{names: map[string]string{"p1": "CharacterOne"}}
			svc := newRPNameService(t, repo, names)

			resp, err := svc.GetPlayerStats(context.Background(), &hgv1.GetPlayerStatsRequest{SeasonId: "s1", PlayerId: "p1"})
			if err != nil {
				t.Fatalf("GetPlayerStats: %v", err)
			}
			if resp.GetStats().GetPlayerName() != "GameOne" || resp.GetStats().GetUserRpName() != "CharacterOne" {
				t.Fatalf("stats = %v, want stored game name and resolved RP name", resp.GetStats())
			}
			if len(names.calls) != 1 || !reflect.DeepEqual(names.calls[0], []string{"p1"}) {
				t.Fatalf("resolver calls = %v, want one call for p1", names.calls)
			}
		})
	}
}
