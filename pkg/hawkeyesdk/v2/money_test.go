package hawkeye_test

import (
	"encoding/json"
	"errors"
	"math"
	"testing"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestMoneyDecimalAndWireFormat(t *testing.T) {
	for _, tc := range []struct {
		input string
		cents int64
		wire  string
	}{
		{"0", 0, "0.00"}, {"-0.005", -1, "-0.01"}, {"0.005", 1, "0.01"},
		{"1.0049", 100, "1.00"}, {"-1.0049", -100, "-1.00"},
		{"1.005", 101, "1.01"}, {"-1.005", -101, "-1.01"},
		{"1.2345e2", 12345, "123.45"}, {"5e-3", 1, "0.01"},
		{"90071992547409.93", 9007199254740993, "90071992547409.93"},
		{"92233720368547758.07", math.MaxInt64, "92233720368547758.07"},
		{"-92233720368547758.08", math.MinInt64, "-92233720368547758.08"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			m, err := hawkeye.ParseMoney(tc.input)
			if err != nil || m.Cents() != tc.cents {
				t.Fatalf("got %d, %v; want %d", m.Cents(), err, tc.cents)
			}
			wire, err := json.Marshal(m)
			if err != nil || string(wire) != tc.wire {
				t.Fatalf("wire %s, %v; want %s", wire, err, tc.wire)
			}
			var roundTrip hawkeye.Money
			if err := json.Unmarshal(wire, &roundTrip); err != nil || roundTrip != m {
				t.Fatalf("round trip %d, %v", roundTrip, err)
			}
		})
	}
	for _, input := range []string{"", "NaN", "Inf", "1/2", "0x10", "+1", "01", ".5", "1.", `"1"`, "null", " 1", "1e1000000000"} {
		if _, err := hawkeye.ParseMoney(input); !errors.Is(err, hawkeye.ErrInvalidArithmetic) {
			t.Errorf("input %q: expected invalid decimal, got %v", input, err)
		}
	}
	for _, input := range []string{"92233720368547758.075", "-92233720368547758.085"} {
		if _, err := hawkeye.ParseMoney(input); !errors.Is(err, hawkeye.ErrOverflow) {
			t.Errorf("input %q: expected overflow, got %v", input, err)
		}
	}
	var nullable *hawkeye.Money
	if err := json.Unmarshal([]byte("null"), &nullable); err != nil || nullable != nil {
		t.Fatalf("null money: %v, %v", nullable, err)
	}
	if err := json.Unmarshal([]byte("0"), &nullable); err != nil || nullable == nil || *nullable != 0 {
		t.Fatalf("zero money: %v, %v", nullable, err)
	}
}

func TestMoneyArithmetic(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  func() (hawkeye.Money, error)
		want hawkeye.Money
		err  error
	}{
		{"add", func() (hawkeye.Money, error) { return hawkeye.Money(100).Add(-150) }, -50, nil},
		{"subtract", func() (hawkeye.Money, error) { return hawkeye.Money(-100).Subtract(-150) }, 50, nil},
		{"multiply half", func() (hawkeye.Money, error) { return hawkeye.Money(1).Multiply("0.5") }, 1, nil},
		{"multiply negative half", func() (hawkeye.Money, error) { return hawkeye.Money(1).Multiply("-0.5") }, -1, nil},
		{"multiply below half", func() (hawkeye.Money, error) { return hawkeye.Money(-1).Multiply("0.499") }, 0, nil},
		{"divide half", func() (hawkeye.Money, error) { return hawkeye.Money(3).Divide("2") }, 2, nil},
		{"divide negative half", func() (hawkeye.Money, error) { return hawkeye.Money(3).Divide("-2") }, -2, nil},
		{"divide below half", func() (hawkeye.Money, error) { return hawkeye.Money(-1).Divide("3") }, 0, nil},
		{"percentage", func() (hawkeye.Money, error) { return hawkeye.Money(100).Percentage("7.5") }, 8, nil},
		{"negative percentage", func() (hawkeye.Money, error) { return hawkeye.Money(-100).Percentage("7.5") }, -8, nil},
		{"percentage single rounding", func() (hawkeye.Money, error) { return hawkeye.Money(1).Percentage("49.9") }, 0, nil},
		{"add max overflow", func() (hawkeye.Money, error) { return hawkeye.Money(math.MaxInt64).Add(1) }, 0, hawkeye.ErrOverflow},
		{"add min overflow", func() (hawkeye.Money, error) { return hawkeye.Money(math.MinInt64).Add(-1) }, 0, hawkeye.ErrOverflow},
		{"subtract min overflow", func() (hawkeye.Money, error) { return hawkeye.Money(math.MinInt64).Subtract(1) }, 0, hawkeye.ErrOverflow},
		{"subtract max overflow", func() (hawkeye.Money, error) { return hawkeye.Money(math.MaxInt64).Subtract(-1) }, 0, hawkeye.ErrOverflow},
		{"subtract min safe", func() (hawkeye.Money, error) { return hawkeye.Money(-1).Subtract(math.MinInt64) }, math.MaxInt64, nil},
		{"multiply overflow", func() (hawkeye.Money, error) { return hawkeye.Money(math.MinInt64).Multiply("-1") }, 0, hawkeye.ErrOverflow},
		{"divide overflow", func() (hawkeye.Money, error) { return hawkeye.Money(math.MinInt64).Divide("-1") }, 0, hawkeye.ErrOverflow},
		{"percentage overflow", func() (hawkeye.Money, error) { return hawkeye.Money(math.MaxInt64).Percentage("200") }, 0, hawkeye.ErrOverflow},
		{"zero divisor", func() (hawkeye.Money, error) { return hawkeye.Money(1).Divide("0") }, 0, hawkeye.ErrDivisionByZero},
		{"negative zero divisor", func() (hawkeye.Money, error) { return hawkeye.Money(0).Divide("-0.0") }, 0, hawkeye.ErrDivisionByZero},
		{"invalid multiply", func() (hawkeye.Money, error) { return hawkeye.Money(1).Multiply("NaN") }, 0, hawkeye.ErrInvalidArithmetic},
		{"invalid divide", func() (hawkeye.Money, error) { return hawkeye.Money(1).Divide("1/2") }, 0, hawkeye.ErrInvalidArithmetic},
		{"invalid percentage", func() (hawkeye.Money, error) { return hawkeye.Money(1).Percentage("Inf") }, 0, hawkeye.ErrInvalidArithmetic},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.run()
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("got %d, %v; want %d, %v", got, err, tc.want, tc.err)
			}
		})
	}
}
