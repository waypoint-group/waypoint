-- name: ReadWorkspaceIfPermitted :one
SELECT w.*
FROM workspaces AS w
JOIN workspace_members AS wm
    ON wm.workspace_id = w.id
WHERE w.id = sqlc.arg(workspace_id)
    AND wm.user_id = sqlc.arg(actor_id);

-- name: AddWorkspaceMemberIfPermitted :one
INSERT INTO workspace_members (workspace_id, user_id)
SELECT sqlc.arg(workspace_id)::uuid, sqlc.arg(user_id)::uuid
WHERE EXISTS (
    SELECT 1
    FROM workspace_members AS wm
    WHERE wm.workspace_id = sqlc.arg(workspace_id)
        AND wm.user_id = sqlc.arg(actor_id)
        AND wm.role = 'owner'
)
RETURNING *;

-- name: RemoveWorkspaceMemberIfPermitted :one
WITH authorized_actor AS (
    SELECT 1
    FROM workspace_members AS wm1
    WHERE wm1.workspace_id = sqlc.arg(workspace_id)
        AND wm1.user_id = sqlc.arg(actor_id)
        AND wm1.role = 'owner'
), removed AS (
    DELETE FROM workspace_members AS wm2
    WHERE wm2.workspace_id = sqlc.arg(workspace_id)
        AND wm2.user_id = sqlc.arg(user_id)
        AND wm2.role <> 'owner'
        AND EXISTS (SELECT 1 FROM authorized_actor)
    RETURNING 1
)
SELECT
    EXISTS (SELECT 1 FROM authorized_actor) AS authorized,
    EXISTS (SELECT 1 FROM removed) AS removed,
    EXISTS (
        SELECT 1
        FROM workspace_members AS wm3
        WHERE wm3.workspace_id = sqlc.arg(workspace_id)
            AND wm3.user_id = sqlc.arg(user_id)
            AND wm3.role = 'owner'
    ) AS target_is_owner;

-- name: DeleteWorkspaceIfPermitted :execrows
DELETE FROM workspaces AS w
WHERE w.id = sqlc.arg(workspace_id)
    AND EXISTS (
        SELECT 1
        FROM workspace_members AS wm
        WHERE wm.workspace_id = w.id
            AND wm.user_id = sqlc.arg(actor_id)
            AND wm.role = 'owner'
    );
