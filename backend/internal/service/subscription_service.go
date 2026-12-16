package service

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"time"

	"cbt-backend/internal/cache"
	"cbt-backend/internal/config"
	"cbt-backend/internal/domain"
	"cbt-backend/internal/repository"
)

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

func schoolStudentCountCacheKey(schoolID int64) string {
	return fmt.Sprintf("students_total_count:%d", schoolID)
}

func schoolMetaCacheKey(schoolID int64) string {
	return fmt.Sprintf("school_sub_meta:%d", schoolID)
}

func (s *SubscriptionService) getSchoolMeta(ctx context.Context, schoolID int64) (*repository.SchoolSubscriptionMeta, error) {
	key := schoolMetaCacheKey(schoolID)
	if cached, ok := s.cache.Get(key); ok {
		if meta, ok := cached.(*repository.SchoolSubscriptionMeta); ok && meta != nil {
			return meta, nil
		}
	}

	meta, err := s.repo.GetSchoolSubscriptionMeta(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	s.cache.Set(key, meta, 1*time.Minute)
	return meta, nil
}

func (s *SubscriptionService) IsSchoolActive(ctx context.Context, schoolID int64) bool {
	meta, err := s.getSchoolMeta(ctx, schoolID)
	if err != nil {
		return false
	}
	return meta.IsActive
}

func (s *SubscriptionService) IsSchoolExpired(ctx context.Context, schoolID int64) bool {
	meta, err := s.getSchoolMeta(ctx, schoolID)
	if err != nil || meta.ExpiredAt == nil {
		return false
	}
	return time.Now().In(s.cfg.Location).After(*meta.ExpiredAt)
}

func (s *SubscriptionService) GetSchoolStudentsCount(ctx context.Context, schoolID int64) int64 {
	key := schoolStudentCountCacheKey(schoolID)
	if cached, ok := s.cache.Get(key); ok {
		if n, ok := cached.(int64); ok {
			return n
		}
	}

	count, err := s.repo.CountStudentsBySchool(ctx, schoolID)
	if err != nil {
		return 0
	}
	s.cache.Set(key, count, 5*time.Minute)
	return count
}

func (s *SubscriptionService) ClearSchoolCache(schoolID int64) {
	s.cache.Delete(schoolMetaCacheKey(schoolID))
	s.cache.Delete(schoolStudentCountCacheKey(schoolID))
}

func (s *SubscriptionService) ClearStudentCountCacheForSchool(schoolID int64) {
	s.cache.Delete(schoolStudentCountCacheKey(schoolID))
}

func (s *SubscriptionService) GetRemainingStudentQuotaForSchool(ctx context.Context, schoolID int64) *int64 {
	meta, err := s.getSchoolMeta(ctx, schoolID)
	if err != nil || meta.MaxStudents == nil {
		return nil
	}
	current := s.GetSchoolStudentsCount(ctx, schoolID)
	rem := int64(*meta.MaxStudents) - current
	if rem < 0 {
		rem = 0
	}
	return &rem
}

func (s *SubscriptionService) IsStudentLimitReachedForSchool(ctx context.Context, schoolID int64) bool {
	rem := s.GetRemainingStudentQuotaForSchool(ctx, schoolID)
	if rem == nil {
		return false
	}
	return *rem <= 0
}

func (s *SubscriptionService) GetSchoolLicenseInfo(ctx context.Context, schoolID int64) domain.LicenseInfo {
	meta, err := s.getSchoolMeta(ctx, schoolID)
	if err != nil {
		return domain.LicenseInfo{IsSchoolActive: false}
	}

	now := time.Now().In(s.cfg.Location)
	isExpired := false
	var expiredISO *string
	var expiredFormatted *string
	var daysRemaining *int

	if meta.ExpiredAt != nil {
		expLocal := meta.ExpiredAt.In(s.cfg.Location)
		isExpired = now.After(expLocal)
		iso := expLocal.Format(time.RFC3339)
		fmtStr := expLocal.Format("02 Jan 2006 15:04")
		expiredISO = &iso
		expiredFormatted = &fmtStr

		days := 0
		if !isExpired {
			days = int(math.Ceil(expLocal.Sub(now).Seconds() / 86400.0))
		}
		daysRemaining = &days
	}

	current := s.GetSchoolStudentsCount(ctx, schoolID)
	var rem *int64
	if meta.MaxStudents != nil {
		r := int64(*meta.MaxStudents) - current
		if r < 0 {
			r = 0
		}
		rem = &r
	}
	limitReached := meta.MaxStudents != nil && current >= int64(*meta.MaxStudents)

	return domain.LicenseInfo{
		IsSchoolActive:        meta.IsActive,
		ExpiredAt:             expiredISO,
		ExpiredAtFormatted:    expiredFormatted,
		IsExpired:             isExpired,
		DaysRemaining:         daysRemaining,
		MaxStudents:           meta.MaxStudents,
		CurrentStudents:       current,
		RemainingStudentQuota: rem,
		IsStudentLimitReached: limitReached,
	}
}

func (s *SubscriptionService) GetDefaultLicenseInfo() domain.LicenseInfo {
	return domain.LicenseInfo{
		IsSchoolActive: true,
	}
}
