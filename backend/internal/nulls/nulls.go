// Package nulls provides nullable types that serialize to JSON as the value
// or null, instead of Go's default {"String":"...","Valid":true} format.
package nulls

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Convenience constructors

// NewNullString creates a NullString from a value. Empty string = null.
func NewNullString(s string) NullString {
	return NullString{NullString: sql.NullString{String: s, Valid: s != ""}}
}

// NewNullStringValid creates a NullString that is always valid (even if empty).
func NewNullStringValid(s string) NullString {
	return NullString{NullString: sql.NullString{String: s, Valid: true}}
}

// NewNullTime creates a NullTime from a value. Zero time = null.
func NewNullTime(t time.Time) NullTime {
	return NullTime{NullTime: sql.NullTime{Time: t, Valid: !t.IsZero()}}
}

// NewNullUUID creates a NullUUID from a value.
func NewNullUUID(u uuid.UUID) NullUUID {
	return NullUUID{UUID: u, Valid: true}
}

// EmptyNullUUID returns a null NullUUID.
func EmptyNullUUID() NullUUID {
	return NullUUID{Valid: false}
}

// --- NullString ---

// NullString wraps sql.NullString with proper JSON marshaling.
type NullString struct {
	sql.NullString
}

func (n NullString) MarshalJSON() ([]byte, error) {
	if !n.Valid {
		return json.Marshal(nil)
	}
	return json.Marshal(n.String)
}

func (n *NullString) UnmarshalJSON(data []byte) error {
	var s *string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s != nil {
		n.String = *s
		n.Valid = true
	} else {
		n.Valid = false
	}
	return nil
}

// --- NullTime ---

// NullTime wraps sql.NullTime with proper JSON marshaling.
type NullTime struct {
	sql.NullTime
}

func (n NullTime) MarshalJSON() ([]byte, error) {
	if !n.Valid {
		return json.Marshal(nil)
	}
	return json.Marshal(n.Time)
}

func (n *NullTime) UnmarshalJSON(data []byte) error {
	var t *time.Time
	if err := json.Unmarshal(data, &t); err != nil {
		return err
	}
	if t != nil {
		n.Time = *t
		n.Valid = true
	} else {
		n.Valid = false
	}
	return nil
}

// --- NullUUID ---

// NullUUID wraps uuid.NullUUID with proper JSON marshaling.
type NullUUID struct {
	UUID  uuid.UUID
	Valid bool
}

func (n NullUUID) MarshalJSON() ([]byte, error) {
	if !n.Valid {
		return json.Marshal(nil)
	}
	return json.Marshal(n.UUID)
}

func (n *NullUUID) UnmarshalJSON(data []byte) error {
	var u *uuid.UUID
	if err := json.Unmarshal(data, &u); err != nil {
		return err
	}
	if u != nil {
		n.UUID = *u
		n.Valid = true
	} else {
		n.Valid = false
	}
	return nil
}

// Scan implements the sql.Scanner interface.
func (n *NullUUID) Scan(src interface{}) error {
	inner := uuid.NullUUID{}
	if err := inner.Scan(src); err != nil {
		return err
	}
	n.UUID = inner.UUID
	n.Valid = inner.Valid
	return nil
}

// Value implements the driver.Valuer interface.
func (n NullUUID) Value() (driver.Value, error) {
	if !n.Valid {
		return nil, nil
	}
	return n.UUID.String(), nil
}
