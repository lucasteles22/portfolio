package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Asset representa o ativo principal que concentra o histórico de eventos e permite resolver tickers antigos.
type Asset struct {
	ID        uuid.UUID       `gorm:"type:uuid;primaryKey"`
	Ticker    string          `gorm:"type:text;not null;uniqueIndex"`
	Name      string          `gorm:"type:text"`
	CreatedAt time.Time       `gorm:"not null"`
	UpdatedAt time.Time       `gorm:"not null"`
	Events    []Event         `gorm:"foreignKey:AssetID"`
	Histories []TickerHistory `gorm:"foreignKey:AssetID"`
	Position  Position        `gorm:"foreignKey:AssetID"`
}

// TickerHistory guarda o ticker usado em algum momento para resolver entradas históricas sem consultar o ticker atual do ativo.
type TickerHistory struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	AssetID   uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_ticker_history_ticker"`
	Ticker    string    `gorm:"type:text;not null;uniqueIndex:idx_ticker_history_ticker"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

// Event é a linha mãe imutável de cada movimentação e carrega exatamente um detalhe conforme o tipo.
type Event struct {
	ID           uuid.UUID           `gorm:"type:uuid;primaryKey"`
	AssetID      uuid.UUID           `gorm:"type:uuid;not null;index;uniqueIndex:idx_event_asset_occured_sequence"`
	EventType    EventType           `gorm:"type:text;not null;index"`
	OccurredAt   time.Time           `gorm:"not null;uniqueIndex:idx_event_asset_occured_sequence"`
	Sequence     int64               `gorm:"not null;uniqueIndex:idx_event_asset_occured_sequence"`
	CreatedAt    time.Time           `gorm:"not null"`
	UpdatedAt    time.Time           `gorm:"not null"`
	Purchase     *PurchaseDetail     `gorm:"constraint:OnDelete:CASCADE;foreignKey:EventID"`
	Sale         *SaleDetail         `gorm:"constraint:OnDelete:CASCADE;foreignKey:EventID"`
	Split        *SplitDetail        `gorm:"constraint:OnDelete:CASCADE;foreignKey:EventID"`
	Bonus        *BonusDetail        `gorm:"constraint:OnDelete:CASCADE;foreignKey:EventID"`
	TickerChange *TickerChangeDetail `gorm:"constraint:OnDelete:CASCADE;foreignKey:EventID"`
	Earning      *EarningDetail      `gorm:"constraint:OnDelete:CASCADE;foreignKey:EventID"`
}

// EventType identifica a natureza da movimentação para que a regra contábil certa seja aplicada.
type EventType string

const (
	EventTypePurchase     EventType = "PURCHASE"
	EventTypeSale         EventType = "SALE"
	EventTypeSplit        EventType = "SPLIT"
	EventTypeBonus        EventType = "BONUS"
	EventTypeTickerChange EventType = "TICKER_CHANGE"
	EventTypeEarning      EventType = "EARNING"
)

// PurchaseDetail armazena os dados da compra e o custo total calculado pela aplicação.
type PurchaseDetail struct {
	ID        uuid.UUID       `gorm:"type:uuid;primaryKey"`
	EventID   uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex"`
	Quantity  decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	UnitPrice decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	Fees      decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	TotalCost decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	Broker    string          `gorm:"type:text;not null"`
	CreatedAt time.Time       `gorm:"not null"`
	UpdatedAt time.Time       `gorm:"not null"`
}

// SaleDetail armazena os dados da venda e o valor total calculado pela aplicação.
type SaleDetail struct {
	ID            uuid.UUID       `gorm:"type:uuid;primaryKey"`
	EventID       uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex"`
	Quantity      decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	UnitPrice     decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	Fees          decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	TotalProceeds decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	Broker        string          `gorm:"type:text;not null"`
	IsDayTrade    bool            `gorm:"not null;default:false"`
	CreatedAt     time.Time       `gorm:"not null"`
	UpdatedAt     time.Time       `gorm:"not null"`
}

// SplitDetail guarda o fator de desdobramento e a quantidade antes e depois do evento.
type SplitDetail struct {
	ID             uuid.UUID       `gorm:"type:uuid;primaryKey"`
	EventID        uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex"`
	Factor         decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	QuantityBefore decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	QuantityAfter  decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	CreatedAt      time.Time       `gorm:"not null"`
	UpdatedAt      time.Time       `gorm:"not null"`
}

// BonusDetail guarda a bonificação e o custo atribuído ao lote recebido.
type BonusDetail struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey"`
	EventID      uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex"`
	Quantity     decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	AssignedCost decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	CreatedAt    time.Time       `gorm:"not null"`
	UpdatedAt    time.Time       `gorm:"not null"`
}

// TickerChangeDetail registra a mudança de ticker sem alterar posição nem custo médio.
type TickerChangeDetail struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	EventID   uuid.UUID `gorm:"type:uuid;not null;uniqueIndex"`
	NewTicker string    `gorm:"type:text;not null"`
	Reason    string    `gorm:"type:text;not null"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

// EarningType diferencia o tipo de provento para preservar a origem contábil.
type EarningType string

const (
	EarningTypeDividend     EarningType = "DIVIDEND"
	EarningTypeInterest     EarningType = "INTEREST"
	EarningTypeJCP          EarningType = "JCP"
	EarningTypeAmortization EarningType = "AMORTIZATION"
)

// EarningDetail guarda o cálculo bruto e líquido do provento.
type EarningDetail struct {
	ID            uuid.UUID       `gorm:"type:uuid;primaryKey"`
	EventID       uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex"`
	EarningType   EarningType     `gorm:"type:text;not null"`
	QuantityHeld  decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	ValuePerShare decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	WithheldTax   decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	GrossValue    decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	NetValue      decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	PaymentDate   string          `gorm:"type:text;not null"`
	CreatedAt     time.Time       `gorm:"not null"`
	UpdatedAt     time.Time       `gorm:"not null"`
}

// Position representa o estado derivado do ativo e nunca deve ser editado manualmente.
type Position struct {
	ID           uuid.UUID       `gorm:"type:uuid;primaryKey"`
	AssetID      uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex"`
	Quantity     decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	AveragePrice decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	UpdatedAt    time.Time       `gorm:"not null"`
	CreatedAt    time.Time       `gorm:"not null"`
}

// MonthlyResult concentra o resultado de vendas do mês, separado entre operação comum e day trade.
type MonthlyResult struct {
	ID                         uuid.UUID       `gorm:"type:uuid;primaryKey"`
	AssetID                    *uuid.UUID      `gorm:"type:uuid;uniqueIndex:idx_monthly_result_asset_month"`
	Month                      time.Time       `gorm:"type:date;not null;uniqueIndex:idx_monthly_result_asset_month"`
	CommonResult               decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	DayTradeResult             decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	CommonSalesTotal           decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	CommonLossCarriedForward   decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	DayTradeLossCarriedForward decimal.Decimal `gorm:"type:numeric(36,12);not null"`
	CreatedAt                  time.Time       `gorm:"not null"`
	UpdatedAt                  time.Time       `gorm:"not null"`
}
