package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"cbt-backend/internal/cache"
	"cbt-backend/internal/config"
	"cbt-backend/internal/domain"
	"cbt-backend/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrSessionMismatch    = errors.New("session invalidated by another device")
	ErrEmailTaken         = errors.New("email already taken")
	ErrSchoolInactive     = errors.New("school is inactive")
	ErrImpersonateTarget  = errors.New("invalid impersonation target")
)

type JWTClaims struct {
	SubjectType    string `json:"sub_type"` // "user" | "student"
	UserID         int64  `json:"uid"`
	SchoolID       *int64 `json:"school_id,omitempty"`
	Role           string `json:"role"` // "superadmin" | "admin" | "guru" | "student"
	SessionID      string `json:"sid,omitempty"`
	ImpersonatorID *int64 `json:"imp_uid,omitempty"`
	jwt.RegisteredClaims
}

type AuthService struct {
	cfg   *config.Config
	cache cache.Store
	repo  *repository.AuthRepository
}

func NewAuthService(cfg *config.Config, cacheStore cache.Store, repo *repository.AuthRepository) *AuthService {
	return &AuthService{
		cfg:   cfg,
		cache: cacheStore,
		repo:  repo,
	}
}

func studentSessionCacheKey(studentID int64) string {
	return fmt.Sprintf("student_sid:%d", studentID)
}

func (s *AuthService) LoginStaff(ctx context.Context, email, password string) (string, *domain.AuthSubject, error) {
	user, hash, err := s.repo.FindUserByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	if user.Role != "superadmin" {
		if user.SchoolID == nil || user.School == nil || !user.School.IsActive {
			return "", nil, ErrSchoolInactive
		}
	}

	var lessonIDs []int64
	if user.Role == "guru" {
		lessonIDs, err = s.repo.GetTeacherLessonIDs(ctx, user.ID)
		if err != nil {
			return "", nil, err
		}
	}

	token, err := s.signToken("user", user.ID, user.SchoolID, user.Role, "", nil)
	if err != nil {
		return "", nil, err
	}

	subject := &domain.AuthSubject{
		Type:      "user",
		ID:        user.ID,
		SchoolID:  user.SchoolID,
		Name:      user.Name,
		Role:      user.Role,
		Email:     user.Email,
		LessonIDs: lessonIDs,
		School:    user.School,
	}
	return token, subject, nil
}

func (s *AuthService) LoginStudent(ctx context.Context, nisn, password string) (string, *domain.AuthSubject, error) {
	student, storedPassword, err := s.repo.FindStudentByNISN(ctx, strings.TrimSpace(nisn))
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}

	if !verifyStudentPassword(storedPassword, password) {
		return "", nil, ErrInvalidCredentials
	}

	if student.School == nil || !student.School.IsActive {
		return "", nil, ErrSchoolInactive
	}

	sid, err := generateSessionID()
	if err != nil {
		return "", nil, err
	}

	if err := s.repo.UpdateStudentSessionID(ctx, student.ID, &sid); err != nil {
		return "", nil, err
	}
	s.cache.Set(studentSessionCacheKey(student.ID), sid, 2*time.Minute)

	schoolID := student.SchoolID
	token, err := s.signToken("student", student.ID, &schoolID, "student", sid, nil)
	if err != nil {
		return "", nil, err
	}

	subject := &domain.AuthSubject{
		Type:      "student",
		ID:        student.ID,
		SchoolID:  &schoolID,
		Name:      student.Name,
		Role:      "student",
		NISN:      student.NISN,
		SessionID: sid,
		School:    student.School,
	}
	return token, subject, nil
}

func (s *AuthService) LogoutStudent(ctx context.Context, studentID int64) error {
	s.cache.Delete(studentSessionCacheKey(studentID))
	return s.repo.UpdateStudentSessionID(ctx, studentID, nil)
}

func (s *AuthService) VerifyToken(ctx context.Context, tokenStr string) (*domain.AuthSubject, error) {
	parsed, err := jwt.ParseWithClaims(tokenStr, &JWTClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil || !parsed.Valid {
		return nil, ErrInvalidCredentials
	}

	claims, ok := parsed.Claims.(*JWTClaims)
	if !ok {
		return nil, ErrInvalidCredentials
	}

	if claims.SubjectType == "student" {
		if err := s.verifyStudentSession(ctx, claims.UserID, claims.SessionID); err != nil {
			return nil, err
		}
		student, err := s.repo.FindStudentByID(ctx, claims.UserID)
		if err != nil {
			return nil, ErrInvalidCredentials
		}
		if student.School == nil || !student.School.IsActive {
			return nil, ErrSchoolInactive
		}
		schoolID := student.SchoolID
		return &domain.AuthSubject{
			Type:      "student",
			ID:        student.ID,
			SchoolID:  &schoolID,
			Name:      student.Name,
			Role:      "student",
			NISN:      student.NISN,
			SessionID: claims.SessionID,
			School:    student.School,
		}, nil
	}

	user, err := s.repo.FindUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	if user.Role != "superadmin" {
		if user.SchoolID == nil || user.School == nil || !user.School.IsActive {
			return nil, ErrSchoolInactive
		}
	}

	var lessonIDs []int64
	if user.Role == "guru" {
		lessonIDs, err = s.repo.GetTeacherLessonIDs(ctx, user.ID)
		if err != nil {
			return nil, err
		}
	}

	subject := &domain.AuthSubject{
		Type:      "user",
		ID:        user.ID,
		SchoolID:  user.SchoolID,
		Name:      user.Name,
		Role:      user.Role,
		Email:     user.Email,
		LessonIDs: lessonIDs,
		School:    user.School,
	}

	if claims.ImpersonatorID != nil && *claims.ImpersonatorID > 0 {
		impersonator, err := s.repo.FindUserByID(ctx, *claims.ImpersonatorID)
		if err != nil || impersonator.Role != "superadmin" {
			return nil, ErrInvalidCredentials
		}
		impID := impersonator.ID
		subject.Impersonating = true
		subject.ImpersonatorID = &impID
		subject.ImpersonatorName = impersonator.Name
	}

	return subject, nil
}

// ImpersonateSchoolAdmin issues an admin-scoped JWT carrying the verified superadmin impersonator ID.
func (s *AuthService) ImpersonateSchoolAdmin(ctx context.Context, impersonatorID, targetUserID int64) (string, *domain.AuthSubject, error) {
	impersonator, err := s.repo.FindUserByID(ctx, impersonatorID)
	if err != nil || impersonator.Role != "superadmin" {
		return "", nil, ErrInvalidCredentials
	}

	target, err := s.repo.FindUserByID(ctx, targetUserID)
	if err != nil || target.Role != "admin" || target.SchoolID == nil {
		return "", nil, ErrImpersonateTarget
	}
	if target.School == nil || !target.School.IsActive {
		return "", nil, ErrSchoolInactive
	}

	impID := impersonator.ID
	token, err := s.signToken("user", target.ID, target.SchoolID, target.Role, "", &impID)
	if err != nil {
		return "", nil, err
	}

	subject := &domain.AuthSubject{
		Type:             "user",
		ID:               target.ID,
		SchoolID:         target.SchoolID,
		Name:             target.Name,
		Role:             target.Role,
		Email:            target.Email,
		School:           target.School,
		Impersonating:    true,
		ImpersonatorID:   &impID,
		ImpersonatorName: impersonator.Name,
	}
	return token, subject, nil
}

// StopImpersonation restores a fresh non-impersonating superadmin JWT for the verified impersonator.
func (s *AuthService) StopImpersonation(ctx context.Context, impersonatorID int64) (string, *domain.AuthSubject, error) {
	impersonator, err := s.repo.FindUserByID(ctx, impersonatorID)
	if err != nil || impersonator.Role != "superadmin" {
		return "", nil, ErrInvalidCredentials
	}

	token, err := s.signToken("user", impersonator.ID, impersonator.SchoolID, impersonator.Role, "", nil)
	if err != nil {
		return "", nil, err
	}

	subject := &domain.AuthSubject{
		Type:     "user",
		ID:       impersonator.ID,
		SchoolID: impersonator.SchoolID,
		Name:     impersonator.Name,
		Role:     impersonator.Role,
		Email:    impersonator.Email,
		School:   impersonator.School,
	}
	return token, subject, nil
}

func (s *AuthService) verifyStudentSession(ctx context.Context, studentID int64, claimSID string) error {
	if claimSID == "" {
		return ErrSessionMismatch
	}
	cacheKey := studentSessionCacheKey(studentID)
	if cached, ok := s.cache.Get(cacheKey); ok {
		if sid, ok := cached.(string); ok {
			if sid != claimSID {
				return ErrSessionMismatch
			}
			return nil
		}
	}

	dbSID, err := s.repo.GetStudentSessionID(ctx, studentID)
	if err != nil || dbSID == nil || *dbSID == "" {
		return ErrSessionMismatch
	}
	s.cache.Set(cacheKey, *dbSID, 2*time.Minute)
	if *dbSID != claimSID {
		return ErrSessionMismatch
	}
	return nil
}

func (s *AuthService) UpdateProfile(ctx context.Context, userID int64, name, email, newPassword string) (*domain.User, error) {
	taken, err := s.repo.UserEmailExistsExcluding(ctx, email, userID)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, ErrEmailTaken
	}

	var hashPtr *string
	if strings.TrimSpace(newPassword) != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		h := string(hash)
		hashPtr = &h
	}
	return s.repo.UpdateUserProfile(ctx, userID, strings.TrimSpace(name), strings.TrimSpace(email), hashPtr)
}

func (s *AuthService) GetPublicSetting(ctx context.Context) (*domain.PublicSetting, error) {
	return s.repo.GetPublicSetting(ctx)
}

func (s *AuthService) GetSchoolPublicSetting(ctx context.Context, schoolID int64) (*domain.PublicSetting, error) {
	return s.repo.GetSchoolPublicSetting(ctx, schoolID)
}

func (s *AuthService) signToken(subjectType string, uid int64, schoolID *int64, role, sessionID string, impersonatorID *int64) (string, error) {
	now := time.Now()
	claims := JWTClaims{
		SubjectType:    subjectType,
		UserID:         uid,
		SchoolID:       schoolID,
		Role:           role,
		SessionID:      sessionID,
		ImpersonatorID: impersonatorID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(s.cfg.JWTExpiresHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}

func generateSessionID() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func verifyStudentPassword(stored, provided string) bool {
	if strings.HasPrefix(stored, "$2a$") || strings.HasPrefix(stored, "$2b$") || strings.HasPrefix(stored, "$2y$") {
		return bcrypt.CompareHashAndPassword([]byte(stored), []byte(provided)) == nil
	}
	return stored == provided
}
