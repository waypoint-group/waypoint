import type { z } from "zod"

import { zWorkspace } from "@/lib/api/schemas.gen"

export const workspacePreviewSchema = zWorkspace.pick({ id: true, name: true })

export type WorkspacePreviewType = z.infer<typeof workspacePreviewSchema>

export const workspaceSchema = zWorkspace.transform(
  ({ created_at, members_page, ...rest }) => ({
    ...rest,
    membersPage: members_page.map(
      ({ user_id, user_name, display_name, joined_at, ...member }) => ({
        ...member,
        userId: user_id,
        username: user_name,
        displayName: display_name,
        joinedAt: joined_at,
      })
    ),
    createdAt: created_at,
  })
)

export type WorkspaceType = z.infer<typeof workspaceSchema>

export type WorkspaceMemberType = WorkspaceType["membersPage"][number]
