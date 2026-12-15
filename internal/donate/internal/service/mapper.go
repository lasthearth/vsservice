//go:generate go tool goverter gen github.com/lasthearth/vsservice/internal/donate/internal/service
package service

import (
	donatev1 "github.com/lasthearth/vsservice/gen/donate/v1"
	"github.com/lasthearth/vsservice/internal/donate/internal/model"
)

// goverter:converter
// goverter:output:file sermapper/mapper.go
// goverter:extend github.com/lasthearth/vsservice/internal/pkg/goverter:TimeToTimestamp
// goverter:extend github.com/lasthearth/vsservice/internal/pkg/goverter:TimePtrToTimestamp
// goverter:extend github.com/lasthearth/vsservice/internal/donate/internal/goverter:ItemTypeModelToProto
// goverter:extend github.com/lasthearth/vsservice/internal/donate/internal/goverter:KitEntryModelToProto
// goverter:extend github.com/lasthearth/vsservice/internal/donate/internal/goverter:PrivilegeModelToProto
// goverter:extend github.com/lasthearth/vsservice/internal/donate/internal/goverter:PtrStringToString
// goverter:extend github.com/lasthearth/vsservice/internal/donate/internal/goverter:PurchaseStatusToString
// goverter:extend github.com/lasthearth/vsservice/internal/donate/internal/goverter:TxTypeToString
type Mapper interface {
	// DiscountActive and EffectivePrice are clock-dependent, so the mapper does
	// not compute them — Service.fillNowFieldsAt stamps both from one `now`.
	// Category is joined from the captured kit, not stored on the item —
	// Service fills it on the read/create/update paths.
	// goverter:ignore state sizeCache unknownFields DiscountActive EffectivePrice Category
	// goverter:map ImageURL ImageUrl
	// goverter:map Type ItemType | github.com/lasthearth/vsservice/internal/donate/internal/goverter:ItemTypeModelToProto
	ToShopItemProto(*model.ShopItem) *donatev1.ShopItem
	ToShopItemsProto([]*model.ShopItem) []*donatev1.ShopItem

	// UserRpName lives on verification_requests, not on the stored purchase;
	// Service resolves it after mapping instead of adding it to the write model.
	// goverter:ignore state sizeCache unknownFields UserRpName
	// goverter:map PlayerID PlayerId
	// goverter:map ItemID ItemId
	// goverter:map Status Status | github.com/lasthearth/vsservice/internal/donate/internal/goverter:PurchaseStatusToString
	// goverter:map IssuedBy IssuedBy | github.com/lasthearth/vsservice/internal/donate/internal/goverter:PtrStringToString
	ToPurchaseProto(*model.Purchase) *donatev1.Purchase
	ToPurchasesProto([]*model.Purchase) []*donatev1.Purchase

	// goverter:ignore state sizeCache unknownFields
	// goverter:map PlayerID PlayerId
	// goverter:map PurchaseID PurchaseId
	// goverter:map Type Type | github.com/lasthearth/vsservice/internal/donate/internal/goverter:TxTypeToString
	ToTransactionProto(*model.Transaction) *donatev1.Transaction
	ToTransactionsProto([]*model.Transaction) []*donatev1.Transaction

	// UserRpName is joined from verification_requests by Service, in one batch
	// for wallet lists.
	// goverter:ignore state sizeCache unknownFields UserRpName
	// goverter:map PlayerID PlayerId
	ToWalletBalanceProto(*model.Wallet) *donatev1.WalletBalance
	ToWalletBalancesProto([]*model.Wallet) []*donatev1.WalletBalance
}
