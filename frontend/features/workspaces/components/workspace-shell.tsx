"use client"

import { notFound, redirect } from "next/navigation"

import { SidePanel } from "@/components/app-shell/side-panel"
import { SidebarLayout } from "@/components/app-shell/sidebar-layout"
import { ChannelList } from "@/features/channels/components/channel-list"
import { MemberList } from "@/features/workspaces/components/member-list"
import { useWorkspace } from "@/features/workspaces/hooks/use-workspace"

export const WorkspaceShell = ({
  workspaceId,
  children,
}: {
  workspaceId: string
  children: React.ReactNode
}) => {
  const result = useWorkspace(workspaceId)

  if (result.status === "unauthenticated") {
    redirect("/")
  }

  if (result.status === "notFound") {
    notFound()
  }

  return (
    <SidebarLayout
      sidebar={<ChannelList workspace={result.data} />}
      panel={
        <SidePanel title="Members">
          {(isCollapsed) => (
            <MemberList
              members={result.data.membersPage}
              isCollapsed={isCollapsed}
            />
          )}
        </SidePanel>
      }
    >
      {children}
    </SidebarLayout>
  )
}
