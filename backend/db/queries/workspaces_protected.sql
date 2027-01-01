-- name: ReadWorkspaceIfPermitted :one
SELECT w.*
FROM workspaces AS w
JOIN workspace_members AS wm
    ON wm.workspace_id = w.id
WHERE w.id = sqlc.arg(workspace_id)
    AND wm.user_id = sqlc.arg(actor_id);


-- TODO: When adding role changes or ownership transfers, consider FOR SHARE
-- on the actor's membership in the authorization checks below to prevent
-- revocation before commit. Review lock ordering with cascading deletes.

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
WITH authorized AS (
    SELECT 1
    FROM workspace_members AS actor
    WHERE actor.workspace_id = sqlc.arg(workspace_id)
        AND actor.user_id = sqlc.arg(actor_id)
        AND actor.role = 'owner'
), removed AS (
    DELETE FROM workspace_members AS member
    WHERE member.workspace_id = sqlc.arg(workspace_id)
        AND member.user_id = sqlc.arg(user_id)
        AND member.role <> 'owner'
        AND EXISTS (SELECT 1 FROM authorized)
    RETURNING 1
)
SELECT
    EXISTS (SELECT 1 FROM authorized) AS authorized,
    EXISTS (SELECT 1 FROM removed) AS removed,
    EXISTS (
        SELECT 1
        FROM workspace_members AS wm
        WHERE wm.workspace_id = sqlc.arg(workspace_id)
            AND wm.user_id = sqlc.arg(user_id)
            AND wm.role = 'owner'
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
