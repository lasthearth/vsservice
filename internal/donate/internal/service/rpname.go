package service

import (
	"context"

	donatev1 "github.com/lasthearth/vsservice/gen/donate/v1"
	"github.com/lasthearth/vsservice/internal/donate/internal/model"
	"github.com/lasthearth/vsservice/internal/pkg/logger"
	"go.uber.org/zap"
)

// RPNameResolver is the consumer port for the shared verification_requests read.
type RPNameResolver interface {
	Resolve(ctx context.Context, userIDs []string) (map[string]string, error)
}

// rpNameMap is fail-open because the RP name decorates an already stored row.
// A profile-read failure must not turn a completed purchase or a balance read
// into a failure; an empty name makes clients use the stored game name.
func (s *Service) rpNameMap(ctx context.Context, l logger.Logger, playerIDs []string) map[string]string {
	names, err := s.rpNames.Resolve(ctx, playerIDs)
	if err != nil {
		l.Warn("failed to resolve role-play names; responses fall back to player_name", zap.Error(err))
		return map[string]string{}
	}
	return names
}

func (s *Service) purchaseProto(ctx context.Context, l logger.Logger, purchase *model.Purchase) *donatev1.Purchase {
	return s.purchasesProto(ctx, l, []*model.Purchase{purchase})[0]
}

// purchasesProto resolves a whole response in one call, including lists where
// many purchases belong to the same player.
func (s *Service) purchasesProto(ctx context.Context, l logger.Logger, purchases []*model.Purchase) []*donatev1.Purchase {
	out := s.mapper.ToPurchasesProto(purchases)
	ids := make([]string, 0, len(out))
	for _, purchase := range out {
		if purchase != nil {
			ids = append(ids, purchase.GetPlayerId())
		}
	}

	names := s.rpNameMap(ctx, l, ids)
	for _, purchase := range out {
		if purchase != nil {
			purchase.UserRpName = names[purchase.GetPlayerId()]
		}
	}
	return out
}

// walletBalancesProto applies the same batch join to the admin wallet list.
func (s *Service) walletBalancesProto(ctx context.Context, l logger.Logger, wallets []*model.Wallet) []*donatev1.WalletBalance {
	out := s.mapper.ToWalletBalancesProto(wallets)
	ids := make([]string, 0, len(out))
	for _, wallet := range out {
		if wallet != nil {
			ids = append(ids, wallet.GetPlayerId())
		}
	}

	names := s.rpNameMap(ctx, l, ids)
	for _, wallet := range out {
		if wallet != nil {
			wallet.UserRpName = names[wallet.GetPlayerId()]
		}
	}
	return out
}
