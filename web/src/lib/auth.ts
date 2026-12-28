const TOKEN_KEY = "artex_token";
const COOKIE_MAX_AGE = 7 * 24 * 60 * 60; // 7 days (seconds)

export interface CurrentUser {
  id: string;
  name: string;
  username: string;
  email: string;
  avatar: string;
  role: string;
}

const GUEST: CurrentUser = {
  id: "guest",
  name: "Guest",
  username: "guest",
  email: "Sign in to save chats",
  avatar: "/lead-ai-mark.svg",
  role: "guest",
};

export const auth = {
  getToken(): string | null {
    if (typeof window === "undefined") return null;
    // Mock demo: no real login; return a fake token so the route guard allows going straight into the main UI.
    return localStorage.getItem(TOKEN_KEY) ?? (process.env.NEXT_PUBLIC_MOCK === "1" ? "mock-demo" : null);
  },

  setToken(token: string): void {
    localStorage.setItem(TOKEN_KEY, token);
    // Also write a cookie for the Next.js middleware to read server-side
    document.cookie = `${TOKEN_KEY}=${encodeURIComponent(token)}; path=/; max-age=${COOKIE_MAX_AGE}; SameSite=Lax`;
  },

  clearToken(): void {
    localStorage.removeItem(TOKEN_KEY);
    document.cookie = `${TOKEN_KEY}=; path=/; max-age=0`;
  },

  // Parse the current user from the JWT payload's sub field; display only, no signature verification.
  getCurrentUser(): CurrentUser | null {
    const token = this.getToken();
    if (!token) return null;
    if (token === "mock-demo") {
      return {
        id: "ARTEX",
        name: "Lead AI Admin",
        username: "ARTEX",
        email: "Workspace admin",
        avatar: "/lead-ai-mark.svg",
        role: "admin",
      };
    }
    try {
      const parts = token.split(".");
      if (parts.length !== 3) return null;
      // base64url → UTF-8 JSON (names may contain non-ASCII characters).
      const encoded = parts[1].replace(/-/g, "+").replace(/_/g, "/");
      const binary = atob(encoded.padEnd(Math.ceil(encoded.length / 4) * 4, "="));
      const payload = JSON.parse(new TextDecoder().decode(Uint8Array.from(binary, (char) => char.charCodeAt(0))));
      const username: string = payload.sub ?? "ARTEX";
      const role: string = payload.role ?? (username.toLowerCase() === "artex" ? "admin" : "member");
      return {
        id: username,
        name: payload.name || (role === "admin" ? "Lead AI Admin" : username),
        username,
        email: payload.email || (role === "admin" ? "Workspace admin" : ""),
        avatar: payload.avatar || "/lead-ai-mark.svg",
        role,
      };
    } catch {
      return null;
    }
  },

  guest(): CurrentUser {
    return GUEST;
  },
};
