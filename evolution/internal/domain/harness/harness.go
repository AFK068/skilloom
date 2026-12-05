package harness

//go:generate go tool go-enum --file=$GOFILE --noprefix

// ENUM(codex, claude)
type Harness string

func (x Harness) Validate() error {
	if !x.IsValid() {
		return ErrInvalidHarness
	}
	return nil
}
