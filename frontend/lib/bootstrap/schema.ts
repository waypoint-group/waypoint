import { zMeResponse } from "@/lib/api/schemas.gen"
import { userSchema } from "@/lib/schemas/user"
import type { WorkspacePreviewType } from "@/lib/schemas/workspace"

export const bootstrapSchema = zMeResponse
  .extend({ user: userSchema })
  .transform(({ workspace_memberships, ...rest }) => ({
    ...rest,
    workspaceMemberships: workspace_memberships.map(
      ({ workspace_id, workspace_name }): WorkspacePreviewType => ({
        id: workspace_id,
        name: workspace_name,
      })
    ),
  }))

export type BootstrapType = ReturnType<typeof bootstrapSchema.parse>
