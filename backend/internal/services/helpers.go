package services

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func newUUID() uuid.UUID {
	return uuid.New()
}

func firstDayOfMonth(t time.Time) time.Time {
	utc := t.UTC()
	return time.Date(utc.Year(), utc.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func monthBounds(t time.Time) (time.Time, time.Time) {
	start := firstDayOfMonth(t)
	return start, start.AddDate(0, 1, 0)
}

func mustPositive(name string, value decimal.Decimal) error {
	if !value.GreaterThan(decimal.Zero) {
		return fmt.Errorf("%s deve ser maior que zero", name)
	}
	return nil
}

func mustNonNegative(name string, value decimal.Decimal) error {
	if value.IsNegative() {
		return fmt.Errorf("%s não pode ser negativo", name)
	}
	return nil
}

func isZeroOrOne(value decimal.Decimal) bool {
	return value.Equal(decimal.Zero) || value.Equal(decimal.NewFromInt(1))
}

func decimalFromInt(v int64) decimal.Decimal {
	return decimal.NewFromInt(v)
}

func decimalPow(base, exp decimal.Decimal) (decimal.Decimal, error) {
	if !exp.Equal(exp.Floor()) || exp.IsNegative() {
		return decimal.Decimal{}, errors.New("expoente inválido")
	}
	result := decimal.NewFromInt(1)
	remaining := exp.IntPart()
	for remaining > 0 {
		result = result.Mul(base)
		remaining--
	}
	return result, nil
}

func almostEqual(a, b decimal.Decimal) bool {
	diff := a.Sub(b).Abs()
	return diff.LessThan(decimal.RequireFromString("0.000000000001"))
}

func minDecimal(a, b decimal.Decimal) decimal.Decimal {
	if a.LessThan(b) {
		return a
	}
	return b
}

func maxDecimal(a, b decimal.Decimal) decimal.Decimal {
	if a.GreaterThan(b) {
		return a
	}
	return b
}

func roundForDisplay(value decimal.Decimal) string {
	return value.Round(int32(math.Min(12, 12))).StringFixed(2)
}
