"use client";

import { useEffect, useState } from "react";

import { auth, type CurrentUser } from "@/lib/auth";

const FALLBACK: CurrentUser = {
  id: "guest",
  name: "Guest",
  username: "guest",
  email: "Sign in to save chats",
  avatar: "/lead-ai-mark.svg",
  role: "guest",
};

export function useCurrentUser(): CurrentUser {
  const [user, setUser] = useState<CurrentUser>(FALLBACK);

  useEffect(() => {
    const u = auth.getCurrentUser();
    setUser(u ?? auth.guest());
  }, []);

  return user;
}
