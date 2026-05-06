// Package <feature> service layer.
//
// TEMPLATE USAGE:
//   1. Copy to backend/internal/<feature>/service.go
//   2. Replace <Feature>/<feature> placeholders globally
//   3. Define types in types.go (CreateRequest, UpdateRequest, Response, ListQuery, ListResponse)
//   4. Implement domain logic in service methods; keep handlers dumb
//
// Conventions enforced:
//   - Service methods take ctx first, return (result, error)
//   - All DB access via Queries (sqlc-generated); no raw SQL outside queries/*.sql
//   - Domain errors are typed (var ErrXxx = errors.New(...)) and mapped to HTTP in httperr
//   - Use clock.Clock for time so tests can fake; never call time.Now() directly
//   - Wrap errors with %w and op context
//   - Audit-logged operations (mutations) emit AuditEvent via auditor
package <feature>

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/marianop/snailey-walker-rewards/backend/internal/audit"
	"github.com/marianop/snailey-walker-rewards/backend/internal/clock"
	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
)

// Domain errors. Map to HTTP status codes in httperr/mapper.go.
var (
	ErrNotFound      = errors.New("<feature>: not found")
	ErrAlreadyExists = errors.New("<feature>: already exists")
	ErrInvalidState  = errors.New("<feature>: invalid state for operation")
)

// Service holds <feature> business logic.
type Service struct {
	q       *db.Queries
	clock   clock.Clock
	auditor audit.Logger
	log     zerolog.Logger
}

// NewService wires dependencies. All deps required.
func NewService(q *db.Queries, c clock.Clock, a audit.Logger, log zerolog.Logger) *Service {
	return &Service{q: q, clock: c, auditor: a, log: log.With().Str("svc", "<feature>").Logger()}
}

// List returns a page of <feature> resources.
func (s *Service) List(ctx context.Context, q ListQuery) (ListResponse, error) {
	const op = "<feature>.List"

	rows, err := s.q.<Feature>List(ctx, db.<Feature>ListParams{
		Cursor: q.Cursor,
		Limit:  int32(q.Limit),
	})
	if err != nil {
		return ListResponse{}, fmt.Errorf("%s: %w", op, err)
	}

	items := make([]Response, len(rows))
	for i, r := range rows {
		items[i] = toResponse(r)
	}

	var next string
	if len(rows) == q.Limit {
		next = encodeCursor(rows[len(rows)-1])
	}

	return ListResponse{Items: items, NextCursor: next}, nil
}

// Get returns a single <feature> by id.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (Response, error) {
	const op = "<feature>.Get"

	row, err := s.q.<Feature>GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, db.ErrNoRows) {
			return Response{}, ErrNotFound
		}
		return Response{}, fmt.Errorf("%s: %w", op, err)
	}
	return toResponse(row), nil
}

// Create inserts a new <feature>.
func (s *Service) Create(ctx context.Context, req CreateRequest) (Response, error) {
	const op = "<feature>.Create"

	now := s.clock.Now()

	row, err := s.q.<Feature>Create(ctx, db.<Feature>CreateParams{
		ID:        uuid.Must(uuid.NewV7()),
		// ... fields from req
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		// TODO: detect unique-violation -> ErrAlreadyExists via pgerrcode
		return Response{}, fmt.Errorf("%s: %w", op, err)
	}

	s.auditor.Record(ctx, audit.Event{
		Action:     "<feature>.create",
		EntityType: "<feature>",
		EntityID:   row.ID,
		AfterJSON:  row,
	})

	return toResponse(row), nil
}

// Update mutates an existing <feature>.
func (s *Service) Update(ctx context.Context, id uuid.UUID, req UpdateRequest) (Response, error) {
	const op = "<feature>.Update"

	before, err := s.q.<Feature>GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, db.ErrNoRows) {
			return Response{}, ErrNotFound
		}
		return Response{}, fmt.Errorf("%s: %w", op, err)
	}

	row, err := s.q.<Feature>Update(ctx, db.<Feature>UpdateParams{
		ID: id,
		// ... fields from req
		UpdatedAt: s.clock.Now(),
	})
	if err != nil {
		return Response{}, fmt.Errorf("%s: %w", op, err)
	}

	s.auditor.Record(ctx, audit.Event{
		Action:     "<feature>.update",
		EntityType: "<feature>",
		EntityID:   id,
		BeforeJSON: before,
		AfterJSON:  row,
	})

	return toResponse(row), nil
}

// Delete soft-deletes a <feature>.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	const op = "<feature>.Delete"

	if err := s.q.<Feature>SoftDelete(ctx, db.<Feature>SoftDeleteParams{
		ID:        id,
		DeletedAt: s.clock.Now(),
	}); err != nil {
		if errors.Is(err, db.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	s.auditor.Record(ctx, audit.Event{
		Action:     "<feature>.delete",
		EntityType: "<feature>",
		EntityID:   id,
	})

	return nil
}

// ---- Internal helpers ----

func toResponse(row db.<Feature>) Response {
	return Response{
		ID: row.ID,
		// ... map fields, applying any sql.NullString unwrapping at this layer
		// so the JSON output is clean (string|null, not {String, Valid})
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func encodeCursor(row db.<Feature>) string {
	// Cursor encodes (created_at, id) to remain stable on inserts.
	// Implementation in shared/cursor package.
	return ""
}
