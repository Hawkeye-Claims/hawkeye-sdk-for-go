package hawkeye

import (
	"fmt"
	"regexp"
	"strconv"
)

// FileNumber is the public claim reference, not an internal claim ID.
// Conversions validate format, not existence. JSON decoding remains permissive
// so historical response values can still be read.
type FileNumber int64

var fileNumberPattern = regexp.MustCompile(`^2[0-9]11[0-9]{4}$`)
var fileNumberTokens = regexp.MustCompile(`\b2[0-9]11[0-9]{4}\b`)

func (f FileNumber) String() string { return strconv.FormatInt(int64(f), 10) }
func (f FileNumber) Int64() int64   { return int64(f) }

func (f FileNumber) Validate() error {
	if !fileNumberPattern.MatchString(f.String()) {
		return fmt.Errorf("%w: invalid file number %q", ErrInvalidInput, f.String())
	}
	return nil
}

func ParseFileNumber(text string) (FileNumber, error) {
	if !fileNumberPattern.MatchString(text) {
		return 0, fmt.Errorf("%w: invalid file number %q", ErrInvalidInput, text)
	}
	n, err := strconv.ParseInt(text, 10, 64)
	return FileNumber(n), err
}

func NewFileNumber(number int64) (FileNumber, error) {
	f := FileNumber(number)
	return f, f.Validate()
}

// ExtractFileNumbers returns whole tokens in source order, including duplicates.
// It never joins fragments or accepts tokens embedded in words or longer numbers.
func ExtractFileNumbers(text string) []FileNumber {
	matches := fileNumberTokens.FindAllString(text, -1)
	result := make([]FileNumber, 0, len(matches))
	for _, match := range matches {
		n, _ := ParseFileNumber(match)
		result = append(result, n)
	}
	return result
}

// VIN holds a vehicle identification number. Validate is opt-in on responses.
// It accepts 1–17 ASCII letters or digits, excluding I, O and Q, case-insensitively.
// Short historical VINs are allowed. No check digit or external lookup is used.
type VIN string

func (v VIN) String() string { return string(v) }

func (v VIN) Validate() error {
	if len(v) == 0 || len(v) > 17 {
		return fmt.Errorf("%w: VIN must contain 1 to 17 characters", ErrInvalidInput)
	}
	for _, c := range v {
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') || c == 'I' || c == 'O' || c == 'Q' {
			return fmt.Errorf("%w: VIN must be ASCII alphanumeric without I, O or Q", ErrInvalidInput)
		}
	}
	return nil
}

// ParseVIN validates without trimming or normalizing the supplied value.
func ParseVIN(text string) (VIN, error) {
	v := VIN(text)
	return v, v.Validate()
}
