package workspace

import (
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/waypoint-group/waypoint/backend/internal/db/sqlc"
	"github.com/waypoint-group/waypoint/backend/internal/text"
)

const (
	MinWorkspaceNameLength = 1
	MaxWorkspaceNameLength = 32
)

type WorkspaceName struct {
	value text.Text
}

func ParseWorkspaceName(s string) (WorkspaceName, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n < MinWorkspaceNameLength || n > MaxWorkspaceNameLength {
		return WorkspaceName{}, ErrInvalidWorkspaceName
	}

	value, err := text.Parse(s)
	if err != nil {
		return WorkspaceName{}, err
	}

	return WorkspaceName{value: value}, nil
}

func (w WorkspaceName) String() string { return w.value.String() }

type CreateWorkspaceRequest struct {
	WorkspaceName string
	By            uuid.UUID
}

type ReadWorkspaceRequest struct {
	WorkspaceID uuid.UUID
	PageLimit   uint
	By          uuid.UUID
}

type DeleteWorkspaceRequest struct {
	WorkspaceID uuid.UUID
	By          uuid.UUID
}

type Workspace struct {
	ID        uuid.UUID
	Name      WorkspaceName
	CreatedAt time.Time
}

type WorkspaceAndMembersPage struct {
	workspace Workspace
	members   []WorkspaceMemberProfile
}

// NewWorkspaceFromDB combines workspace details and an ordered membership list.
func NewWorkspaceFromDB(row sqlc.Workspace) (Workspace, error) {
	Name, err := ParseWorkspaceName(row.Name)
	if err != nil {
		panic(err)
	}
	return Workspace{
		ID:        row.ID,
		Name:      Name,
		CreatedAt: row.CreatedAt.Time,
	}, nil
}
