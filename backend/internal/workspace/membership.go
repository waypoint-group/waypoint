package workspace

import (
	"uuid"

	"github.com/waypoint-group/waypoint/backend/internal/db/sqlc"
)

// WorkspaceRole determines a member’s permissions within a workspace.
//
// NOTE: The admin role should be ignored for now; only owners can manage a workspace.
type WorkspaceRole string

const (
	// WorkspaceRoleOwner may add and remove members and delete the workspace.
	WorkspaceRoleOwner WorkspaceRole = "owner"
	// WorkspaceRoleMember may view the workspace.
	WorkspaceRoleMember WorkspaceRole = "member"
)

type WorkspaceMember struct {
	WorkspaceID uuid.UUID
	UserID      uuid.UUID
	Role        WorkspaceRole
}

// NewMemberFromDB converts a database membership into its public representation.
func NewMemberFromDB(row sqlc.WorkspaceMember) WorkspaceMember {
	return WorkspaceMember{
		WorkspaceID: row.WorkspaceID,
		UserID:      row.UserID,
		Role:        WorkspaceRole(row.Role),
	}
}

type WorkspaceMemberSummary struct {
	UserID uuid.UUID
	Role   WorkspaceRole
}
