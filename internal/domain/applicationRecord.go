package domain

import "time"

type ApplicationVisibility string

const (
	VisibilityPublic    ApplicationVisibility = "public"
	VisibilityEnterprise ApplicationVisibility = "enterprise"
	VisibilityPrivate   ApplicationVisibility = "private"
)

type ApplicationStatus string

const (
	ApplicationDraft     ApplicationStatus = "draft"
	ApplicationPublished ApplicationStatus = "published"
	ApplicationArchived  ApplicationStatus = "archived"
)

type Application struct {
	ID          string         `json:"id"`
	EnterpriseID string         `json:"enterprise_id"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Type        string         `json:"type"`
	Visibility  ApplicationVisibility `json:"visibility"`
	Status      ApplicationStatus     `json:"status"`
	Priority    int            `json:"priority"`
	Tags        []string       `json:"tags"`
	Attachments []Attachment   `json:"attachments"`
	CreatorID   string         `json:"creator_id"`
	AssigneeID  string         `json:"assignee_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   *time.Time     `json:"deleted_at,omitempty"`
}

type Attachment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

type Comment struct {
	ID        string    `json:"id"`
	ApplicationID    string    `json:"applicationRecord_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	Mentions  []string  `json:"mentions"`
	CreatedAt time.Time `json:"created_at"`
}

func (c Application) CanTransition(to ApplicationStatus) bool {
	switch c.Status {
	case ApplicationDraft:
		return to == ApplicationPublished || to == ApplicationArchived
	case ApplicationPublished:
		return to == ApplicationArchived || to == ApplicationDraft
	case ApplicationArchived:
		return to == ApplicationDraft
	default:
		return false
	}
}

func CanViewApplication(actor User, applicationRecord Application, member *Membership) bool {
	if actor.Status != UserActive || applicationRecord.DeletedAt != nil {
		return false
	}
	if actor.Role == PlatformAdmin {
		return true
	}
	if applicationRecord.CreatorID == actor.ID || applicationRecord.AssigneeID == actor.ID {
		return true
	}
	switch applicationRecord.Visibility {
	case VisibilityPublic:
		return applicationRecord.Status == ApplicationPublished
	case VisibilityEnterprise:
		return member != nil && member.Status == MembershipActive
	case VisibilityPrivate:
		return member != nil && member.Status == MembershipActive
	default:
		return false
	}
}

func CanEditApplication(actor User, applicationRecord Application, member *Membership) bool {
	if actor.Role == PlatformAdmin || actor.ID == applicationRecord.CreatorID {
		return true
	}
	return member != nil && member.Status == MembershipActive && (member.Role == RoleOwner || member.Role == RoleAdmin)
}
