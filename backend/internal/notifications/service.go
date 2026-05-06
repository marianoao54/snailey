package notifications

import (
	"context"
	"fmt"
	"time"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/marianop/snailey-walker-rewards/backend/internal/nulls"
	"github.com/rs/zerolog/log"
	"google.golang.org/api/option"
)

type JobType string

const (
	JobTypeEvent24h JobType = "event_24h"
	JobTypeEvent3h  JobType = "event_3h"
	JobTypeBirthday JobType = "birthday"
)

type Service struct {
	queries *db.Queries
	fcm     *messaging.Client
}

func NewService(ctx context.Context, q *db.Queries, credentialsJSONPath string) (*Service, error) {
	// If credentialsJSONPath is empty, we still return the service but it will fail on sending.
	// This allows the app to boot in dev without FCM keys if we don't need them immediately.
	var opt option.ClientOption
	if credentialsJSONPath != "" {
		opt = option.WithCredentialsFile(credentialsJSONPath)
	} else {
		// Try application default credentials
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

	return &Service{
		queries: q,
		fcm:     fcmClient,
	}, nil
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

	for _, job := range jobs {
		err := s.processJob(ctx, job)
		status := "sent"
		var errMsg nulls.NullString

		if err != nil {
			status = "failed"
		errMsg = nulls.NewNullStringValid(err.Error())
			log.Error().Err(err).Str("job_id", job.ID.String()).Msg("failed to process notification job")
		} else {
			log.Info().Str("job_id", job.ID.String()).Msg("processed notification job")
		}

		errUpdate := s.queries.UpdateNotificationJobStatus(ctx, db.UpdateNotificationJobStatusParams{
			ID:           job.ID,
			Status:       status,
			ErrorMessage: errMsg,
		})
		if errUpdate != nil {
			log.Error().Err(errUpdate).Str("job_id", job.ID.String()).Msg("failed to update job status")
		}
	}
	return nil
}

func (s *Service) processJob(ctx context.Context, job db.GetPendingNotificationJobsRow) error {
	if s.fcm == nil {
		return fmt.Errorf("FCM client not initialized")
	}
	if !job.FcmToken.Valid || job.FcmToken.String == "" {
		return fmt.Errorf("no fcm token for customer")
	}

	var title, body string

	switch JobType(job.JobType) {
	case JobTypeEvent24h:
		title = "¡Evento mañana!"
		body = "No te olvides, te esperamos."
	case JobTypeEvent3h:
		title = "¡El evento es en 3 horas!"
		body = "¡Preparate!"
	case JobTypeBirthday:
		title = "¡Feliz Cumpleaños!"
		body = "Acercate a la barra a canjear tu regalo."
	default:
		return fmt.Errorf("unknown job type: %s", job.JobType)
	}

	msg := &messaging.Message{
		Token: job.FcmToken.String,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
	}

	_, err := s.fcm.Send(ctx, msg)
	return err
}
