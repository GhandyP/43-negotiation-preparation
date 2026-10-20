package httpapi

import (
	"context"

	"github.com/GhandyP/43-negotiation-preparation/internal/domain"
)

// NegotiationService is the application boundary used by the HTTP API.
type NegotiationService interface {
	Draft(context.Context, string, domain.NegotiationInput) (domain.Brief, error)
	GetBrief(string) (domain.Brief, error)
	Refine(context.Context, string, string) (domain.Brief, error)
}
