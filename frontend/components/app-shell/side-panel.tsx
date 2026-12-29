"use client"

import { PanelRightCloseIcon, PanelRightOpenIcon } from "lucide-react"

import { Button } from "@/components/ui/button"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { usePreference } from "@/lib/preferences/context"
import { cn } from "@/lib/utils"

export const SidePanel = ({
  title,
  children,
}: {
  title: string
  // Rendered while collapsed too, so the content can adapt to the narrow width instead of disappearing.
  children: (isCollapsed: boolean) => React.ReactNode
}) => {
  const [isOpen = true, setIsOpen] = usePreference("isSidePanelOpen")
  const toggleLabel = `${isOpen ? "Collapse" : "Expand"} ${title.toLowerCase()}`

  return (
    <aside
      aria-label={title}
      className={cn(
        "flex h-full shrink-0 flex-col border-l",
        isOpen ? "w-60" : "w-16"
      )}
    >
      <div
        className={cn(
          "flex h-14 shrink-0 items-center border-b",
          isOpen ? "justify-between gap-2 pr-2 pl-4" : "justify-center"
        )}
      >
        {isOpen && <h2 className="truncate text-sm font-semibold">{title}</h2>}

        <Tooltip>
          <TooltipTrigger
            render={
              <Button
                variant="ghost"
                size="icon-sm"
                aria-label={toggleLabel}
                onClick={() => setIsOpen(!isOpen)}
              />
            }
          >
            {isOpen ? (
              <PanelRightCloseIcon className="size-5" />
            ) : (
              <PanelRightOpenIcon className="size-5" />
            )}
          </TooltipTrigger>

          <TooltipContent side="left">{toggleLabel}</TooltipContent>
        </Tooltip>
      </div>

      <div className="min-h-0 flex-1">{children(!isOpen)}</div>
    </aside>
  )
}
