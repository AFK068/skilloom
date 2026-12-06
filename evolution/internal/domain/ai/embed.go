package ai

import validation "github.com/go-ozzo/ozzo-validation/v4"

type EmbedRequest struct {
	Texts []string
}

func (r EmbedRequest) Validate() error {
	return validation.ValidateStruct(
		&r,
		validation.Field(&r.Texts, validation.Required, validation.Each(validation.Required)),
	)
}

type EmbedResponse struct {
	Vectors [][]float32
	Usage   Usage
}
