-- name: CreateWorkspace :one
INSERT INTO workspaces (id, name)
VALUES ($1, $2)
RETURNING *;

-- name: AddWorkspaceOwner :one
WITH owner AS (
    INSERT INTO workspace_members (workspace_id, user_id, role)
    VALUES ($1, $2, 'owner')
    RETURNING user_id, role, joined_at
)
SELECT
    owner.user_id,
    u.user_name,
    u.display_name,
    owner.role,
    owner.joined_at
FROM owner
JOIN users AS u ON u.id = owner.user_id;

-- name: DeleteWorkspacesOwnedByUser :exec
DELETE FROM workspaces AS w
WHERE EXISTS (
    SELECT 1
    FROM workspace_members AS wm
    WHERE wm.workspace_id = w.id
        AND wm.user_id = $1
        AND wm.role = 'owner'
);

-- name: ReadUserWorkspaces :many
SELECT w.id, w.name
FROM workspaces AS w
JOIN workspace_members AS wm ON wm.workspace_id = w.id
WHERE wm.user_id = $1
ORDER BY w.id;

-- name: IsWorkspaceMember :one
SELECT EXISTS (
    SELECT 1
    FROM workspace_members AS wm
    WHERE wm.workspace_id = sqlc.arg(workspace_id)
        AND wm.user_id = sqlc.arg(actor_id)
);

-- TODO: Add an index on workspace_members (user_id, workspace_id) to speed up
-- listing a user's workspaces and cascading membership deletes during user deletion.
