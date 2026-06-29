# Estrutura das Tabelas

Este documento resume as tabelas geradas pelos models em `internal/models`.

## Visão Geral

- `assets` é a tabela raiz dos ativos.
- `ticker_histories` guarda o histórico de tickers de um ativo.
- `events` é a tabela mãe imutável de toda movimentação.
- Cada evento possui exatamente um detalhe em uma tabela filha:
  - `purchase_details`
  - `sale_details`
  - `split_details`
  - `bonus_details`
  - `ticker_change_details`
  - `earning_details`
- `positions` armazena o estado derivado atual de cada ativo.
- `monthly_results` armazena o resultado mensal bruto, com linha consolidada e, opcionalmente, linhas por ativo.

## assets

Tabela dos ativos cadastrados.

Campos:

- `id` UUID, chave primária
- `ticker` texto, obrigatório, único
- `name` texto, opcional
- `created_at` timestamp, obrigatório
- `updated_at` timestamp, obrigatório

Relações:

- 1:N com `events`
- 1:N com `ticker_histories`
- 1:1 com `positions`

## ticker_histories

Tabela de histórico de tickers para resolver identificadores antigos.

Campos:

- `id` UUID, chave primária
- `asset_id` UUID, obrigatório
- `ticker` texto, obrigatório
- `created_at` timestamp, obrigatório
- `updated_at` timestamp, obrigatório

Restrições:

- índice único composto em `(asset_id, ticker)`

Relações:

- N:1 com `assets`

## events

Tabela mãe imutável de movimentações.

Campos:

- `id` UUID, chave primária
- `asset_id` UUID, obrigatório
- `event_type` texto, obrigatório
- `occurred_at` timestamp, obrigatório
- `sequence` inteiro, obrigatório
- `created_at` timestamp, obrigatório
- `updated_at` timestamp, obrigatório

Restrições:

- índice único composto em `(asset_id, occurred_at, sequence)`

Relações:

- N:1 com `assets`
- 1:1 com um detalhe específico, conforme `event_type`

## purchase_details

Detalhe de evento de compra.

Campos:

- `id` UUID, chave primária
- `event_id` UUID, obrigatório
- `quantity` numérico
- `unit_price` numérico
- `fees` numérico
- `total_cost` numérico
- `broker` texto
- `created_at` timestamp
- `updated_at` timestamp

Restrições:

- `event_id` único

## sale_details

Detalhe de evento de venda.

Campos:

- `id` UUID, chave primária
- `event_id` UUID, obrigatório
- `quantity` numérico
- `unit_price` numérico
- `fees` numérico
- `total_proceeds` numérico
- `broker` texto
- `is_day_trade` booleano, padrão `false`
- `created_at` timestamp
- `updated_at` timestamp

Restrições:

- `event_id` único

## split_details

Detalhe de evento de split/inplit.

Campos:

- `id` UUID, chave primária
- `event_id` UUID, obrigatório
- `factor` numérico
- `quantity_before` numérico
- `quantity_after` numérico
- `created_at` timestamp
- `updated_at` timestamp

Restrições:

- `event_id` único

## bonus_details

Detalhe de evento de bonificação.

Campos:

- `id` UUID, chave primária
- `event_id` UUID, obrigatório
- `quantity` numérico
- `assigned_cost` numérico
- `created_at` timestamp
- `updated_at` timestamp

Restrições:

- `event_id` único

## ticker_change_details

Detalhe de evento de mudança de ticker.

Campos:

- `id` UUID, chave primária
- `event_id` UUID, obrigatório
- `new_ticker` texto
- `reason` texto
- `created_at` timestamp
- `updated_at` timestamp

Restrições:

- `event_id` único

## earning_details

Detalhe de evento de provento.

Campos:

- `id` UUID, chave primária
- `event_id` UUID, obrigatório
- `earning_type` texto
- `quantity_held` numérico
- `value_per_share` numérico
- `withheld_tax` numérico
- `gross_value` numérico
- `net_value` numérico
- `payment_date` texto
- `created_at` timestamp
- `updated_at` timestamp

Restrições:

- `event_id` único

## positions

Estado derivado atual de cada ativo.

Campos:

- `id` UUID, chave primária
- `asset_id` UUID, obrigatório
- `quantity` numérico
- `average_price` numérico
- `updated_at` timestamp
- `created_at` timestamp

Restrições:

- `asset_id` único

## monthly_results

Resultado mensal bruto apurado a partir das vendas.

Campos:

- `id` UUID, chave primária
- `asset_id` UUID, opcional
- `month` date, obrigatório
- `common_result` numérico
- `day_trade_result` numérico
- `common_sales_total` numérico
- `common_loss_carried_forward` numérico
- `day_trade_loss_carried_forward` numérico
- `created_at` timestamp
- `updated_at` timestamp

Regras de uso:

- Quando `asset_id` é `NULL`, a linha é o consolidado do mês.
- Quando `asset_id` está preenchido, a linha é específica do ativo.

Restrições:

- índice único composto em `(asset_id, month)` para linhas por ativo
- índice único parcial em `month` quando `asset_id IS NULL` para o consolidado

## Observações

- Quantidades e valores monetários usam `decimal.Decimal`, não `float`.
- `events` é a fonte de verdade do histórico.
- `positions` e `monthly_results` são derivados e podem ser recalculados a qualquer momento.
