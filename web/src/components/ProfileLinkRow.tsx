import { useEffect, useRef, useState } from "react";

// Your profile link with a Copy button (2026-12). Used on the Profile,
// Friends and Settings tabs.
export function profileUrl(username: string): string {
  return `${window.location.origin}/u/${encodeURIComponent(username)}`;
}

export default function ProfileLinkRow({ username }: { username: string }) {
  const url = profileUrl(username);
  const [copied, setCopied] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  function copy() {
    navigator.clipboard?.writeText(url).then(
      () => {
        setCopied(true);
        clearTimeout(timer.current);
        timer.current = setTimeout(() => setCopied(false), 1500);
      },
      () => {},
    );
  }

  return (
    <div
      style={{
        display: "flex",
        alignItems: "center",
        gap: 8,
        background: "var(--plane)",
        border: "1px solid var(--border)",
        borderRadius: 6,
        padding: "8px 12px",
        minWidth: 0,
      }}
    >
      <code
        style={{
          fontSize: 13,
          color: "var(--text-secondary)",
          flex: 1,
          overflow: "hidden",
          textOverflow: "ellipsis",
          whiteSpace: "nowrap",
        }}
      >
        {url}
      </code>
      <button
        onClick={copy}
        style={{
          background: "none",
          border: "1px solid var(--border)",
          borderRadius: 6,
          padding: "4px 10px",
          color: copied ? "var(--success)" : "var(--text-secondary)",
          fontSize: 12,
          cursor: "pointer",
          flexShrink: 0,
        }}
      >
        {copied ? "Copied" : "Copy"}
      </button>
    </div>
  );
}
