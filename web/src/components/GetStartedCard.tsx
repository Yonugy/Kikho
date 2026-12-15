import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { fetchDevices } from "../api";

// "Get started" card on the Today tab (2026-12). Shows while the account
// has no computer linked (Settings > Devices is empty): every new signup,
// and anyone who removed all their computers. There is no dismiss button
// on purpose: without the app nothing is counted, so the card goes away
// by itself as soon as a computer signs in. Reads the same ["devices"]
// query as Settings and the update banner. Shows nothing while loading
// or if the devices list cannot be loaded.
export default function GetStartedCard() {
  const devicesQuery = useQuery({ queryKey: ["devices"], queryFn: fetchDevices });
  if (!devicesQuery.data || devicesQuery.data.length > 0) return null;

  return (
    <section
      aria-labelledby="get-started-title"
      style={{
        background: "var(--surface-1)",
        border: "1px solid var(--accent)",
        borderRadius: 12,
        padding: "20px 22px",
        marginBottom: 28,
        display: "flex",
        flexWrap: "wrap",
        alignItems: "center",
        justifyContent: "space-between",
        gap: 18,
      }}
    >
      <div style={{ flex: "1 1 320px", minWidth: 0 }}>
        <h2 id="get-started-title" style={{ fontSize: 17, margin: "0 0 10px", color: "var(--text-primary)" }}>
          Start counting with the Kikho app
        </h2>
        <ol
          style={{
            margin: 0,
            paddingLeft: 20,
            fontSize: 14,
            lineHeight: 1.7,
            color: "var(--text-secondary)",
          }}
        >
          <li>Download Kikho for Windows or macOS.</li>
          <li>Open it and sign in with this account.</li>
          <li>Your counts appear here within a minute.</li>
        </ol>
      </div>
      <div style={{ display: "flex", flexDirection: "column", alignItems: "flex-start", gap: 8 }}>
        <Link
          to="/download"
          data-click-sound
          className="kc-button-link"
          style={{
            background: "var(--accent)",
            color: "var(--accent-ink)",
            borderRadius: 6,
            padding: "10px 18px",
            fontSize: 14,
            fontWeight: 600,
            textDecoration: "none",
          }}
        >
          Download Kikho
        </Link>
        <Link
          to="/help#cat-getting-started"
          data-click-sound
          style={{ color: "var(--text-muted)", fontSize: 13 }}
        >
          Need help installing?
        </Link>
      </div>
    </section>
  );
}
