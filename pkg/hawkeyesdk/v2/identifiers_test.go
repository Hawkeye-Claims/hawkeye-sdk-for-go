package hawkeye_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestFileNumberConversions(t *testing.T) {
	for _, text := range []string{"20110000", "26110045", "29119999"} {
		number, err := hawkeye.ParseFileNumber(text)
		if err != nil || number.String() != text || number.Validate() != nil {
			t.Fatalf("parse %q: %v, %v", text, number, err)
		}
		numeric, err := hawkeye.NewFileNumber(number.Int64())
		if err != nil || numeric != number {
			t.Fatalf("numeric round trip: %v, %v", numeric, err)
		}
		data, err := json.Marshal(number)
		if err != nil || string(data) != text {
			t.Fatalf("JSON number: %s, %v", data, err)
		}
		var decoded hawkeye.FileNumber
		if err := json.Unmarshal(data, &decoded); err != nil || decoded != number {
			t.Fatalf("JSON round trip: %v, %v", decoded, err)
		}
	}
	for _, text := range []string{
		"", "0", "-26110045", "+26110045", "026110045", "261100450",
		"2611004", "26120045", "30110045", " 26110045", "26110045 ",
		"26110045\n", "26-11-0045", "26 110045", "２６１１００４５",
	} {
		if _, err := hawkeye.ParseFileNumber(text); !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Errorf("accepted %q: %v", text, err)
		}
	}
	for _, n := range []int64{0, -26110045, 261100450, 30110045} {
		if _, err := hawkeye.NewFileNumber(n); !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Errorf("accepted %d: %v", n, err)
		}
	}
}

func TestExtractFileNumbers(t *testing.T) {
	text := "claim (26110045), 20110000; 26110045. " +
		"26 110045 26-11-0045 126110045 261100450 x26110045 26110045x " +
		"_26110045 26110045_ 29119999"
	want := []hawkeye.FileNumber{26110045, 20110000, 26110045, 29119999}
	if got := hawkeye.ExtractFileNumbers(text); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := hawkeye.ExtractFileNumbers("26 11 0045"); len(got) != 0 {
		t.Fatalf("joined fragments: %v", got)
	}
}

func TestVINValidation(t *testing.T) {
	for _, text := range []string{"1G1YY26U875100001", "1g1yy26u875100001", "ABC123", "1", "11111111111111111"} {
		vin, err := hawkeye.ParseVIN(text)
		if err != nil || vin.String() != text || vin.Validate() != nil {
			t.Errorf("rejected %q: %v", text, err)
		}
	}
	for _, text := range []string{"", "123456789012345678", "1I123", "1O123", "1Q123", "abcq", " ABC123", "ABC123 ", "ABC-123", "ÄBC123", "ABC\n123", "ＡBC123", "ſBC123"} {
		if _, err := hawkeye.ParseVIN(text); !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Errorf("accepted %q: %v", text, err)
		}
	}
	// Format validation does not run implicitly on historical response data.
	var historical hawkeye.VIN
	if err := json.Unmarshal([]byte(`"legacy unknown"`), &historical); err != nil || historical != "legacy unknown" {
		t.Fatalf("historical VIN: %q, %v", historical, err)
	}
}
