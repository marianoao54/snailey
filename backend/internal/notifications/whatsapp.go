package notifications

import (
	"context"

	"github.com/rs/zerolog/log"
)

type WhatsAppService struct {
	enabled bool
}

func NewWhatsAppService(enabled bool) *WhatsAppService {
	return &WhatsAppService{enabled: enabled}
}

func (s *WhatsAppService) SendOTP(ctx context.Context, phone, code string) error {
	if !s.enabled {
		log.Info().Str("phone", phone).Str("code", code).Msg("WhatsApp OTP simulation (USE_WHATSAPP_OTP=false)")
		return nil
	}

	// TODO: Integrate Meta Cloud API here
	log.Info().Str("phone", phone).Msg("Sending OTP via real WhatsApp API")
	return nil
}
