import { expect, test } from "vitest"

import { createUserRequestSchema } from "@/features/onboarding/schema"
import { createWorkspaceRequestSchema } from "@/features/workspaces/schema"
import { bootstrapSchema } from "@/lib/bootstrap/schema"
import {
  workspacePreviewSchema,
  workspaceSchema,
} from "@/lib/schemas/workspace"

const id = "64fb7570-07fc-4b25-a83e-a2f8365f2dba"
const created_at = "2026-01-02T10:00:00+01:00"
const user = {
  id,
  email: "sam@example.com",
  user_name: "sam",
  display_name: "Sam",
  created_at,
}
const workspace = {
  id,
  name: "Team",
  members: [{ user_id: id, role: "owner" }],
  created_at,
}

test("bootstrap maps the wire user and memberships into app values", () => {
  expect(
    bootstrapSchema.parse({
      user,
      workspace_memberships: [{ workspace_id: id, workspace_name: "Team" }],
    })
  ).toEqual({
    user: {
      id,
      email: user.email,
      username: "sam",
      displayName: "Sam",
      createdAt: new Date("2026-01-02T09:00:00Z"),
    },
    workspaceMemberships: [{ id, name: "Team" }],
  })
})

test("workspace keeps timestamp strings and maps member IDs", () => {
  expect(workspaceSchema.parse(workspace)).toEqual({
    id,
    name: "Team",
    createdAt: created_at,
    members: [{ userId: id, role: "owner" }],
  })
  expect(workspacePreviewSchema.parse(workspace)).toEqual({ id, name: "Team" })
})

test.each([
  { id: "invalid" },
  { created_at: "yesterday" },
  { name: undefined },
  { members: [{ user_id: id, role: "admin" }] },
  { members: [{ user_id: "invalid", role: "member" }] },
])("rejects invalid workspace fields %o", (fields) => {
  expect(workspaceSchema.safeParse({ ...workspace, ...fields }).success).toBe(
    false
  )
})

test("onboarding produces a validated API request", () => {
  expect(
    createUserRequestSchema.parse({ username: "sam", displayName: "Sam" })
  ).toEqual({ user_name: "sam", display_name: "Sam" })
})

test("workspace creation normalizes the name before validating the request", () => {
  expect(createWorkspaceRequestSchema.parse({ name: "  Team  " })).toEqual({
    name: "Team",
  })
})

test("bootstrap accepts empty membership lists and rejects invalid emails", () => {
  expect(
    bootstrapSchema.parse({ user, workspace_memberships: [] })
      .workspaceMemberships
  ).toEqual([])
  expect(
    bootstrapSchema.safeParse({
      user: { ...user, email: "invalid" },
      workspace_memberships: [],
    }).success
  ).toBe(false)
})
