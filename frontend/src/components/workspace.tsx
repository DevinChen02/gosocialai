"use client";

import { useState, useCallback } from "react";
import { AccountForm } from "./account-form";
import { Feed } from "./feed";

export function Workspace() {
  const [token, setToken] = useState("");
  const signOut = useCallback(() => setToken(""), []);
  if (!token) return <AccountForm onLogin={setToken} />;

  return (
    <section className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm text-slate-600">Signed in</p>
        <button onClick={signOut}>Sign out</button>
      </div>
      <Feed token={token} onExpired={signOut} />
    </section>
  );
}
