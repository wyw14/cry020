package application

import (
	"context"
	"strings"

	"github.com/wyw14/cry020/internal/domain"
)

type ApplicationService struct {
	repo  Repository
	clock Clock
	ids   IDGenerator
}

type CreateApplicationInput struct {
	EnterpriseID string
	Title       string
	Body        string
	Type        string
	Visibility  domain.ApplicationVisibility
	Priority    int
	Tags        []string
	AssigneeID  string
}

func NewApplicationService(repo Repository, clock Clock, ids IDGenerator) *ApplicationService {
	return &ApplicationService{repo: repo, clock: clock, ids: ids}
}

func (s *ApplicationService) Create(ctx context.Context, actorID, idempotencyKey string, in CreateApplicationInput, meta RequestMeta) (domain.Application, error) {
	member, err := s.repo.Membership(ctx, in.EnterpriseID, actorID)
	if err != nil || member.Status != domain.MembershipActive || member.Role == domain.RoleVisitor {
		return domain.Application{}, domain.ErrForbidden
	}
	if strings.TrimSpace(in.Title) == "" || idempotencyKey == "" {
		return domain.Application{}, domain.ErrInvalidTransition
	}
	scope := domain.IdempotencyScope(in.EnterpriseID, actorID, "applicationRecord.create", idempotencyKey)
	applicationRecordID, err := s.repo.DoIdempotent(ctx, scope, func() (string, error) {
		now := s.clock.Now()
		applicationRecord := domain.Application{ID: s.ids.New(), EnterpriseID: in.EnterpriseID, Title: strings.TrimSpace(in.Title), Body: in.Body, Type: in.Type, Visibility: in.Visibility, Status: domain.ApplicationDraft, Priority: in.Priority, Tags: append([]string(nil), in.Tags...), CreatorID: actorID, AssigneeID: in.AssigneeID, CreatedAt: now, UpdatedAt: now}
		if err := s.repo.CreateApplication(ctx, applicationRecord); err != nil {
			return "", err
		}
		if err := s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), EnterpriseID: in.EnterpriseID, ActorID: actorID, ApplicationID: applicationRecord.ID, Kind: "applicationRecord.created", CreatedAt: now}); err != nil {
			return "", err
		}
		_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, EnterpriseID: in.EnterpriseID, Action: "applicationRecord.create", TargetType: "applicationRecord", TargetID: applicationRecord.ID, RequestID: meta.RequestID, CreatedAt: now})
		return applicationRecord.ID, nil
	})
	if err != nil {
		return domain.Application{}, err
	}
	return s.repo.ApplicationByID(ctx, applicationRecordID)
}

func (s *ApplicationService) Transition(ctx context.Context, actorID, applicationRecordID string, to domain.ApplicationStatus, meta RequestMeta) (domain.Application, error) {
	applicationRecord, err := s.repo.ApplicationByID(ctx, applicationRecordID)
	if err != nil {
		return domain.Application{}, err
	}
	actor, err := s.repo.UserByID(ctx, actorID)
	if err != nil {
		return domain.Application{}, err
	}
	member, _ := s.repo.Membership(ctx, applicationRecord.EnterpriseID, actorID)
	if !domain.CanEditApplication(actor, applicationRecord, &member) || !applicationRecord.CanTransition(to) {
		return domain.Application{}, domain.ErrForbidden
	}
	applicationRecord.Status = to
	applicationRecord.UpdatedAt = s.clock.Now()
	if err := s.repo.UpdateApplication(ctx, applicationRecord); err != nil {
		return domain.Application{}, err
	}
	_ = s.repo.AppendActivity(ctx, domain.Activity{ID: s.ids.New(), EnterpriseID: applicationRecord.EnterpriseID, ActorID: actorID, ApplicationID: applicationRecord.ID, Kind: "applicationRecord." + string(to), CreatedAt: applicationRecord.UpdatedAt})
	_ = s.repo.AppendAudit(ctx, domain.AuditEvent{ID: s.ids.New(), ActorID: actorID, EnterpriseID: applicationRecord.EnterpriseID, Action: "applicationRecord.transition", TargetType: "applicationRecord", TargetID: applicationRecord.ID, Metadata: map[string]any{"status": to}, RequestID: meta.RequestID, CreatedAt: applicationRecord.UpdatedAt})
	return applicationRecord, nil
}
