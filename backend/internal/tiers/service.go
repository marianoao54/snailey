package tiers

import (
	"context"

	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/nulls"
	"github.com/rs/zerolog/log"
)

type Service struct {
	queries *db.Queries
}

func NewService(queries *db.Queries) *Service {
	return &Service{queries: queries}
}

// RecomputeTier ensures the customer's tier matches their lifetime points.
func (s *Service) RecomputeTier(ctx context.Context, customerID uuid.UUID) error {
	cust, err := s.queries.GetCustomerByID(ctx, customerID)
	if err != nil {
		return err
	}

	tier, err := s.queries.GetTierForPoints(ctx, cust.LifetimePoints)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get tier for points")
		return err
	}

	tierID := nulls.NewNullUUID(tier.ID)

	if cust.TierID != tierID {
		err = s.queries.UpdateCustomerTier(ctx, db.UpdateCustomerTierParams{
			ID:             customerID,
			TierID:         tierID,
			CurrentPoints:  cust.CurrentPoints,
			LifetimePoints: cust.LifetimePoints,
		})
		if err != nil {
			return err
		}
		log.Info().Str("customer_id", customerID.String()).Str("new_tier", tier.Name).Msg("Customer tier updated")
	}

	return nil
}
