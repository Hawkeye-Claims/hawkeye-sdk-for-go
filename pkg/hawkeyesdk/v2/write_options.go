package hawkeye

import "fmt"

type writeOptions struct {
	userID *UserID
}

// WriteOption configures per-request attribution on supported create operations.
type WriteOption func(*writeOptions) error

func (option WriteOption) applyDocumentUpload(options *documentUploadOptions) error {
	if option == nil {
		return fmt.Errorf("%w: nil write option", ErrInvalidInput)
	}
	return option(&options.writeOptions)
}

// WithUserID sends optional X-Hawk-User-ID attribution on a supported write.
// The SDK validates the ID, not server support or permissions.
func WithUserID(id UserID) WriteOption {
	return func(options *writeOptions) error {
		if id <= 0 {
			return fmt.Errorf("%w: user ID must be positive", ErrInvalidInput)
		}
		options.userID = &id
		return nil
	}
}

func collectWriteOptions(options []WriteOption) (writeOptions, error) {
	var result writeOptions
	for _, option := range options {
		if option == nil {
			return result, fmt.Errorf("%w: nil write option", ErrInvalidInput)
		}
		if err := option(&result); err != nil {
			return result, err
		}
	}
	return result, nil
}
