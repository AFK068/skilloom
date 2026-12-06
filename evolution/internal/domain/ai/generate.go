package ai

import validation "github.com/go-ozzo/ozzo-validation/v4"

type JSONSchema struct {
	// Schema name sent to the provider
	Name string
	// Optional description of the expected output format
	Description string
	// JSON Schema definition
	Schema any
}

func (s JSONSchema) Validate() error {
	return validation.ValidateStruct(
		&s,
		validation.Field(&s.Name, validation.Required),
		validation.Field(&s.Schema, validation.Required),
	)
}

type GenerateRequest struct {
	// Optional system instructions
	System string
	// User prompt for the model
	Prompt string
	// Optional structured output schema
	Schema *JSONSchema
}

func (r GenerateRequest) Validate() error {
	return validation.ValidateStruct(
		&r,
		validation.Field(&r.Prompt, validation.Required),
		validation.Field(&r.Schema),
	)
}

type GenerateResponse struct {
	Content string
	Usage   Usage
}
