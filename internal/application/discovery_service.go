package application

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/wyw14/cry020/internal/domain"
)

type DiscoveryService struct {
	repo Repository
}

func NewDiscoveryService(repo Repository) *DiscoveryService {
	return &DiscoveryService{repo: repo}
}

func (s *DiscoveryService) Search(ctx context.Context, actorID, enterpriseID string, filter SearchFilter) ([]domain.Application, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, enterpriseID, actorID)
	applicationRecords, err := s.repo.ListApplications(ctx, enterpriseID)
	if err != nil {
		return nil, err
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	visible := make([]domain.Application, 0, len(applicationRecords))
	for _, applicationRecord := range applicationRecords {
		if !domain.CanViewApplication(actor, applicationRecord, &member) {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(applicationRecord.Title+" "+applicationRecord.Body), query) {
			continue
		}
		if filter.AuthorID != "" && applicationRecord.CreatorID != filter.AuthorID {
			continue
		}
		if filter.Status != "" && applicationRecord.Status != filter.Status {
			continue
		}
		if filter.From != nil && applicationRecord.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && applicationRecord.CreatedAt.After(*filter.To) {
			continue
		}
		if len(filter.Tags) > 0 && !containsAll(applicationRecord.Tags, filter.Tags) {
			continue
		}
		visible = append(visible, applicationRecord)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		if filter.Sort == "priority" {
			return visible[i].Priority > visible[j].Priority
		}
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(visible) {
		return []domain.Application{}, nil
	}
	end := start + size
	if end > len(visible) {
		end = len(visible)
	}
	return visible[start:end], nil
}

func (s *DiscoveryService) RecentActivity(ctx context.Context, actorID, enterpriseID string) ([]domain.Activity, error) {
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return nil, err
	}
	member, _ := s.repo.Membership(ctx, enterpriseID, actorID)
	items, err := s.repo.ListActivities(ctx, enterpriseID)
	if err != nil {
		return nil, err
	}
	visible := make([]domain.Activity, 0, len(items))
	for _, item := range items {
		if item.ApplicationID == "" {
			visible = append(visible, item)
			continue
		}
		applicationRecord, err := s.repo.ApplicationByID(ctx, item.ApplicationID)
		if err == nil && domain.CanViewApplication(actor, applicationRecord, &member) {
			visible = append(visible, item)
		}
	}
	return visible, nil
}

func (s *DiscoveryService) EnterpriseStats(ctx context.Context, actorID, enterpriseID string, now time.Time) (domain.Stats, error) {
	applicationRecords, err := s.Search(ctx, actorID, enterpriseID, SearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return domain.Stats{}, err
	}
	stats := domain.Stats{Recent30Days: map[string]int{}, VisibleApplications: len(applicationRecords)}
	for _, applicationRecord := range applicationRecords {
		if applicationRecord.Status == domain.ApplicationPublished {
			stats.Published++
		}
		if applicationRecord.CreatedAt.After(now.AddDate(0, 0, -30)) {
			stats.Recent30Days[applicationRecord.CreatedAt.Format("2006-01-02")]++
		}
		comments, err := s.repo.ListComments(ctx, applicationRecord.ID)
		if err == nil {
			stats.Comments += len(comments)
		}
	}
	return stats, nil
}

func containsAll(have, want []string) bool {
	set := make(map[string]struct{}, len(have))
	for _, item := range have {
		set[strings.ToLower(item)] = struct{}{}
	}
	for _, item := range want {
		if _, ok := set[strings.ToLower(item)]; !ok {
			return false
		}
	}
	return true
}
