import { HydrationBoundary, dehydrate, noop } from "@tanstack/react-query"

import { WorkspaceShell } from "@/features/workspaces/components/workspace-shell"
import { getWorkspace } from "@/features/workspaces/data"
import { workspaceQueryKey } from "@/features/workspaces/query-keys"
import { getQueryClient } from "@/lib/query/client"

const WorkspaceLayout = async ({
  children,
  params,
}: LayoutProps<"/workspaces/[workspaceId]">) => {
  const { workspaceId } = await params
  const queryClient = getQueryClient()

  // Not awaited, so a workspace the client already has (e.g. just created) shows without waiting for this.
  // Errors are left to WorkspaceShell, which gets them through the dehydrated query.
  queryClient
    .query({
      queryKey: workspaceQueryKey(workspaceId),
      queryFn: () => getWorkspace(workspaceId),
    })
    .catch(noop)

  return (
    <HydrationBoundary state={dehydrate(queryClient)}>
      <WorkspaceShell workspaceId={workspaceId}>{children}</WorkspaceShell>
    </HydrationBoundary>
  )
}

export default WorkspaceLayout
