package workspace

import (
	"time"
	"uuid"

	"github.com/waypoint-group/waypoint/backend/internal/db/sqlc"
	"github.com/waypoint-group/waypoint/backend/internal/user"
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
}

// NewMemberFromDB converts a database membership into its public representation.
func NewMemberFromDB(row sqlc.WorkspaceMember) WorkspaceMember {
	return WorkspaceMember{
		WorkspaceID: row.WorkspaceID,
		UserID:      row.UserID,
	}
}

type WorkspaceMemberProfile struct {
	UserID      uuid.UUID
	UserName    user.Username
	DisplayName user.DisplayName
	Role        WorkspaceRole
	JoinedAt    time.Time
}

// NewWorkspaceMemberProfileFromDB converts a database member profile into its
// public representation.
func NewWorkspaceMemberProfileFromDB(
	userID uuid.UUID,
	rawUserName, rawDisplayName, role string,
	joinedAt time.Time,
) WorkspaceMemberProfile {
	userName, err := user.ParseUsername(rawUserName)
	if err != nil {
		panic(err)
	}
	displayName, err := user.ParseDisplayName(rawDisplayName)
	if err != nil {
		panic(err)
	}
	return WorkspaceMemberProfile{
		UserID:      userID,
		UserName:    userName,
		DisplayName: displayName,
		Role:        WorkspaceRole(role),
		JoinedAt:    joinedAt,
	}
}

type WorkspaceMembersPage struct {
	WorkspaceID uuid.UUID
	Members     []WorkspaceMemberProfile
}

type AddWorkspaceMemberRequest struct {
	WorkspaceID uuid.UUID
	// TODO: Rename to `ToAddMemberID`
	NewMemberID uuid.UUID
	// TODO: Move these to the top in each struct like this one.
	By uuid.UUID
}

type ReadWorkspaceMembersPageRequest struct {
	WorkspaceID   uuid.UUID
	AfterMemberID *uuid.UUID
	// TODO: Should this be unsigned?
	Limit int
	By    uuid.UUID
}

type RemoveWorkspaceMemberRequest struct {
	WorkspaceID uuid.UUID
	// TODO: Rename to `ToRemoveMemberID`
	MemberID uuid.UUID
	By       uuid.UUID
}
