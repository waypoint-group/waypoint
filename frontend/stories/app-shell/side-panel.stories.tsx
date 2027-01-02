import type { Meta, StoryObj } from "@storybook/nextjs-vite"
import { expect } from "storybook/test"

import { SidePanel } from "@/components/app-shell/side-panel"
import { PreferencesProvider } from "@/lib/preferences/context"

const meta = {
  component: SidePanel,
  args: {
    title: "Members",
    children: (isCollapsed) => (
      <p className="p-2 text-sm">{isCollapsed ? "Mini" : "Full content"}</p>
    ),
  },
  decorators: [
    (Story, { parameters }) => (
      <PreferencesProvider
        userId="story-user"
        initialPreferences={parameters.preferences ?? {}}
      >
        <div className="flex h-96 justify-end">
          <Story />
        </div>
      </PreferencesProvider>
    ),
  ],
} satisfies Meta<typeof SidePanel>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {
  play: async ({ canvas, userEvent }) => {
    await expect(canvas.getByText("Full content")).toBeVisible()

    await userEvent.click(
      canvas.getByRole("button", { name: "Collapse members" })
    )
    await expect(canvas.getByText("Mini")).toBeVisible()

    const expandButton = canvas.getByRole("button", { name: "Expand members" })
    // The toggle must survive collapsing, so keyboard users don't lose their place.
    await expect(expandButton).toHaveFocus()

    await userEvent.click(expandButton)
    await expect(canvas.getByText("Full content")).toBeVisible()
  },
}

export const Collapsed: Story = {
  parameters: { preferences: { isSidePanelOpen: false } },
  play: async ({ canvas }) => {
    await expect(canvas.getByText("Mini")).toBeVisible()
    await expect(
      canvas.getByRole("button", { name: "Expand members" })
    ).toBeVisible()
  },
}
