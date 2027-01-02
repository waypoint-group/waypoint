import { CrownIcon, UserRound } from "lucide-react"

import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { ScrollArea } from "@/components/ui/scroll-area"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import type { WorkspaceMemberType } from "@/lib/schemas/workspace"
import { cn } from "@/lib/utils"

const MemberAvatar = ({ children }: { children?: React.ReactNode }) => (
  <Avatar>
    {/* Users don't have profile images yet, so the fallback is always shown. */}
    <AvatarFallback>
      <UserRound className="size-5" strokeWidth={1.5} />
    </AvatarFallback>

    {children}
  </Avatar>
)

const OwnerCrown = ({ className }: { className?: string }) => (
  <CrownIcon
    role="img"
    aria-label="Workspace owner"
    className={cn("size-4 shrink-0 text-amber-500", className)}
  />
)

const MemberRow = ({ member }: { member: WorkspaceMemberType }) => (
  <li className="flex items-center gap-2 rounded-md px-2 py-1.5">
    <MemberAvatar />

    <div className="flex min-w-0 flex-1 flex-col">
      <span className="truncate text-sm font-medium">{member.displayName}</span>
      <span className="truncate text-xs text-muted-foreground">
        @{member.username}
      </span>
    </div>

    {member.role === "owner" && <OwnerCrown />}
  </li>
)

const CollapsedMemberRow = ({ member }: { member: WorkspaceMemberType }) => (
  <Tooltip>
    <TooltipTrigger render={<li className="flex justify-center py-1.5" />}>
      <MemberAvatar>
        {member.role === "owner" && (
          <span className="absolute -top-1 -right-1 z-10 rounded-full bg-background p-0.5">
            <OwnerCrown className="size-3" />
          </span>
        )}
      </MemberAvatar>

      <span className="sr-only">{member.displayName}</span>
    </TooltipTrigger>

    <TooltipContent side="left">{member.displayName}</TooltipContent>
  </Tooltip>
)

// TODO: Virtualize and fetch further pages from /workspaces/{workspace_id}/users; only the first one is shown for now.
export const MemberList = ({
  members,
  isCollapsed,
}: {
  members: WorkspaceMemberType[]
  isCollapsed: boolean
}) => {
  const Row = isCollapsed ? CollapsedMemberRow : MemberRow

  return (
    <ScrollArea className="h-full">
      <ul className={cn("flex flex-col gap-0.5", isCollapsed ? "py-2" : "p-2")}>
        {members.map((member) => (
          <Row key={member.userId} member={member} />
        ))}
      </ul>
    </ScrollArea>
  )
}
