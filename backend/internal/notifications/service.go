package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"github.com/google/uuid"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/nulls"
	"github.com/rs/zerolog/log"
	"google.golang.org/api/option"
)

type Service struct {
	queries  *db.Queries
	fcm      *messaging.Client
	Settings *SettingsCache
}

func NewService(ctx context.Context, q *db.Queries, credentialsJSONPath string) (*Service, error) {
	var opt option.ClientOption
	if credentialsJSONPath != "" {
		opt = option.WithCredentialsFile(credentialsJSONPath)
	} else {
		opt = option.WithoutAuthentication()
	}

	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		return nil, fmt.Errorf("firebase app init: %w", err)
	}

	var fcmClient *messaging.Client
	if credentialsJSONPath != "" {
		fcmClient, err = app.Messaging(ctx)
		if err != nil {
			return nil, fmt.Errorf("firebase messaging init: %w", err)
		}
	}

	cache := NewSettingsCache(q, 60*time.Second)
	if err := cache.Init(ctx); err != nil {
		log.Warn().Err(err).Msg("settings cache initial load failed, will retry on first access")
	}

	return &Service{
		queries:  q,
		fcm:      fcmClient,
		Settings: cache,
	}, nil
}

// EventNotificationPayload is the JSON payload stored in broadcast notification jobs.
type EventNotificationPayload struct {
	EventTitle    string `json:"event_title"`
	EventLocation string `json:"event_location"`
	EventStartsAt string `json:"event_starts_at"`
	HoursBefore   int    `json:"hours_before"`
	CustomMessage string `json:"custom_message"`
}

func (s *Service) ProcessPendingJobs(ctx context.Context, limit int32) error {
	now := time.Now()
	jobs, err := s.queries.GetPendingNotificationJobs(ctx, db.GetPendingNotificationJobsParams{
		ScheduledAt: now,
		Limit:       limit,
	})
	if err != nil {
		return fmt.Errorf("get pending jobs: %w", err)
	}

	if len(jobs) == 0 {
		return nil
	}

	// Batch-load customers for specific_customer jobs to avoid N+1
	var specificCustomerIDs []uuid.UUID
	for _, j := range jobs {
		if j.TargetType == "specific_customer" && j.CustomerID.Valid {
			specificCustomerIDs = append(specificCustomerIDs, j.CustomerID.UUID)
		}
	}

	customersByID := make(map[uuid.UUID]db.GetCustomersByIDsRow)
	if len(specificCustomerIDs) > 0 {
		customers, err := s.queries.GetCustomersByIDs(ctx, specificCustomerIDs)
		if err != nil {
			log.Error().Err(err).Msg("failed to batch-load customers for notification jobs")
		} else {
			for _, c := range customers {
				customersByID[c.ID] = c
			}
		}
	}

	for _, job := range jobs {
		var processErr error

		switch job.TargetType {
		case "all_customers":
			processErr = s.processBroadcastJob(ctx, job)
		case "specific_customer":
			processErr = s.processSpecificCustomerJob(ctx, job, customersByID)
		default:
			// Legacy jobs without target_type — treat as specific_customer
			processErr = s.processSpecificCustomerJob(ctx, job, customersByID)
		}

		if processErr != nil {
			log.Error().Err(processErr).Str("job_id", job.ID.String()).Str("target_type", job.TargetType).Msg("failed to process notification job")
			rowsAffected, errUpdate := s.queries.MarkJobFailedIfPending(ctx, db.MarkJobFailedIfPendingParams{
				ID:           job.ID,
				ErrorMessage: nulls.NewNullStringValid(processErr.Error()),
			})
			if errUpdate != nil {
				log.Error().Err(errUpdate).Str("job_id", job.ID.String()).Msg("failed to mark job as failed")
			} else if rowsAffected == 0 {
				log.Warn().Str("job_id", job.ID.String()).Msg("job was cancelled mid-processing (mark failed skipped)")
			}
		} else {
			log.Info().Str("job_id", job.ID.String()).Str("target_type", job.TargetType).Msg("processed notification job")
			rowsAffected, errUpdate := s.queries.MarkJobCompletedIfPending(ctx, job.ID)
			if errUpdate != nil {
				log.Error().Err(errUpdate).Str("job_id", job.ID.String()).Msg("failed to mark job as completed")
			} else if rowsAffected == 0 {
				log.Warn().Str("job_id", job.ID.String()).Msg("job was cancelled mid-processing, partial fan-out completed")
			}
		}
	}
	return nil
}

func (s *Service) processSpecificCustomerJob(ctx context.Context, job db.NotificationJob, customersByID map[uuid.UUID]db.GetCustomersByIDsRow) error {
	if !job.CustomerID.Valid {
		return fmt.Errorf("specific_customer job has no customer_id")
	}

	customer, ok := customersByID[job.CustomerID.UUID]
	if !ok {
		return fmt.Errorf("customer %s not found (may have been deleted)", job.CustomerID.UUID)
	}
	if !customer.FcmToken.Valid || customer.FcmToken.String == "" {
		return fmt.Errorf("no fcm token for customer %s", customer.ID)
	}

	title, body := s.buildSpecificCustomerNotification(ctx, job, customersByID)
	return s.sendPush(ctx, customer.FcmToken.String, title, body)
}

func (s *Service) buildSpecificCustomerNotification(ctx context.Context, job db.NotificationJob, customersByID map[uuid.UUID]db.GetCustomersByIDsRow) (string, string) {
	switch job.JobType {
	case "birthday":
		title := "¡Feliz Cumpleaños!"
		// Get template and config from cache
		tpl := stripJSONQuotes(s.Settings.Get(ctx, "template_birthday_coupon"))
		if tpl == "" {
			tpl = "¡Feliz cumpleaños, {first_name}! Te regalamos {coupon_value}. Válido por {validity_days} días."
		}
		couponValue := s.Settings.GetInt(ctx, "birthday_coupon_value", 5000)
		validityDays := s.Settings.GetInt(ctx, "birthday_coupon_validity_days", 15)

		// Get customer first name if available
		firstName := ""
		if job.CustomerID.Valid {
			if c, ok := customersByID[job.CustomerID.UUID]; ok {
				firstName = c.FirstName
			}
		}

		body := RenderTemplate(tpl, TemplateContext{
			FirstName:    firstName,
			CouponValue:  couponValue,
			ValidityDays: validityDays,
		})
		return title, body
	default:
		return "Snailey Walker", "Tenés una notificación nueva."
	}
}

func (s *Service) processBroadcastJob(ctx context.Context, job db.NotificationJob) error {
	if !job.Payload.Valid {
		return fmt.Errorf("broadcast job has no payload")
	}

	var payload EventNotificationPayload
	if err := json.Unmarshal(job.Payload.RawMessage, &payload); err != nil {
		return fmt.Errorf("invalid broadcast payload: %w", err)
	}

	title := "Snailey Walker"
	body := s.BuildNotificationBody(ctx, payload)

	// Fan-out: get all customers with active FCM token
	customers, err := s.queries.GetCustomersWithActiveFCMToken(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch customers for broadcast: %w", err)
	}

	if len(customers) == 0 {
		log.Info().Str("job_id", job.ID.String()).Msg("broadcast job: no customers with FCM token")
		return nil
	}

	sentCount := 0
	failedCount := 0

	for _, c := range customers {
		if !c.FcmToken.Valid || c.FcmToken.String == "" {
			continue
		}
		if err := s.sendPush(ctx, c.FcmToken.String, title, body); err != nil {
			failedCount++
			log.Warn().Err(err).Str("customer_id", c.ID.String()).Msg("broadcast push failed")
			continue
		}
		sentCount++
	}

	log.Info().
		Str("job_id", job.ID.String()).
		Int("sent", sentCount).
		Int("failed", failedCount).
		Int("total_customers", len(customers)).
		Msg("broadcast job processed")

	// If ALL failed → mark failed for retry
	if sentCount == 0 && failedCount > 0 {
		return fmt.Errorf("all %d sends failed", failedCount)
	}

	return nil
}

// BuildNotificationBody constructs the push body from an event notification payload.
// Uses custom_message from the event if present, otherwise reads template from settings cache.
func (s *Service) BuildNotificationBody(ctx context.Context, p EventNotificationPayload) string {
	// Parse event starts_at for {date} and {time} placeholders
	eventStartsAt, _ := time.Parse(time.RFC3339, p.EventStartsAt)

	if p.CustomMessage != "" {
		return RenderTemplate(p.CustomMessage, TemplateContext{
			Title:         p.EventTitle,
			Location:      p.EventLocation,
			EventStartsAt: eventStartsAt,
		})
	}

	// Select template by hours_before range
	var templateKey string
	switch {
	case p.HoursBefore >= 24:
		templateKey = "template_event_far"
	case p.HoursBefore >= 3:
		templateKey = "template_event_near"
	case p.HoursBefore >= 1:
		templateKey = "template_event_imminent"
	default:
		templateKey = "template_event_starting"
	}

	tpl := stripJSONQuotes(s.Settings.Get(ctx, templateKey))
	if tpl == "" {
		// Fallback if setting not seeded
		tpl = "Snailey Walker: {title}"
	}

	return RenderTemplate(tpl, TemplateContext{
		Title:         p.EventTitle,
		Location:      p.EventLocation,
		EventStartsAt: eventStartsAt,
	})
}

func (s *Service) sendPush(ctx context.Context, token, title, body string) error {
	if s.fcm == nil {
		return fmt.Errorf("FCM client not initialized")
	}

	msg := &messaging.Message{
		Token: token,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
	}

	_, err := s.fcm.Send(ctx, msg)
	return err
}
