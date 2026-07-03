package user

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository talks to PostgreSQL and nothing else.
// Compare with the Mongo version: the public method signatures are identical.
// Only the internals changed (SQL strings instead of bson.M documents).
// The service and handler never needed to change — proof the layering works.
type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// scanUser is a shared helper so every method scans columns in the same order.
// In Mongo we had no equivalent because Decode handled it by field name.
// In SQL the column ORDER in your SELECT must match the Scan() argument order.
func scanUser(row pgx.Row) (*User, error) {
	var u User
	err := row.Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Password,
		&u.Role,
		&u.IsActive,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// isDuplicateEmail detects PostgreSQL unique constraint violations.
// Error code 23505 = unique_violation. This replaces mongo.IsDuplicateKeyError.
func isDuplicateEmail(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (r *Repository) Create(ctx context.Context, u *User) error {
	u.ID = uuid.New()
	u.CreatedAt = time.Now().UTC()
	u.UpdatedAt = u.CreatedAt

	_, err := r.pool.Exec(ctx, `
		INSERT INTO users (id, name, email, password, role, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, u.ID, u.Name, u.Email, u.Password, u.Role, u.IsActive, u.CreatedAt, u.UpdatedAt)

	if isDuplicateEmail(err) {
		return ErrEmailAlreadyExists
	}
	return err
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (*User, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, name, email, password, role, is_active, created_at, updated_at
		FROM users
		WHERE email = $1
	`, email)
	return scanUser(row)
}

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, name, email, password, role, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`, id)
	return scanUser(row)
}

// FindAll supports cursor-style pagination via LIMIT + OFFSET.
// In SQL this is the standard pattern; equivalent to Mongo's Skip/Limit options.
func (r *Repository) FindAll(ctx context.Context, skip, limit int64) ([]User, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, email, password, role, is_active, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, skip)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(
			&u.ID, &u.Name, &u.Email, &u.Password,
			&u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// Update uses RETURNING to get the updated row back in one round-trip,
// the same pattern as Mongo's FindOneAndUpdate with ReturnDocument=After.
func (r *Repository) Update(ctx context.Context, id uuid.UUID, name string) (*User, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE users
		SET name = $1, updated_at = NOW()
		WHERE id = $2
		RETURNING id, name, email, password, role, is_active, created_at, updated_at
	`, name, id)
	return scanUser(row)
}

func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// --- Aggregations ---
// In Mongo these were pipeline stages. In SQL they're GROUP BY queries.
// The result structs (RoleCount, DailySignups) are identical — the service
// and handler never knew which database produced them.

type RoleCount struct {
	Role  string `json:"role"`
	Count int64  `json:"count"`
}

func (r *Repository) CountByRole(ctx context.Context) ([]RoleCount, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT role, COUNT(*) AS count
		FROM users
		GROUP BY role
		ORDER BY count DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []RoleCount
	for rows.Next() {
		var rc RoleCount
		if err := rows.Scan(&rc.Role, &rc.Count); err != nil {
			return nil, err
		}
		results = append(results, rc)
	}
	return results, rows.Err()
}

type DailySignups struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// SignupsLastNDays groups signups by calendar day for the last N days.
// PostgreSQL's interval arithmetic replaces Mongo's $match on created_at.
func (r *Repository) SignupsLastNDays(ctx context.Context, days int) ([]DailySignups, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			TO_CHAR(created_at::date, 'YYYY-MM-DD') AS date,
			COUNT(*) AS count
		FROM users
		WHERE created_at >= NOW() - ($1 * INTERVAL '1 day')
		GROUP BY created_at::date
		ORDER BY date ASC
	`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []DailySignups
	for rows.Next() {
		var ds DailySignups
		if err := rows.Scan(&ds.Date, &ds.Count); err != nil {
			return nil, err
		}
		results = append(results, ds)
	}
	return results, rows.Err()
}
