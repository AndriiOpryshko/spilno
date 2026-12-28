import * as React from "react"
import { Label as LabelPrimitive } from "radix-ui"
import { cn } from "cn"

import { uk } from "@/i18n/uk"

// `required` puts an asterisk beside the label, not in it: the control's name stays the label's text, and the
// control says it itself with aria-required.
function Label({ className, required, ...props }: React.ComponentProps<typeof LabelPrimitive.Root> & { required?: boolean }) {
  const label = (
    <LabelPrimitive.Root
      data-slot="label"
      className={cn("text-sm leading-none font-medium select-none", className)}
      {...props}
    />
  )
  if (!required) return label
  return (
    <span className="flex gap-0.5">
      {label}
      <RequiredMark />
    </span>
  )
}

// The asterisk alone, for a required group whose name is a legend.
function RequiredMark() {
  return (
    <span aria-hidden className="text-sm leading-none text-destructive">
      *
    </span>
  )
}

// The key to the asterisk, for a form that shows one.
function RequiredNote() {
  return <p className="text-xs text-muted-foreground">{uk.requiredNote}</p>
}

export { Label, RequiredMark, RequiredNote }
