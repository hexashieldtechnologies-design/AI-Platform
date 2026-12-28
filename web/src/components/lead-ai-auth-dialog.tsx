"use client";

import * as React from "react";
import { ArrowRightIcon, MailIcon, SparklesIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api } from "@/lib/api";
import { auth } from "@/lib/auth";
import { cn } from "@/lib/utils";

export function LeadAIAuthDialog({
  open,
  onOpenChange,
  initialError = "",
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  initialError?: string;
}) {
  const [mode, setMode] = React.useState<"signup" | "login">("signup");
  const [name, setName] = React.useState("");
  const [email, setEmail] = React.useState("");
  const [password, setPassword] = React.useState("");
  const [error, setError] = React.useState(initialError);
  const [googleEnabled, setGoogleEnabled] = React.useState(false);
  const [loading, setLoading] = React.useState(false);
  const [checking, setChecking] = React.useState(false);

  React.useEffect(() => {
    if (!open) return;
    setError(initialError);
    setChecking(true);
    api
      .authStatus()
      .then((status) => setGoogleEnabled(Boolean(status.google_enabled)))
      .catch(() => setError("Sign-in is temporarily unavailable. Please try again shortly."))
      .finally(() => setChecking(false));
  }, [initialError, open]);

  async function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setError("");
    if (mode === "signup" && password.length < 8) {
      setError("Use a password with at least 8 characters.");
      return;
    }
    setLoading(true);
    try {
      const result =
        mode === "signup" ? await api.signup(email, password, name) : await api.login(email, password);
      auth.setToken(result.token);
      window.location.replace("/chat");
    } catch (err) {
      setError(err instanceof Error ? err.message : "We could not sign you in. Please try again.");
      setLoading(false);
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="lead-ai-enter max-w-md rounded-[1.6rem] border-white/10 bg-popover/90 p-0 shadow-[0_30px_100px_oklch(0.02_0_0_/_70%)] backdrop-blur-2xl sm:max-w-md">
        <div className="pointer-events-none absolute inset-x-10 top-0 h-px bg-gradient-to-r from-transparent via-primary/70 to-transparent" />
        <div className="space-y-6 p-6 sm:p-8">
          <DialogHeader className="items-center space-y-4 text-center">
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img src="/lead-ai-mark.svg" alt="Lead AI" className="size-14 rounded-2xl shadow-lg shadow-primary/20" />
            <div className="space-y-2">
              <DialogTitle className="text-2xl tracking-tight">
                {mode === "signup" ? "Create your Lead AI account" : "Welcome back"}
              </DialogTitle>
              <DialogDescription className="mx-auto max-w-sm leading-6">
                Sign in to start chatting. Your conversations stay private to your account.
              </DialogDescription>
            </div>
          </DialogHeader>

          <div className="space-y-3">
            <Button
              type="button"
              variant="outline"
              className="lead-ai-sheen h-11 w-full rounded-xl bg-white/[0.04]"
              disabled={!googleEnabled || checking || loading}
              onClick={() => window.location.assign("/api/auth/google/start")}
            >
              <span className="mr-2 inline-flex size-5 items-center justify-center rounded-full bg-white text-xs font-bold text-[#4285F4]">G</span>
              {checking ? "Checking Google sign-in…" : "Continue with Google"}
            </Button>
            {!checking && !googleEnabled && (
              <p className="text-center text-[11px] text-muted-foreground">
                Google sign-in is being set up. You can continue with email for now.
              </p>
            )}
          </div>

          <div className="flex items-center gap-3 text-[10px] font-medium tracking-[0.18em] text-muted-foreground uppercase">
            <span className="h-px flex-1 bg-border/70" />
            or use email
            <span className="h-px flex-1 bg-border/70" />
          </div>

          <form onSubmit={submit} className="space-y-4">
            {mode === "signup" && (
              <div className="space-y-1.5">
                <Label htmlFor="lead-ai-name">Name <span className="text-muted-foreground">(optional)</span></Label>
                <Input id="lead-ai-name" value={name} onChange={(event) => setName(event.target.value)} autoComplete="name" placeholder="Your name" className="h-11 rounded-xl bg-background/65" />
              </div>
            )}
            <div className="space-y-1.5">
              <Label htmlFor="lead-ai-email">Email</Label>
              <Input id="lead-ai-email" type="email" value={email} onChange={(event) => setEmail(event.target.value)} autoComplete="email" required placeholder="you@example.com" className="h-11 rounded-xl bg-background/65" />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="lead-ai-password">Password</Label>
              <Input id="lead-ai-password" type="password" value={password} onChange={(event) => setPassword(event.target.value)} autoComplete={mode === "signup" ? "new-password" : "current-password"} required minLength={mode === "signup" ? 8 : undefined} placeholder={mode === "signup" ? "At least 8 characters" : "Your password"} className="h-11 rounded-xl bg-background/65" />
            </div>
            {error && <p role="alert" className="rounded-lg border border-destructive/25 bg-destructive/10 px-3 py-2 text-sm text-destructive">{error}</p>}
            <Button type="submit" className="group h-11 w-full rounded-xl shadow-lg shadow-primary/20" disabled={loading || !email || !password}>
              {loading ? "Please wait…" : mode === "signup" ? "Create account" : "Sign in"}
              {!loading && <ArrowRightIcon className="ml-1 size-4 transition-transform group-hover:translate-x-0.5" />}
            </Button>
          </form>

          <div className="flex flex-col items-center gap-3 border-t border-white/[0.07] pt-4 text-center">
            <button
              type="button"
              className={cn("text-sm text-muted-foreground transition-colors hover:text-foreground")}
              onClick={() => {
                setMode((current) => (current === "signup" ? "login" : "signup"));
                setError("");
              }}
            >
              {mode === "signup" ? "Already have an account? Sign in" : "New to Lead AI? Create an account"}
            </button>
            <button
              type="button"
              className="inline-flex items-center gap-1 text-xs text-muted-foreground/75 transition-colors hover:text-foreground"
              onClick={() => (window.location.href = "/login")}
            >
              <MailIcon className="size-3" />
              Workspace admin sign-in
            </button>
            <p className="flex items-center gap-1 text-[10px] text-muted-foreground/65">
              <SparklesIcon className="size-3" />
              Personal chat access · your history stays yours
            </p>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}
