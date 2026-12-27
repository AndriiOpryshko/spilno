import { Info } from "lucide-react"
import { Tooltip as TooltipPrimitive } from "radix-ui"
import * as React from "react"

import { uk } from "@/i18n/uk"

// The one way to show a hint: an (i) whose text opens on hover, focus and tap. The same text is always there for a
// screen reader; pass its `id` to the aria-describedby of the control it explains.
function InfoHint({ id, children }: { id?: string; children: string }) {
  const ownId = React.useId()
  const [open, setOpen] = React.useState(false)
  return (
    <span className="inline-flex">
      <TooltipPrimitive.Provider delayDuration={0}>
        <TooltipPrimitive.Root open={open} onOpenChange={setOpen}>
          <TooltipPrimitive.Trigger asChild>
            <button
              type="button"
              data-slot="info-hint"
              aria-label={uk.hint}
              // A tap gives no hover; by default Radix closes the tooltip on click.
              onClick={(e) => {
                e.preventDefault()
                setOpen(true)
              }}
              className="inline-flex size-6 items-center justify-center rounded-full text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
            >
              <Info className="size-4" aria-hidden />
            </button>
          </TooltipPrimitive.Trigger>
          <TooltipPrimitive.Portal>
            <TooltipPrimitive.Content
              sideOffset={4}
              collisionPadding={8}
              className="z-50 max-w-xs rounded-md bg-foreground px-3 py-2 text-[13px] leading-[18px] text-background shadow-md"
            >
              {children}
            </TooltipPrimitive.Content>
          </TooltipPrimitive.Portal>
        </TooltipPrimitive.Root>
      </TooltipPrimitive.Provider>
      <span id={id ?? ownId} className="sr-only">
        {children}
      </span>
    </span>
  )
}

export { InfoHint }
