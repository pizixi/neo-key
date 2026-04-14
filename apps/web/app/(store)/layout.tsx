import React from "react"
import { StoreShell } from "./store-shell"

export default function StoreLayout({ children }: { children: React.ReactNode }) {
  return (
    <StoreShell siteName="">
      {children}
    </StoreShell>
  )
}
