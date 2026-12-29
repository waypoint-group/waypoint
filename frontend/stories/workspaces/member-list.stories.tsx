import type { Meta, StoryObj } from "@storybook/nextjs-vite"
import { expect, screen, waitFor } from "storybook/test"

import { MemberList } from "@/features/workspaces/components/member-list"
import type { WorkspaceMemberType } from "@/lib/schemas/workspace"
import { cn } from "@/lib/utils"

const owner: WorkspaceMemberType = {
  userId: "user-0",
  username: "maria",
  displayName: "Maria Lund",
  role: "owner",
  joinedAt: "2026-01-01T12:00:00Z",
}

const members = Array.from({ length: 49 }, (_, index): WorkspaceMemberType => ({
  userId: `user-${index + 1}`,
  username: `member_${index + 1}`,
  displayName: `Member ${index + 1}`,
  role: "member",
  joinedAt: "2026-01-02T12:00:00Z",
}))

const meta = {
  component: MemberList,
  args: { members: [owner, ...members], isCollapsed: false },
  decorators: [
    (Story, { args }) => (
      <div className={cn("h-96 border", args.isCollapsed ? "w-16" : "w-60")}>
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof MemberList>

export default meta
type Story = StoryObj<typeof meta>

export const FullPage: Story = {
  play: async ({ canvas }) => {
    await expect(canvas.getAllByRole("listitem")).toHaveLength(50)
    await expect(canvas.getByText("@maria")).toBeVisible()
    await expect(
      canvas.getAllByRole("img", { name: "Workspace owner" })
    ).toHaveLength(1)
  },
}

export const OnlyOwner: Story = { args: { members: [owner] } }

export const Collapsed: Story = {
  args: { isCollapsed: true },
  play: async ({ canvas, userEvent }) => {
    const items = canvas.getAllByRole("listitem")
    await expect(items).toHaveLength(50)
    await expect(canvas.queryByText("@maria")).not.toBeInTheDocument()
    await expect(
      canvas.getAllByRole("img", { name: "Workspace owner" })
    ).toHaveLength(1)

    // Avatars look alike, so the name has to be reachable on hover.
    await userEvent.hover(items[1])
    const tooltip = await screen.findByText("Member 1", {
      selector: "[data-slot=tooltip-content]",
    })
    // It fades in, so it isn't visible the moment it mounts.
    await waitFor(() => expect(tooltip).toBeVisible())
  },
}
