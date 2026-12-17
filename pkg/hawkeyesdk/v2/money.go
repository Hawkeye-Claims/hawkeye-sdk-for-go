package hawkeye

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// Money stores signed cents, without currency or payment direction.
// Use *Money for nullable API values. Money(0) is a recorded zero.
type Money int64

var decimalPattern = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

// decimal parses JSON decimal syntax, never a binary floating-point value.
func decimal(text string) (*big.Rat, error) {
	if len(text) > 256 || !decimalPattern.MatchString(text) {
		return nil, fmt.Errorf("%w: invalid decimal", ErrInvalidArithmetic)
	}
	// Bound exponents before allocating powers of ten.
	if i := strings.IndexAny(text, "eE"); i >= 0 {
		exp, ok := new(big.Int).SetString(text[i+1:], 10)
		if !ok || !exp.IsInt64() || exp.Int64() < -1000 || exp.Int64() > 1000 {
			return nil, fmt.Errorf("%w: decimal exponent out of range", ErrInvalidArithmetic)
		}
	}
	r, ok := new(big.Rat).SetString(text)
	if !ok {
		return nil, ErrInvalidArithmetic
	}
	return r, nil
}

func rounded(r *big.Rat) (Money, error) {
	q, rem := new(big.Int), new(big.Int)
	q.QuoRem(r.Num(), r.Denom(), rem)
	if new(big.Int).Lsh(new(big.Int).Abs(rem), 1).Cmp(r.Denom()) >= 0 {
		q.Add(q, big.NewInt(int64(r.Sign())))
	}
	if !q.IsInt64() {
		return 0, ErrOverflow
	}
	return Money(q.Int64()), nil
}

// ParseMoney converts decimal major units to cents, rounding halves away from zero.
func ParseMoney(majorUnits string) (Money, error) {
	r, err := decimal(majorUnits)
	if err != nil {
		return 0, err
	}
	return rounded(r.Mul(r, big.NewRat(100, 1)))
}

func (m Money) Cents() int64 { return int64(m) }

func (m Money) MarshalJSON() ([]byte, error) {
	return []byte(new(big.Rat).SetFrac(big.NewInt(int64(m)), big.NewInt(100)).FloatString(2)), nil
}

func (m *Money) UnmarshalJSON(data []byte) error {
	value, err := ParseMoney(string(data))
	if err == nil {
		*m = value
	}
	return err
}

func (m Money) Add(other Money) (Money, error) {
	return rounded(new(big.Rat).Add(big.NewRat(int64(m), 1), big.NewRat(int64(other), 1)))
}

func (m Money) Subtract(other Money) (Money, error) {
	return rounded(new(big.Rat).Sub(big.NewRat(int64(m), 1), big.NewRat(int64(other), 1)))
}

// Multiply applies a decimal factor, such as "1.075", with one final rounding.
func (m Money) Multiply(factor string) (Money, error) {
	r, err := decimal(factor)
	if err != nil {
		return 0, err
	}
	return rounded(r.Mul(big.NewRat(int64(m), 1), r))
}

func (m Money) Divide(divisor string) (Money, error) {
	r, err := decimal(divisor)
	if err != nil {
		return 0, err
	}
	if r.Sign() == 0 {
		return 0, ErrDivisionByZero
	}
	return rounded(r.Quo(big.NewRat(int64(m), 1), r))
}

// Percentage returns the given percent of m. "7.5" means 7.5 percent.
func (m Money) Percentage(percent string) (Money, error) {
	r, err := decimal(percent)
	if err != nil {
		return 0, err
	}
	r.Quo(r, big.NewRat(100, 1))
	return rounded(r.Mul(big.NewRat(int64(m), 1), r))
}
