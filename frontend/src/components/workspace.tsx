"use client";

import { useState } from "react";
import { AccountForm } from "./account-form";

export function Workspace() {
  const [token, setToken] = useState("");
  if (!token) return <AccountForm onLogin={setToken} />;

  return (
    <section className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm text-slate-600">Signed in</p>
        <button onClick={() => setToken("")}>Sign out</button>
      </div>
      <p>You are signed in.</p>
    </section>
  );
}
