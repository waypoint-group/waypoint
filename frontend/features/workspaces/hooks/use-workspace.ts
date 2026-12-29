"use client"

import { useSuspenseQuery } from "@tanstack/react-query"

import type { WorkspaceResultType } from "@/features/workspaces/data"
import { workspaceQueryKey } from "@/features/workspaces/query-keys"
import { apiFetch } from "@/lib/api/client"
import { ApiError } from "@/lib/api/error"
import { workspaceSchema } from "@/lib/schemas/workspace"

// Client-side counterpart of getWorkspace, used for refetches after the layout's prefetch.
const fetchWorkspace = async (
  workspaceId: string
): Promise<WorkspaceResultType> => {
  try {
    const data = await apiFetch(
      `/workspaces/${encodeURIComponent(workspaceId)}`,
      workspaceSchema
    )

    return { status: "ok", data }
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      return { status: "unauthenticated" }
    }

    if (
      error instanceof ApiError &&
      (error.status === 403 || error.status === 404)
    ) {
      return { status: "notFound" }
    }

    throw error
  }
}

export const useWorkspace = (workspaceId: string) =>
  useSuspenseQuery({
    queryKey: workspaceQueryKey(workspaceId),
    queryFn: () => fetchWorkspace(workspaceId),
  }).data
