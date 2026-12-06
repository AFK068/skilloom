package ai

import validation "github.com/go-ozzo/ozzo-validation/v4"

type RerankRequest struct {
	// Search query to rank documents against
	Query string
	// Candidate documents to score and reorder
	Documents []string
	// Maximum number of top results to return; 0 returns all documents
	TopN int
}

func (r RerankRequest) Validate() error {
	return validation.ValidateStruct(
		&r,
		validation.Field(&r.Query, validation.Required),
		validation.Field(&r.Documents, validation.Required, validation.Each(validation.Required)),
		validation.Field(&r.TopN, validation.Min(0)),
	)
}

type RankedDocument struct {
	// Zero-based index in RerankRequest.Documents
	Index int
	// Relevance score; higher is more relevant
	Score float64
}

type RerankResponse struct {
	Results []RankedDocument
}
