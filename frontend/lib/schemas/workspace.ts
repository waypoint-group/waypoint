import type { z } from "zod"

import { zWorkspace } from "@/lib/api/schemas.gen"

export const workspacePreviewSchema = zWorkspace.pick({ id: true, name: true })

export type WorkspacePreviewType = z.infer<typeof workspacePreviewSchema>

export const workspaceSchema = zWorkspace.transform(
  ({ created_at, ...rest }) => ({
    ...rest,
    createdAt: created_at,
  })
)

export type WorkspaceType = z.infer<typeof workspaceSchema>
