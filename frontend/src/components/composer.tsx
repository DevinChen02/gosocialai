"use client";

import { useState, type SubmitEvent } from "react";
import { ApiError, createPost } from "@/lib/api";

export function Composer({ // Composer is a component, there are helper functions inside
  token,
  onPublished,
  onExpired,
}: {
  token: string;
  onPublished: () => void;
  onExpired: () => void;
}) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  async function publish(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const data = new FormData(form);
    const message = String(data.get("message")).trim(); // check input data later, for security reason
    const file = data.get("media"); // check input data later
    setError("");
    setNotice("");
    if (
      !message ||
      !(file instanceof File) ||
      !file.size ||
      file.size > 10 * 1024 * 1024 ||
      !/\.(jpe?g|png|gif|mp4|mov)$/i.test(file.name)
    ) {
      // 10MB cap
      setError("Add a caption and a JPG, PNG, GIF, MP4 or MOV up to 10MB");
      return;
    }
    setBusy(true);
    try {
      await createPost(token, message, file);
      form.reset();
      setNotice("published! search again if indexing is still in progress.");
      onPublished();
    } catch (cause) {
      if (cause instanceof ApiError && cause.status == 401) onExpired();
      else
        setError(cause instanceof Error ? cause.message : "could not publish");
    } finally {
      setBusy(false);
    }
  }

  return (
    <form onSubmit={publish}>
      <h2 className="text-xl font-semibold">Create a post</h2>
      <label>
        Caption <textarea name="message" required maxLength={500} />
      </label>
      <label>
        Media
        <input
          name="media"
          type="file"
          accept=".jpg,.jepg,.png,.gif,.mp4,.mov"
          required
        />
      </label>
      {error && <p role="alert">{error}</p>}
      {notice && <p role="status">{notice}</p>}
      <button disabled={busy}>{busy ? "Publishing..." : "Publish"}</button>
    </form>
  );
}
