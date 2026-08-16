package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry020/internal/domain"
)

func (s *Store) CreateApplication(ctx context.Context, applicationRecord domain.Application) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.applicationRecords[applicationRecord.ID]; exists {
		return domain.ErrConflict
	}
	s.applicationRecords[applicationRecord.ID] = cloneApplication(applicationRecord)
	return nil
}

func (s *Store) UpdateApplication(ctx context.Context, applicationRecord domain.Application) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.applicationRecords[applicationRecord.ID]; !exists {
		return domain.ErrNotFound
	}
	s.applicationRecords[applicationRecord.ID] = cloneApplication(applicationRecord)
	return nil
}

func (s *Store) ApplicationByID(ctx context.Context, id string) (domain.Application, error) {
	if err := checkContext(ctx); err != nil {
		return domain.Application{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	applicationRecord, ok := s.applicationRecords[id]
	if !ok {
		return domain.Application{}, domain.ErrNotFound
	}
	return cloneApplication(applicationRecord), nil
}

func (s *Store) ListApplications(ctx context.Context, enterpriseID string) ([]domain.Application, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]domain.Application, 0, len(s.applicationRecords))
	for _, applicationRecord := range s.applicationRecords {
		if applicationRecord.EnterpriseID == enterpriseID && applicationRecord.DeletedAt == nil {
			items = append(items, cloneApplication(applicationRecord))
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.applicationRecords[comment.ApplicationID]; !exists {
		return domain.ErrNotFound
	}
	comment.Mentions = append([]string(nil), comment.Mentions...)
	s.comments[comment.ApplicationID] = append(s.comments[comment.ApplicationID], comment)
	return nil
}

func (s *Store) ListComments(ctx context.Context, applicationRecordID string) ([]domain.Comment, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := append([]domain.Comment(nil), s.comments[applicationRecordID]...)
	for i := range items {
		items[i].Mentions = append([]string(nil), items[i].Mentions...)
	}
	return items, nil
}

func (s *Store) AppendActivity(ctx context.Context, activity domain.Activity) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activities[activity.EnterpriseID] = append(s.activities[activity.EnterpriseID], activity)
	return nil
}

func (s *Store) ListActivities(ctx context.Context, enterpriseID string) ([]domain.Activity, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.Activity(nil), s.activities[enterpriseID]...), nil
}

func (s *Store) AppendAudit(ctx context.Context, audit domain.AuditEvent) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.audits = append(s.audits, audit)
	return nil
}

func (s *Store) ListAudits(ctx context.Context) ([]domain.AuditEvent, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]domain.AuditEvent(nil), s.audits...), nil
}
