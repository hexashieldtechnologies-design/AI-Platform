"use client";

import Link from "next/link";

import { useShallow } from "zustand/react/shallow";

import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from "@/components/ui/sidebar";
import { APP_CONFIG } from "@/config/app-config";
import { useCurrentUser } from "@/hooks/use-current-user";
import { sidebarItems } from "@/navigation/sidebar/sidebar-items";
import { usePreferencesStore } from "@/stores/preferences/preferences-provider";

import { NavMain } from "./nav-main";
import { NavImprove } from "./nav-improve";
import { NavUser } from "./nav-user";

export function AppSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {
  const currentUser = useCurrentUser();
  const { sidebarVariant, sidebarCollapsible, isSynced } = usePreferencesStore(
    useShallow((s) => ({
      sidebarVariant: s.sidebarVariant,
      sidebarCollapsible: s.sidebarCollapsible,
      isSynced: s.isSynced,
    })),
  );

  const variant = isSynced ? sidebarVariant : props.variant;
  const collapsible = isSynced ? sidebarCollapsible : props.collapsible;
  const visibleItems =
    currentUser.role === "admin"
      ? sidebarItems
      : [{ id: 1, label: "Workspace", items: sidebarItems[0].items.filter((item) => item.id === "chat") }];

  return (
    <Sidebar {...props} variant={variant} collapsible={collapsible}>
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            {/* size=lg → collapsed icon mode uses p-0 so the logo is not squashed inside size-8+padding */}
            <SidebarMenuButton asChild size="lg" className="data-[slot=sidebar-menu-button]:gap-2">
              <Link prefetch={false} href="/chat" className="justify-start">
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img
                  src="/lead-ai-mark.svg"
                  alt={APP_CONFIG.name}
                  width={32}
                  height={32}
                  className="size-8 max-h-8 max-w-8 min-h-8 min-w-8 shrink-0 rounded-full object-cover"
                />
                <span className="truncate font-semibold text-base tracking-tight group-data-[collapsible=icon]:hidden">
                  {APP_CONFIG.name}
                </span>
              </Link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        <NavMain items={visibleItems} />
        <NavImprove className="mt-auto" />
        {/* <NavDocuments items={data.documents} /> */}
        {/* <NavSecondary items={data.navSecondary} className="mt-auto" /> */}
      </SidebarContent>
      <SidebarFooter>
        <NavUser user={currentUser} />
      </SidebarFooter>
    </Sidebar>
  );
}
