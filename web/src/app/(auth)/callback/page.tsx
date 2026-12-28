"use client";

import { useEffect, useState } from "react";

import Link from "next/link";

import { Button } from "@/components/ui/button";
import { auth } from "@/lib/auth";

export default function AuthCallbackPage() {
  const [message, setMessage] = useState("Connecting your Google account…");
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    const params = new URLSearchParams(window.location.hash.slice(1));
    const token = params.get("token");
    if (token) {
      auth.setToken(token);
      window.location.replace("/chat");
      return;
    }
    if (new URLSearchParams(window.location.search).has("error")) {
      setMessage("Google sign-in could not finish. Please try again.");
      setFailed(true);
      return;
    }
    setMessage("This sign-in link has expired. Please try again from Lead AI.");
    setFailed(true);
  }, []);

  return (
    <main className="flex min-h-dvh items-center justify-center bg-background px-5 py-12">
      <section className="lead-glass lead-ai-enter w-full max-w-md rounded-3xl p-8 text-center">
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img src="/lead-ai-mark.svg" alt="Lead AI" className="mx-auto mb-5 size-14 rounded-2xl" />
        <h1 className="mb-2 text-xl font-semibold">Lead AI</h1>
        <p className="text-sm text-muted-foreground">{message}</p>
        {failed && (
          <Button asChild className="mt-6 rounded-xl">
            <Link href="/chat?auth=1&auth_error=google">Try again</Link>
          </Button>
        )}
      </section>
    </main>
  );
}
