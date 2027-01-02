// Kept apart from the hook so the server prefetch can share it without importing client-only code.
export const workspaceQueryKey = (workspaceId: string) =>
  ["workspaces", workspaceId] as const
