package service

import (
	"context"
	"math"
	"regexp"
	"time"

	"cbt-backend/internal/cache"
	"cbt-backend/internal/config"
	"cbt-backend/internal/domain"
	"cbt-backend/internal/repository"
)

const studentCountCacheKey = "students_total_count"

var dateOnlyRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

type SubscriptionService struct {
	cfg   *config.Config
	cache cache.Store
	repo  *repository.AuthRepository
}

func NewSubscriptionService(cfg *config.Config, cacheStore cache.Store, repo *repository.AuthRepository) *SubscriptionService {
	return &SubscriptionService{
		cfg:   cfg,
		cache: cacheStore,
		repo:  repo,
	}
}

func (s *SubscriptionService) GetExpiredAt() *time.Time {
	raw := s.cfg.ExpiredAtRaw
	if raw == "" {
		return nil
	}

	if dateOnlyRe.MatchString(raw) {
		if t, err := time.ParseInLocation("2006-01-02", raw, s.cfg.Location); err == nil {
			endOfDay := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, s.cfg.Location)
			return &endOfDay
		}
		return nil
	}

	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, raw, s.cfg.Location); err == nil {
			return &t
		}
	}
	return nil
}

func (s *SubscriptionService) IsExpired() bool {
	expiredAt := s.GetExpiredAt()
	if expiredAt == nil {
		return false
	}
	return time.Now().In(s.cfg.Location).After(*expiredAt)
}

func (s *SubscriptionService) GetCurrentStudentsCount(ctx context.Context) int64 {
	if cached, ok := s.cache.Get(studentCountCacheKey); ok {
		if n, ok := cached.(int64); ok {
			return n
		}
	}

	count, err := s.repo.CountStudents(ctx)
	if err != nil {
		return 0
	}
	s.cache.Set(studentCountCacheKey, count, 5*time.Minute)
	return count
}

func (s *SubscriptionService) ClearStudentCountCache() {
	s.cache.Delete(studentCountCacheKey)
}

func (s *SubscriptionService) GetRemainingStudentQuota(ctx context.Context) *int64 {
	if s.cfg.MaxStudents == nil {
		return nil
	}
	current := s.GetCurrentStudentsCount(ctx)
	rem := int64(*s.cfg.MaxStudents) - current
	if rem < 0 {
		rem = 0
	}
	return &rem
}

func (s *SubscriptionService) IsStudentLimitReached(ctx context.Context) bool {
	rem := s.GetRemainingStudentQuota(ctx)
	if rem == nil {
		return false
	}
	return *rem <= 0
}

func (s *SubscriptionService) GetLicenseInfo(ctx context.Context) domain.LicenseInfo {
	expiredAt := s.GetExpiredAt()
	now := time.Now().In(s.cfg.Location)
	isExpired := false

	var expiredISO *string
	var expiredFormatted *string
	var daysRemaining *int

	if expiredAt != nil {
		isExpired = now.After(*expiredAt)
		iso := expiredAt.Format(time.RFC3339)
		fmtStr := expiredAt.Format("02 Jan 2006 15:04")
		expiredISO = &iso
		expiredFormatted = &fmtStr

		days := 0
		if !isExpired {
			days = int(math.Ceil(expiredAt.Sub(now).Seconds() / 86400.0))
		}
		daysRemaining = &days
	}

	current := s.GetCurrentStudentsCount(ctx)
	rem := s.GetRemainingStudentQuota(ctx)
	limitReached := s.cfg.MaxStudents != nil && current >= int64(*s.cfg.MaxStudents)

	return domain.LicenseInfo{
		ExpiredAt:             expiredISO,
		ExpiredAtFormatted:    expiredFormatted,
		IsExpired:             isExpired,
		DaysRemaining:         daysRemaining,
		MaxStudents:           s.cfg.MaxStudents,
		CurrentStudents:       current,
		RemainingStudentQuota: rem,
		IsStudentLimitReached: limitReached,
	}
}
