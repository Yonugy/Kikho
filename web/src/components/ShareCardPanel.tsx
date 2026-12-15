import { useEffect, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { fetchAppsBreakdown, fetchHistory, fetchSettings, fetchStats, type Range } from "../api";
import RangeTabs from "./RangeTabs";
import {
  CARD_HEIGHT,
  CARD_WIDTH,
  canvasToBlob,
  cardFileName,
  drawShareCard,
  loadCardFonts,
  type CardTheme,
} from "../lib/shareCard";

// Share card panel (2026-12), opened from the Profile tab. A live preview
// of the picture (lib/shareCard.ts draws it), the options, and Download /
// Copy image / Share. Everything happens in this browser.

const HISTORY_DAYS = 90; // same query key as the Profile tab's calendar

// Copy needs the async clipboard with images, Share needs Web Share with
// files. Both are checked once, and their buttons hidden when missing.
const canCopyImage = typeof window !== "undefined" && typeof ClipboardItem !== "undefined" && !!navigator.clipboard?.write;
const canShareFiles = (() => {
  try {
    return !!navigator.canShare?.({ files: [new File([""], "card.png", { type: "image/png" })] });
  } catch {
    return false;
  }
})();

export default function ShareCardPanel({ onClose }: { onClose: () => void }) {
  // Starting setup agreed 2026-12-06: All time, dark.
  const [range, setRange] = useState<Range>("all");
  const [theme, setTheme] = useState<CardTheme>("dark");
  const [showCalendar, setShowCalendar] = useState(true);
  const [showLink, setShowLink] = useState(true);
  const [showApps, setShowApps] = useState(false);
  const [fontsReady, setFontsReady] = useState(false);
  const [note, setNote] = useState<{ ok: boolean; text: string } | null>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);

  const settingsQuery = useQuery({ queryKey: ["settings"], queryFn: fetchSettings });
  const statsQuery = useQuery({ queryKey: ["stats", range], queryFn: () => fetchStats(range) });
  const historyQuery = useQuery({ queryKey: ["history", HISTORY_DAYS], queryFn: () => fetchHistory(HISTORY_DAYS) });
  const appsQuery = useQuery({
    queryKey: ["apps-breakdown", range],
    queryFn: () => fetchAppsBreakdown(range),
    enabled: showApps,
  });

  useEffect(() => {
    loadCardFonts().then(() => setFontsReady(true));
  }, []);

  // Escape closes, and the page behind doesn't scroll while open.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && onClose();
    window.addEventListener("keydown", onKey);
    const overflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      window.removeEventListener("keydown", onKey);
      document.body.style.overflow = overflow;
    };
  }, [onClose]);

  const settings = settingsQuery.data;
  const stats = statsQuery.data;
  const history = historyQuery.data;
  const apps = showApps ? appsQuery.data : undefined;
  const appsPending = showApps && !appsQuery.data && !appsQuery.isError;
  const ready = fontsReady && !!settings && !!stats && !!history && !appsPending;

  useEffect(() => {
    if (!ready || !canvasRef.current || !settings || !stats || !history) return;
    drawShareCard(
      canvasRef.current,
      { username: settings.username, stats, history, apps, host: window.location.host },
      { range, theme, showCalendar, showLink, showApps: showApps && !!apps },
    );
  }, [ready, settings, stats, history, apps, range, theme, showCalendar, showLink, showApps]);

  const failed = settingsQuery.isError || statsQuery.isError || historyQuery.isError;
  const fileName = cardFileName(settings?.username ?? "me", range);

  function flash(ok: boolean, text: string) {
    setNote({ ok, text });
    setTimeout(() => setNote(null), 2500);
  }

  async function download() {
    if (!canvasRef.current) return;
    try {
      const url = URL.createObjectURL(await canvasToBlob(canvasRef.current));
      const a = document.createElement("a");
      a.href = url;
      a.download = fileName;
      a.click();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch {
      flash(false, "Couldn't make the picture. Try again.");
    }
  }

  function copy() {
    if (!canvasRef.current) return;
    // The blob is handed over as a promise so Safari still counts this
    // as part of the click.
    const item = new ClipboardItem({ "image/png": canvasToBlob(canvasRef.current) });
    navigator.clipboard.write([item]).then(
      () => flash(true, "Copied. Paste it anywhere."),
      () => flash(false, "Couldn't copy here. Use Download instead."),
    );
  }

  async function share() {
    if (!canvasRef.current) return;
    try {
      const file = new File([await canvasToBlob(canvasRef.current)], fileName, { type: "image/png" });
      await navigator.share({ files: [file], title: "My Kikho stats" });
    } catch (err) {
      if (err instanceof DOMException && err.name === "AbortError") return; // closed the share sheet
      flash(false, "Couldn't share. Use Download instead.");
    }
  }

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Share card"
      onClick={onClose}
      style={{
        position: "fixed",
        inset: 0,
        background: "rgba(0, 0, 0, 0.6)",
        zIndex: 1000,
        display: "flex",
        alignItems: "flex-start",
        justifyContent: "center",
        overflowY: "auto",
        padding: "32px 16px",
      }}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        style={{
          background: "var(--plane)",
          border: "1px solid var(--border-strong)",
          borderRadius: 12,
          padding: 24,
          width: "100%",
          maxWidth: 860,
          display: "flex",
          flexDirection: "column",
          gap: 18,
        }}
      >
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", gap: 12 }}>
          <h2 style={{ fontSize: 18, margin: 0, color: "var(--text-primary)" }}>Share card</h2>
          <button onClick={onClose} aria-label="Close" autoFocus style={quietButton}>
            Close
          </button>
        </div>

        <div style={{ display: "flex", gap: 24, flexWrap: "wrap", alignItems: "flex-start" }}>
          {/* Preview: the real 1080x1920 canvas, shown smaller. */}
          <div
            style={{
              flex: "0 0 auto",
              width: "min(320px, 100%)",
              aspectRatio: `${CARD_WIDTH} / ${CARD_HEIGHT}`,
              margin: "0 auto",
              borderRadius: 10,
              overflow: "hidden",
              border: "1px solid var(--border)",
              background: "var(--surface-1)",
              position: "relative",
            }}
          >
            <canvas
              ref={canvasRef}
              width={CARD_WIDTH}
              height={CARD_HEIGHT}
              aria-label="Preview of your share card"
              style={{ width: "100%", height: "100%", display: ready ? "block" : "none" }}
            />
            {!ready && (
              <div style={{ position: "absolute", inset: 0, display: "flex", alignItems: "center", justifyContent: "center", color: failed ? "#e34948" : "var(--text-muted)", fontSize: 13, padding: 16, textAlign: "center" }}>
                {failed ? "Couldn't load your stats." : "Loading..."}
              </div>
            )}
          </div>

          <div style={{ flex: "1 1 300px", display: "flex", flexDirection: "column", gap: 18, minWidth: 0 }}>
            <Field label="Period">
              <div style={{ display: "flex", flexWrap: "wrap" }}>
                <RangeTabs value={range} onChange={setRange} />
              </div>
            </Field>

            <Field label="Look">
              <div style={{ display: "flex", gap: 6 }}>
                {(["dark", "light"] as const).map((t) => (
                  <button key={t} onClick={() => setTheme(t)} style={t === theme ? activeChip : chip}>
                    {t === "dark" ? "Dark" : "Light"}
                  </button>
                ))}
              </div>
            </Field>

            <Field label="Show">
              <Check label="Activity calendar (last 90 days)" checked={showCalendar} onChange={setShowCalendar} />
              <Check label="Profile link" checked={showLink} onChange={setShowLink} />
              <Check label="Top 3 apps" checked={showApps} onChange={setShowApps} />
              {showApps && appsQuery.isError && (
                <div style={{ fontSize: 12, color: "#e34948" }}>Couldn't load your apps.</div>
              )}
            </Field>

            <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
              <button onClick={download} disabled={!ready} style={primaryButton(ready)}>
                Download
              </button>
              {canCopyImage && (
                <button onClick={copy} disabled={!ready} style={quietButton}>
                  Copy image
                </button>
              )}
              {canShareFiles && (
                <button onClick={share} disabled={!ready} style={quietButton}>
                  Share
                </button>
              )}
            </div>
            {note && <div style={{ fontSize: 13, color: note.ok ? "var(--success)" : "#e34948" }}>{note.text}</div>}

            <p style={{ margin: 0, fontSize: 12, color: "var(--text-muted)", lineHeight: 1.5 }}>
              The picture is made on this device. Nothing is uploaded unless you share it yourself.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
      <div style={{ fontSize: 13, color: "var(--text-secondary)", fontWeight: 600 }}>{label}</div>
      {children}
    </div>
  );
}

function Check({ label, checked, onChange }: { label: string; checked: boolean; onChange: (v: boolean) => void }) {
  return (
    <label style={{ display: "flex", alignItems: "center", gap: 8, fontSize: 13, color: "var(--text-primary)", cursor: "pointer" }}>
      <input type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} />
      {label}
    </label>
  );
}

const chip: React.CSSProperties = {
  background: "var(--surface-1)",
  color: "var(--text-secondary)",
  border: "1px solid var(--border)",
  borderRadius: 6,
  padding: "6px 12px",
  fontSize: 13,
  cursor: "pointer",
};
const activeChip: React.CSSProperties = { ...chip, background: "var(--accent)", color: "var(--accent-ink)", border: "1px solid var(--accent)" };

const quietButton: React.CSSProperties = {
  background: "none",
  border: "1px solid var(--border)",
  borderRadius: 6,
  padding: "8px 14px",
  color: "var(--text-secondary)",
  fontSize: 13,
  cursor: "pointer",
};

function primaryButton(enabled: boolean): React.CSSProperties {
  return {
    background: "var(--accent)",
    border: "1px solid var(--accent)",
    borderRadius: 6,
    padding: "8px 16px",
    color: "var(--accent-ink)",
    fontSize: 13,
    fontWeight: 600,
    cursor: enabled ? "pointer" : "not-allowed",
    opacity: enabled ? 1 : 0.6,
  };
}
