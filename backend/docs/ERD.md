# Diagrama ER

Este diagrama resume as tabelas geradas pelos models em `internal/models`.

```mermaid
erDiagram
    ASSETS {
        uuid id PK
        text ticker UK
        text name
        timestamp created_at
        timestamp updated_at
    }

    TICKER_HISTORIES {
        uuid id PK
        uuid asset_id FK
        text ticker
        timestamp created_at
        timestamp updated_at
    }

    EVENTS {
        uuid id PK
        uuid asset_id FK
        text event_type
        timestamp occurred_at
        int sequence
        timestamp created_at
        timestamp updated_at
    }

    PURCHASE_DETAILS {
        uuid id PK
        uuid event_id FK
        numeric quantity
        numeric unit_price
        numeric fees
        numeric total_cost
        text broker
        timestamp created_at
        timestamp updated_at
    }

    SALE_DETAILS {
        uuid id PK
        uuid event_id FK
        numeric quantity
        numeric unit_price
        numeric fees
        numeric total_proceeds
        text broker
        boolean is_day_trade
        timestamp created_at
        timestamp updated_at
    }

    SPLIT_DETAILS {
        uuid id PK
        uuid event_id FK
        numeric factor
        numeric quantity_before
        numeric quantity_after
        timestamp created_at
        timestamp updated_at
    }

    BONUS_DETAILS {
        uuid id PK
        uuid event_id FK
        numeric quantity
        numeric assigned_cost
        timestamp created_at
        timestamp updated_at
    }

    TICKER_CHANGE_DETAILS {
        uuid id PK
        uuid event_id FK
        text new_ticker
        text reason
        timestamp created_at
        timestamp updated_at
    }

    EARNING_DETAILS {
        uuid id PK
        uuid event_id FK
        text earning_type
        numeric quantity_held
        numeric value_per_share
        numeric withheld_tax
        numeric gross_value
        numeric net_value
        text payment_date
        timestamp created_at
        timestamp updated_at
    }

    POSITIONS {
        uuid id PK
        uuid asset_id FK
        numeric quantity
        numeric average_price
        timestamp created_at
        timestamp updated_at
    }

    MONTHLY_RESULTS {
        uuid id PK
        uuid asset_id FK
        date month
        numeric common_result
        numeric day_trade_result
        numeric common_sales_total
        numeric common_loss_carried_forward
        numeric day_trade_loss_carried_forward
        timestamp created_at
        timestamp updated_at
    }

    ASSETS ||--o{ TICKER_HISTORIES : has
    ASSETS ||--o{ EVENTS : records
    ASSETS ||--|| POSITIONS : current_state
    ASSETS ||--o{ MONTHLY_RESULTS : monthly_by_asset

    EVENTS ||--|| PURCHASE_DETAILS : purchase
    EVENTS ||--|| SALE_DETAILS : sale
    EVENTS ||--|| SPLIT_DETAILS : split
    EVENTS ||--|| BONUS_DETAILS : bonus
    EVENTS ||--|| TICKER_CHANGE_DETAILS : ticker_change
    EVENTS ||--|| EARNING_DETAILS : earning
```

## Observações

- `MONTHLY_RESULTS` também possui uma linha consolidada por mês, com `asset_id = NULL`.
- `EVENTS` é a fonte de verdade do histórico.
- `POSITIONS` e `MONTHLY_RESULTS` são derivados e podem ser recalculados.
