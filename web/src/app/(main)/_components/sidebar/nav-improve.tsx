"use client";

import { useState } from "react";
import { Loader2, Sparkles } from "lucide-react";

import { SidebarMenu, SidebarMenuButton, SidebarMenuItem } from "@/components/ui/sidebar";
import { api } from "@/lib/api";

// Operator-triggered self-improvement: posts an improvement goal to the active
// task; the planner reviews its own execution and decides the next steps itself.
export function NavImprove({ className }: { className?: string }) {
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState("");

  const run = async () => {
    if (busy) return;
    setBusy(true);
    setMsg("");
    try {
      const { tasks, active } = await api.tasks();
      if (!active || !tasks.some((t) => t.id === active)) {
        setMsg("No active task to improve");
        return;
      }
      await api.improveTask(active);
      setMsg("Improvement goal added — planner is on it");
    } catch (e) {
      setMsg(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <SidebarMenu className={className}>
      <SidebarMenuItem>
        <SidebarMenuButton onClick={run} disabled={busy} tooltip="Improve">
          {busy ? <Loader2 className="size-4 animate-spin" /> : <Sparkles className="size-4" />}
          <span>{busy ? "Improving…" : "Improve"}</span>
        </SidebarMenuButton>
        {msg ? (
          <p className="px-2 pt-1 text-xs text-muted-foreground group-data-[collapsible=icon]:hidden">{msg}</p>
        ) : null}
      </SidebarMenuItem>
    </SidebarMenu>
  );
}
