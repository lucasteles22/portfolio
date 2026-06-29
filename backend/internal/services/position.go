package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"portfolio/internal/models"
)

type positionReplayResult struct {
	Quantity     decimal.Decimal
	AveragePrice decimal.Decimal
}

func replayPositionUntil(events []models.Event, stopAt *uuid.UUID) (positionReplayResult, error) {
	state := positionReplayResult{Quantity: decimal.Zero, AveragePrice: decimal.Zero}

	for _, event := range events {
		if stopAt != nil && event.ID == *stopAt {
			break
		}
		nextState, err := applyEventToPosition(state, event)
		if err != nil {
			return positionReplayResult{}, err
		}
		state = nextState
	}

	return state, nil
}

func applyEventToPosition(state positionReplayResult, event models.Event) (positionReplayResult, error) {
	switch event.EventType {
	case models.EventTypePurchase:
		if event.Purchase == nil {
			return positionReplayResult{}, fmt.Errorf("evento de compra sem detalhe")
		}
		totalQuantity := state.Quantity.Add(event.Purchase.Quantity)
		if totalQuantity.Equal(decimal.Zero) {
			return positionReplayResult{}, nil
		}
		totalCost := state.Quantity.Mul(state.AveragePrice).Add(event.Purchase.TotalCost)
		return positionReplayResult{
			Quantity:     totalQuantity,
			AveragePrice: totalCost.Div(totalQuantity),
		}, nil
	case models.EventTypeSale:
		if event.Sale == nil {
			return positionReplayResult{}, fmt.Errorf("evento de venda sem detalhe")
		}
		if event.Sale.Quantity.GreaterThan(state.Quantity) {
			return positionReplayResult{}, fmt.Errorf("venda de quantidade maior que a posição disponível")
		}
		return positionReplayResult{
			Quantity:     state.Quantity.Sub(event.Sale.Quantity),
			AveragePrice: state.AveragePrice,
		}, nil
	case models.EventTypeSplit:
		if event.Split == nil {
			return positionReplayResult{}, fmt.Errorf("evento de split sem detalhe")
		}
		if event.Split.Factor.Equal(decimal.Zero) {
			return positionReplayResult{}, fmt.Errorf("fator de split não pode ser zero")
		}
		return positionReplayResult{
			Quantity:     state.Quantity.Mul(event.Split.Factor),
			AveragePrice: state.AveragePrice.Div(event.Split.Factor),
		}, nil
	case models.EventTypeBonus:
		if event.Bonus == nil {
			return positionReplayResult{}, fmt.Errorf("evento de bonificação sem detalhe")
		}
		totalQuantity := state.Quantity.Add(event.Bonus.Quantity)
		if totalQuantity.Equal(decimal.Zero) {
			return positionReplayResult{}, nil
		}
		totalCost := state.Quantity.Mul(state.AveragePrice).Add(event.Bonus.AssignedCost)
		return positionReplayResult{
			Quantity:     totalQuantity,
			AveragePrice: totalCost.Div(totalQuantity),
		}, nil
	case models.EventTypeTickerChange:
		return state, nil
	case models.EventTypeEarning:
		return state, nil
	default:
		return positionReplayResult{}, fmt.Errorf("tipo de evento desconhecido: %s", event.EventType)
	}
}

// RecalculatePosition recompõe a posição do ativo inteiramente a partir do histórico de eventos.
func RecalculatePosition(ctx context.Context, db *gorm.DB, assetID uuid.UUID) error {
	var events []models.Event
	if err := db.WithContext(ctx).
		Preload("Purchase").
		Preload("Sale").
		Preload("Split").
		Preload("Bonus").
		Preload("TickerChange").
		Preload("Earning").
		Where("asset_id = ?", assetID).
		Order("occurred_at ASC, sequence ASC").
		Find(&events).Error; err != nil {
		return err
	}

	state, err := replayPositionUntil(events, nil)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	position := models.Position{
		ID:           newUUID(),
		AssetID:      assetID,
		Quantity:     state.Quantity,
		AveragePrice: state.AveragePrice,
		UpdatedAt:    now,
		CreatedAt:    now,
	}

	return db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "asset_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"quantity", "average_price", "updated_at"}),
	}).Create(&position).Error
}

// positionAtEvent recalcula quantidade e preço médio imediatamente antes de um evento específico.
func positionAtEvent(ctx context.Context, db *gorm.DB, assetID uuid.UUID, stopAt uuid.UUID) (positionReplayResult, error) {
	var events []models.Event
	if err := db.WithContext(ctx).
		Preload("Purchase").
		Preload("Sale").
		Preload("Split").
		Preload("Bonus").
		Preload("TickerChange").
		Preload("Earning").
		Where("asset_id = ?", assetID).
		Order("occurred_at ASC, sequence ASC").
		Find(&events).Error; err != nil {
		return positionReplayResult{}, err
	}

	return replayPositionUntil(events, &stopAt)
}

func currentPosition(ctx context.Context, db *gorm.DB, assetID uuid.UUID) (*models.Position, error) {
	var position models.Position
	if err := db.WithContext(ctx).First(&position, "asset_id = ?", assetID).Error; err != nil {
		return nil, err
	}
	return &position, nil
}
