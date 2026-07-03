package user

import (
	"time"

	"github.com/google/uuid"
)

// User is the internal domain model — maps 1:1 to a row in the users table.
// uuid.UUID is just [16]byte under the hood; pgx v5 scans PostgreSQL UUID
// columns directly into it with no extra setup needed.
type User struct {
	ID        uuid.UUID
	Name      string
	Email     string
	Password  string // bcrypt hash, never plaintext
	Role      string // "user" | "admin"
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
