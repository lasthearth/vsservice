package service_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	donatev1 "github.com/lasthearth/vsservice/gen/donate/v1"
	"github.com/lasthearth/vsservice/internal/donate/internal/model"
	"github.com/lasthearth/vsservice/internal/donate/internal/service"
	"github.com/lasthearth/vsservice/internal/donate/internal/service/sermapper"
	"github.com/lasthearth/vsservice/internal/pkg/logger"
	"go.uber.org/zap"
)

type recordingRPNames struct {
	names map[string]string
	err   error
	calls [][]string
}

func (r *recordingRPNames) Resolve(_ context.Context, ids []string) (map[string]string, error) {
	r.calls = append(r.calls, append([]string(nil), ids...))
	return r.names, r.err
}

type rpNameRepo struct {
	service.DonateRepository
	wallets   []*model.Wallet
	purchases []*model.Purchase
}

func (r *rpNameRepo) ListWallets(context.Context, string, int64) ([]*model.Wallet, string, error) {
	return r.wallets, "next", nil
}

func (r *rpNameRepo) ListAllPurchases(context.Context, string, int64) ([]*model.Purchase, string, error) {
	return r.purchases, "next", nil
}

func (r *rpNameRepo) GetWalletByPlayerID(_ context.Context, playerID string) (*model.Wallet, error) {
	for _, wallet := range r.wallets {
		if wallet.PlayerID == playerID {
			return wallet, nil
		}
	}
	return nil, errors.New("unexpected player ID")
}

func newRPNameService(t *testing.T, repo service.DonateRepository, names service.RPNameResolver) *service.Service {
	t.Helper()
	log, err := logger.New(&zap.Config{Level: zap.NewAtomicLevelAt(zap.FatalLevel), Encoding: "json"})
	if err != nil {
		t.Fatal(err)
	}
	return service.New(service.Opts{
		Repo:    repo,
		RPNames: names,
		Logger:  log,
		Mapper:  &sermapper.MapperImpl{},
	})
}

func TestListWalletsJoinsRPNamesInOneBatch(t *testing.T) {
	repo := &rpNameRepo{wallets: []*model.Wallet{
		model.NewWallet("p1", "GameOne"),
		model.NewWallet("p2", "GameTwo"),
	}}
	names := &recordingRPNames{names: map[string]string{"p1": "CharacterOne"}}
	svc := newRPNameService(t, repo, names)

	resp, err := svc.ListWallets(context.Background(), &donatev1.ListWalletsRequest{})
	if err != nil {
		t.Fatalf("ListWallets: %v", err)
	}
	if len(names.calls) != 1 || !reflect.DeepEqual(names.calls[0], []string{"p1", "p2"}) {
		t.Fatalf("resolver calls = %v, want one batch for p1 and p2", names.calls)
	}
	if got := resp.GetWallets()[0]; got.GetPlayerName() != "GameOne" || got.GetUserRpName() != "CharacterOne" {
		t.Fatalf("first wallet = %v, want stored game name and resolved RP name", got)
	}
	if got := resp.GetWallets()[1]; got.GetPlayerName() != "GameTwo" || got.GetUserRpName() != "" {
		t.Fatalf("second wallet = %v, want game name and an empty RP-name fallback", got)
	}
}

func TestListPurchasesJoinsRPNamesInOneBatch(t *testing.T) {
	repo := &rpNameRepo{purchases: []*model.Purchase{
		model.NewPurchase("p1", "GameOne", "i1", "Item One", 10, 10, 0),
		model.NewPurchase("p2", "GameTwo", "i2", "Item Two", 20, 20, 0),
	}}
	names := &recordingRPNames{names: map[string]string{
		"p1": "CharacterOne",
		"p2": "CharacterTwo",
	}}
	svc := newRPNameService(t, repo, names)

	resp, err := svc.AdminListAllPurchases(context.Background(), &donatev1.AdminListAllPurchasesRequest{})
	if err != nil {
		t.Fatalf("AdminListAllPurchases: %v", err)
	}
	if len(names.calls) != 1 || !reflect.DeepEqual(names.calls[0], []string{"p1", "p2"}) {
		t.Fatalf("resolver calls = %v, want one batch for p1 and p2", names.calls)
	}
	for i, want := range []string{"CharacterOne", "CharacterTwo"} {
		purchase := resp.GetPurchases()[i]
		if purchase.GetUserRpName() != want {
			t.Errorf("purchase %d RP name = %q, want %q", i, purchase.GetUserRpName(), want)
		}
	}
	if got := resp.GetPurchases()[0].GetPlayerName(); got != "GameOne" {
		t.Fatalf("stored player_name = %q, want GameOne", got)
	}
}

func TestAdminGetPlayerBalanceJoinsRPName(t *testing.T) {
	wallet := model.NewWallet("p1", "GameOne")
	repo := &rpNameRepo{wallets: []*model.Wallet{wallet}}
	names := &recordingRPNames{names: map[string]string{"p1": "CharacterOne"}}
	svc := newRPNameService(t, repo, names)

	resp, err := svc.AdminGetPlayerBalance(context.Background(), &donatev1.AdminGetPlayerBalanceRequest{PlayerId: "p1"})
	if err != nil {
		t.Fatalf("AdminGetPlayerBalance: %v", err)
	}
	if resp.GetPlayerName() != "GameOne" || resp.GetUserRpName() != "CharacterOne" {
		t.Fatalf("balance = %v, want stored game name and resolved RP name", resp)
	}
	if len(names.calls) != 1 {
		t.Fatalf("resolver calls = %d, want 1", len(names.calls))
	}
}

func TestRPNameFailureLeavesWalletResponseUsable(t *testing.T) {
	repo := &rpNameRepo{wallets: []*model.Wallet{model.NewWallet("p1", "GameOne")}}
	names := &recordingRPNames{err: errors.New("MongoDB unavailable")}
	svc := newRPNameService(t, repo, names)

	resp, err := svc.ListWallets(context.Background(), &donatev1.ListWalletsRequest{})
	if err != nil {
		t.Fatalf("ListWallets returned an RP-name join error: %v", err)
	}
	if got := resp.GetWallets()[0]; got.GetPlayerName() != "GameOne" || got.GetUserRpName() != "" {
		t.Fatalf("wallet = %v, want game-name fallback", got)
	}
}
