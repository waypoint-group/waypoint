// Package workspace manages workspaces and their membership permissions.
package workspace

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/waypoint-group/waypoint/backend/internal/db"
	"github.com/waypoint-group/waypoint/backend/internal/db/sqlc"
)

// Service manages workspaces and workspace membership.
//
// TODO: Move the rest to the package level comment.
//
// Every workspace has exactly one owner and therefore at least one member.
// This invariant is preserved by the following rules:
//   - Workspace creation adds the owner atomically
//   - Workspace owners cannot be removed from the workspace
//   - Deleting the owner's user deletes their workspaces atomically
type Service struct {
	database *db.Database
}

// NewService constructs a workspace service.
func NewService(database *db.Database) *Service {
	return &Service{database: database}
}

// CreateWorkspace atomically creates a workspace and its owner membership.
func (s *Service) CreateWorkspace(
	ctx context.Context,
	request CreateWorkspaceRequest,
) (_ WorkspaceAndMembersPage, createWorkspaceError error) {
	name, err := ParseWorkspaceName(request.WorkspaceName)
	if err != nil {
		return WorkspaceAndMembersPage{}, err
	}

	tx, err := s.database.BeginTx(ctx)
	if err != nil {
		return WorkspaceAndMembersPage{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.RollbackUnlessClosed(ctx); err != nil {
			createWorkspaceError = errors.Join(
				createWorkspaceError,
				fmt.Errorf("rollback transaction: %w", err),
			)
		}
	}()

	wsRow, err := tx.CreateWorkspace(
		ctx,
		sqlc.CreateWorkspaceParams{ID: uuid.NewV7(), Name: name.value.String()},
	)
	if err != nil {
		return WorkspaceAndMembersPage{}, fmt.Errorf("create workspace: %w", err)
	}

	owner, err := tx.AddWorkspaceOwner(
		ctx,
		sqlc.AddWorkspaceOwnerParams{
			WorkspaceID: wsRow.ID,
			UserID:      request.By,
		},
	)
	if err != nil {
		if db.IsForeignKeyViolation(err, "workspace_members_user_id_fkey") {
			return WorkspaceAndMembersPage{}, ErrUserNotFound
		}
		return WorkspaceAndMembersPage{}, fmt.Errorf("add workspace owner: %w", err)
	}

	ws, err := NewWorkspaceFromDB(wsRow)
	if err != nil {
		return WorkspaceAndMembersPage{}, err
	}
	profile := NewWorkspaceMemberProfileFromDB(
		owner.UserID, owner.UserName, owner.DisplayName, owner.Role, owner.JoinedAt.Time,
	)

	if err := tx.Commit(ctx); err != nil {
		return WorkspaceAndMembersPage{}, fmt.Errorf("commit transaction: %w", err)
	}

	return WorkspaceAndMembersPage{
		workspace: ws,
		members:   []WorkspaceMemberProfile{profile},
	}, nil
}

// ReadWorkspace returns workspace details to a current member.
func (s *Service) ReadWorkspace(
	ctx context.Context,
	request ReadWorkspaceRequest,
) (_ WorkspaceAndMembersPage, readWorkspaceError error) {
	// Read the workspace and its first members page from the same snapshot.
	tx, err := s.database.BeginTxWithOpts(ctx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return WorkspaceAndMembersPage{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.RollbackUnlessClosed(ctx); err != nil {
			readWorkspaceError = errors.Join(
				readWorkspaceError,
				fmt.Errorf("rollback transaction: %w", err),
			)
		}
	}()

	wsRow, err := tx.ReadWorkspaceIfPermitted(
		ctx,
		sqlc.ReadWorkspaceIfPermittedParams{
			WorkspaceID: request.WorkspaceID,
			ActorID:     request.By,
		},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return WorkspaceAndMembersPage{}, ErrWorkspaceNotFound
		}
		return WorkspaceAndMembersPage{}, fmt.Errorf("select workspace: %w", err)
	}

	membersPage, err := readWorkspaceMembersPage(
		ctx,
		tx,
		ReadWorkspaceMembersPageRequest{
			WorkspaceID: request.WorkspaceID,
			By:          request.By,
			Limit:       int(request.PageLimit),
		},
	)
	if err != nil {
		return WorkspaceAndMembersPage{}, err
	}

	ws, err := NewWorkspaceFromDB(wsRow)
	if err != nil {
		return WorkspaceAndMembersPage{}, err
	}

	return WorkspaceAndMembersPage{
		workspace: ws,
		members:   membersPage,
	}, nil
}

// ReadWorkspaceMembersPage returns a paginated list of members for a given
// workspace.
func (s *Service) ReadWorkspaceMembersPage(
	ctx context.Context,
	request ReadWorkspaceMembersPageRequest,
) (_ WorkspaceMembersPage, pageErr error) {
	tx, err := s.database.BeginTxWithOpts(
		ctx,
		pgx.TxOptions{
			// Authorization and pagination must see the same memberships.
			IsoLevel:   pgx.RepeatableRead,
			AccessMode: pgx.ReadOnly,
		},
	)
	if err != nil {
		return WorkspaceMembersPage{}, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.RollbackUnlessClosed(ctx); err != nil {
			pageErr = errors.Join(
				pageErr,
				fmt.Errorf("rollback transaction: %w", err),
			)
		}
	}()

	membersPage, err := readWorkspaceMembersPage(ctx, tx, request)
	if err != nil {
		return WorkspaceMembersPage{}, err
	}

	return WorkspaceMembersPage{
		WorkspaceID: request.WorkspaceID,
		Members:     membersPage,
	}, nil
}

func readWorkspaceMembersPage(
	ctx context.Context,
	q sqlc.Querier,
	request ReadWorkspaceMembersPageRequest,
) ([]WorkspaceMemberProfile, error) {
	memberRows, err := q.ReadWorkspaceMembersPageIfPermitted(
		ctx,
		sqlc.ReadWorkspaceMembersPageIfPermittedParams{
			WorkspaceID: request.WorkspaceID,
			ActorID:     request.By,
			AfterUserID: request.AfterMemberID,
			Limit:       int32(request.Limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("read workspace members page: %w", err)
	}

	if len(memberRows) == 0 {
		authorized, err := q.IsWorkspaceMember(ctx, sqlc.IsWorkspaceMemberParams{
			WorkspaceID: request.WorkspaceID,
			ActorID:     request.By,
		})
		if err != nil {
			return nil, fmt.Errorf("check workspace membership: %w", err)
		}
		if !authorized {
			return nil, ErrWorkspaceNotFound
		}
	}

	members := make([]WorkspaceMemberProfile, 0, len(memberRows))
	for _, row := range memberRows {
		members = append(members, NewWorkspaceMemberProfileFromDB(
			row.UserID, row.UserName, row.DisplayName, row.Role, row.JoinedAt.Time,
		))
	}
	return members, nil
}

// AddWorkspaceMember allows the owner to add a registered user as a member.
func (s *Service) AddWorkspaceMember(
	ctx context.Context,
	request AddWorkspaceMemberRequest,
) (*WorkspaceMember, error) {
	member, err := s.database.AddWorkspaceMemberIfPermitted(
		ctx,
		sqlc.AddWorkspaceMemberIfPermittedParams{
			WorkspaceID: request.WorkspaceID,
			UserID:      request.NewMemberID,
			ActorID:     request.By,
		},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWorkspaceNotFound
		}
		if db.IsForeignKeyViolation(err, "workspace_members_workspace_id_fkey") {
			return nil, ErrWorkspaceNotFound
		}
		if db.IsForeignKeyViolation(err, "workspace_members_user_id_fkey") {
			return nil, ErrUserNotFound
		}
		if db.IsUniqueViolation(err, "workspace_members_pkey") {
			return nil, ErrAlreadyMember
		}
		return nil, fmt.Errorf("add workspace member: %w", err)
	}
	result := NewMemberFromDB(member)
	return &result, nil
}

// RemoveWorkspaceMember allows the owner to remove another user and their
// channel memberships.
func (s *Service) RemoveWorkspaceMember(
	ctx context.Context,
	request RemoveWorkspaceMemberRequest,
) error {
	result, err := s.database.RemoveWorkspaceMemberIfPermitted(
		ctx,
		sqlc.RemoveWorkspaceMemberIfPermittedParams{
			WorkspaceID: request.WorkspaceID,
			UserID:      request.MemberID,
			ActorID:     request.By,
		},
	)
	if err != nil {
		return fmt.Errorf("remove workspace member: %w", err)
	}
	if result.Removed {
		return nil
	}
	// Only authorized callers may learn that the target is the owner.
	if result.Authorized && result.TargetIsOwner {
		return ErrOwnerRemoval
	}
	return ErrWorkspaceNotFound
}

// DeleteWorkspace allows the owner to delete a workspace. It removes the
// workspace and all associated members and channels.
//
// Deletion is possible even when there are other members still in the workspace.
func (s *Service) DeleteWorkspace(
	ctx context.Context,
	request DeleteWorkspaceRequest,
) (deleteWorkspaceError error) {
	// Delete the workspace. Workspace memberships, channels and channel
	// memberships are deleted automatically by database cascade foreign keys.
	removed, err := s.database.DeleteWorkspaceIfPermitted(
		ctx,
		sqlc.DeleteWorkspaceIfPermittedParams{
			WorkspaceID: request.WorkspaceID,
			ActorID:     request.By,
		},
	)
	if err != nil {
		return fmt.Errorf("delete workspace: %w", err)
	}
	if removed == 0 {
		return ErrWorkspaceNotFound
	}
	return nil
}
