"use client";

import { useEffect } from "react";

/** Static export cannot use server redirect(); client bounce for / */
export default function Home() {
  useEffect(() => {
    window.location.replace("/chat");
  }, []);
  return (
    <main style={{ fontFamily: "system-ui", padding: 24 }}>
      <p>Opening Lead AI…</p>
      <p>
        <a href="/chat">Open chat</a> · <a href="/login">Sign in</a>
      </p>
    </main>
  );
}
