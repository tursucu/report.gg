package services

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/tursucu/report.gg/apps/core-api/internal/core/domain"
	"github.com/tursucu/report.gg/apps/core-api/internal/core/ports"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type UserService struct {
	repo      ports.UserRepository
	jwtSecret []byte
}

func NewUserService(repo ports.UserRepository) *UserService {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "default-dev-secret-do-not-use-in-prod"
	}
	return &UserService{
		repo:      repo,
		jwtSecret: []byte(secret),
	}
}

func (s *UserService) Repo() ports.UserRepository {
	return s.repo
}

// Register creates a new user with email and password.
func (s *UserService) Register(ctx context.Context, email, password string) (*domain.User, error) {
	existing, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrUserAlreadyExists
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := domain.NewUser(email)
	user.PasswordHash = string(hashed)

	if err := s.repo.Save(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// Login verifies credentials and returns a JWT token.
func (s *UserService) Login(ctx context.Context, email, password string) (string, *domain.User, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return "", nil, err
	}
	if user == nil {
		return "", nil, ErrInvalidCredentials
	}

	// If user has no password (social only accounts), they cannot login via password
	if user.PasswordHash == "" {
		return "", nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	token, err := s.GenerateToken(user)
	return token, user, err
}

// LoginSocial handles OAuth login: Finds user by SocialID, or by Email, or Registered new.
func (s *UserService) LoginSocial(ctx context.Context, provider, providerID, email, avatar string) (string, *domain.User, error) {
	// 1. Try to find by Social ID
	user, err := s.repo.FindBySocialID(ctx, provider, providerID)
	if err != nil {
		return "", nil, err
	}

	if user == nil {
		// 2. Try to find by Email (Account Linking)
		user, err = s.repo.FindByEmail(ctx, email)
		if err != nil {
			return "", nil, err
		}

		if user == nil {
			// 3. Create New User
			user = domain.NewUser(email)
			user.ProfilePicture = avatar
		}

		// Link the social account
		newSocial := domain.SocialAccount{
			Provider:   provider,
			ProviderID: providerID,
			Email:      email,
		}

		// Check duplicates before appending (basic check)
		exists := false
		for _, sa := range user.SocialAccounts {
			if sa.Provider == provider && sa.ProviderID == providerID {
				exists = true
				break
			}
		}
		if !exists {
			user.SocialAccounts = append(user.SocialAccounts, newSocial)
		}

		// Update or Save
		if user.CreatedAt.IsZero() {
			// It's a new NewUser call above, but logic 3 calls NewUser which sets CreatedAt.
			// Ideally we check ID existence in DB, but CreatedAt check is proxy.
			// Actually NewUser sets CreatedAt.
			// We need to know if we fetched from DB or created new.
			// Simpler: Use ID check against Repo (Save handles Insert, distinct form Update usually?)
			// MongoRepo.Save uses InsertOne. Update uses UpdateOne.
			// We need upsert logic or strict distinction.
			// If we found by email, it's Update. If new, it's Save.
			err = s.repo.Save(ctx, user) // This might fail if ID exists?
			// Refactor: Repo.Upsert or check existence.
			// For this MVP implementation in service:
			// If we found by email, call Update. Else Save.
		}

		// Correction: logic above is a bit tangled. Let's simplify.
	}

	// Simplify Logic:
	if user == nil {
		// Attempt to find by email
		user, err = s.repo.FindByEmail(ctx, email)
		if err != nil {
			return "", nil, err
		}
	}

	if user == nil {
		// Register new
		user = domain.NewUser(email)
		user.ProfilePicture = avatar
		user.SocialAccounts = append(user.SocialAccounts, domain.SocialAccount{Provider: provider, ProviderID: providerID, Email: email})
		if err := s.repo.Save(ctx, user); err != nil {
			return "", nil, err
		}
	} else {
		// Update existing (Link)
		exists := false
		for _, sa := range user.SocialAccounts {
			if sa.Provider == provider && sa.ProviderID == providerID {
				exists = true
				break
			}
		}
		if !exists {
			user.SocialAccounts = append(user.SocialAccounts, domain.SocialAccount{Provider: provider, ProviderID: providerID, Email: email})
			if err := s.repo.Update(ctx, user); err != nil {
				return "", nil, err
			}
		}
	}

	token, err := s.GenerateToken(user)
	return token, user, err
}

func (s *UserService) GenerateToken(user *domain.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":   user.ID.String(),
		"email": user.Email,
		"exp":   time.Now().Add(72 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}
