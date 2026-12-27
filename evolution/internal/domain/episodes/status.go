package episodes

//go:generate go tool go-enum --file=$GOFILE --noprefix

// ENUM(extracted, synthesized, skipped)
type Status string

func (x Status) Validate() error {
	if !x.IsValid() {
		return ErrInvalidStatus
	}
	return nil
}
