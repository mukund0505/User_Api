package user

import (
	"context"
	"time"

	"github.com/google/uuid"

	"user-api/pkg/hashutil"
	"user-api/pkg/jwtutil"
)

// Service is completely unchanged in intent — only the ID type swapped
// from primitive.ObjectID (Mongo) to uuid.UUID, and uuid.Parse replaces
// primitive.ObjectIDFromHex. Zero business logic changed.
type Service struct {
	repo           *Repository
	jwtSecret      string
	accessTokenTTL time.Duration
}

func NewService(repo *Repository, jwtSecret string, accessTokenTTL time.Duration) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret, accessTokenTTL: accessTokenTTL}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*User, error) {
	existing, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil && err != ErrUserNotFound {
		return nil, err
	}
	if existing != nil {
		return nil, ErrEmailAlreadyExists
	}

	hashed, err := hashutil.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	u := &User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashed,
		Role:     "user",
		IsActive: true,
	}

	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (string, *User, error) {
	u, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		if err == ErrUserNotFound {
			return "", nil, ErrInvalidCredentials
		}
		return "", nil, err
	}

	if !hashutil.CheckPassword(req.Password, u.Password) {
		return "", nil, ErrInvalidCredentials
	}

	token, err := jwtutil.GenerateAccessToken(s.jwtSecret, u.ID.String(), u.Role, s.accessTokenTTL)
	if err != nil {
		return "", nil, err
	}

	return token, u, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (*User, error) {
	// uuid.Parse replaces primitive.ObjectIDFromHex — same idea, different DB.
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrInvalidUserID
	}
	return s.repo.FindByID(ctx, uid)
}

func (s *Service) List(ctx context.Context, page, pageSize int64) ([]User, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	skip := (page - 1) * pageSize
	return s.repo.FindAll(ctx, skip, pageSize)
}

func (s *Service) Update(ctx context.Context, id string, req UpdateUserRequest) (*User, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrInvalidUserID
	}
	// Nothing to update — return current state.
	if req.Name == "" {
		return s.repo.FindByID(ctx, uid)
	}
	return s.repo.Update(ctx, uid, req.Name)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return ErrInvalidUserID
	}
	return s.repo.Delete(ctx, uid)
}

func (s *Service) RoleStats(ctx context.Context) ([]RoleCount, error) {
	return s.repo.CountByRole(ctx)
}

func (s *Service) SignupTrend(ctx context.Context, days int) ([]DailySignups, error) {
	if days <= 0 {
		days = 30
	}
	return s.repo.SignupsLastNDays(ctx, days)
}
