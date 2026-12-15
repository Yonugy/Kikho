import { useRef, useState } from "react";
import KeyboardHeatmap from "../KeyboardHeatmap";

// "Try it" on the Features page (2026-12). Counts typing in a box the way
// the Kikho app counts it (tauri/src-tauri/src/tracker.rs: a backspace is
// a keystroke too) and lights up the keyboard. Everything stays in this
// page: nothing is stored or sent, and the letters typed are never kept
// (the box is emptied after every key). Trimmed the same day after his
// feedback: no backspace counter (the dashboard never shows backspaces),
// no upload record box (too technical), no per-key list (hovering a key
// already shows its count). Plan in plans/features-page.md in the
// claude.ai project.

// KeyboardEvent.code (the physical key) to the key names the app records,
// which are also the names KeyboardHeatmap draws.
const CODE_NAMES: Record<string, string> = {
  Backquote: "`", Minus: "-", Equal: "=", BracketLeft: "[", BracketRight: "]", Backslash: "\\",
  Semicolon: ";", Quote: "'", Comma: ",", Period: ".", Slash: "/",
  Space: "space", Enter: "enter", NumpadEnter: "enter", Backspace: "backspace", Tab: "tab", CapsLock: "caps_lock",
  ShiftLeft: "shift", ShiftRight: "shift_r", ControlLeft: "ctrl", ControlRight: "ctrl_r",
  AltLeft: "alt", AltRight: "alt_r", MetaLeft: "cmd", MetaRight: "cmd_r",
};

function nameFromCode(code: string): string | null {
  if (/^Key[A-Z]$/.test(code)) return code.slice(3).toLowerCase();
  if (/^Digit[0-9]$/.test(code)) return code.slice(5);
  return CODE_NAMES[code] ?? null;
}

// Phones often send no physical key, only the character.
function nameFromKey(key: string): string | null {
  if (key === "Backspace") return "backspace";
  if (key === "Enter") return "enter";
  if (key === " ") return "space";
  if (key.length === 1) return key.toLowerCase();
  return null;
}

export default function TypingDemo() {
  const [totals, setTotals] = useState({ keystrokes: 0, clicks: 0 });
  const [keys, setKeys] = useState<Record<string, number>>({});
  const countedByKeydown = useRef(false);

  // A backspace counts as a keystroke, the same as in the app.
  function countKey(name: string) {
    setTotals((t) => ({ ...t, keystrokes: t.keystrokes + 1 }));
    setKeys((k) => ({ ...k, [name]: (k[name] ?? 0) + 1 }));
  }

  function onKeyDown(e: React.KeyboardEvent<HTMLInputElement>) {
    if (e.key === "Tab") e.preventDefault(); // count it instead of leaving the box
    const name = nameFromCode(e.code) ?? (e.key === "Unidentified" || e.key === "Process" ? null : nameFromKey(e.key));
    countedByKeydown.current = name !== null;
    if (name) countKey(name);
  }

  // Phones that send no usable key on keydown still send the text here.
  function onInput(e: React.FormEvent<HTMLInputElement>) {
    const native = e.nativeEvent as InputEvent;
    if (!countedByKeydown.current) {
      if (native.inputType === "deleteContentBackward") countKey("backspace");
      else if (native.data) for (const ch of native.data) countKey(nameFromKey(ch) ?? ch);
    }
    countedByKeydown.current = false;
    e.currentTarget.value = ""; // the letters are never kept
  }

  function reset() {
    setTotals({ keystrokes: 0, clicks: 0 });
    setKeys({});
  }

  const keyList = Object.entries(keys).map(([key, count]) => ({ key, count }));

  return (
    <section style={{ ...card, display: "flex", flexDirection: "column", gap: 18, marginBottom: 40 }}>
      <div>
        <h2 style={{ fontSize: 18, margin: "0 0 6px", color: "var(--text-primary)" }}>Try it</h2>
        <p style={{ margin: 0, fontSize: 14, color: "var(--text-secondary)", lineHeight: 1.55 }}>
          Type in the box and click around this panel. It counts the way the Kikho app does. What you type is never
          kept or shown, and nothing on this page is sent anywhere.
        </p>
      </div>

      <div
        onClick={() => setTotals((t) => ({ ...t, clicks: t.clicks + 1 }))}
        style={{ display: "flex", flexDirection: "column", gap: 14 }}
      >
        <input
          aria-label="Type here to try the counter"
          placeholder="Type here..."
          autoComplete="off"
          autoCorrect="off"
          autoCapitalize="off"
          spellCheck={false}
          onKeyDown={onKeyDown}
          onInput={onInput}
          style={{
            width: "100%",
            boxSizing: "border-box",
            padding: "14px 16px",
            fontSize: 16,
            borderRadius: 8,
            border: "1px solid var(--border-strong)",
            background: "var(--plane)",
            color: "var(--text-primary)",
            caretColor: "var(--accent)",
          }}
        />

        <div style={{ display: "flex", gap: 10, flexWrap: "wrap", alignItems: "stretch" }}>
          <Count label="Keystrokes" value={totals.keystrokes} accent />
          <Count label="Clicks" value={totals.clicks} />
          <button
            onClick={(e) => {
              e.stopPropagation();
              reset();
            }}
            style={{
              background: "none",
              border: "1px solid var(--border)",
              borderRadius: 6,
              padding: "6px 14px",
              color: "var(--text-secondary)",
              fontSize: 13,
              cursor: "pointer",
              alignSelf: "center",
            }}
          >
            Reset
          </button>
        </div>

        <KeyboardHeatmap keys={keyList} minWidth={0} />
        <p style={{ margin: 0, fontSize: 12, color: "var(--text-muted)", lineHeight: 1.5 }}>
          Hover a key to see its count. The real app keeps these per-key counts on your computer only and never uploads
          them.
        </p>
      </div>
    </section>
  );
}

function Count({ label, value, accent }: { label: string; value: number; accent?: boolean }) {
  return (
    <div style={{ ...box, padding: "10px 14px", minWidth: 110, flex: "1 1 110px" }}>
      <div style={{ fontSize: 12, color: "var(--text-muted)", marginBottom: 4 }}>{label}</div>
      <div style={{ fontSize: 26, fontWeight: 600, color: accent ? "var(--accent)" : "var(--text-primary)" }}>
        {value.toLocaleString()}
      </div>
    </div>
  );
}

const card: React.CSSProperties = {
  background: "var(--surface-1)",
  border: "2px solid var(--border-strong)",
  borderRadius: 12,
  padding: "20px 22px",
};

const box: React.CSSProperties = {
  background: "var(--surface-1)",
  border: "1px solid var(--border)",
  borderRadius: 8,
  padding: "14px 16px",
  display: "flex",
  flexDirection: "column",
  gap: 10,
  minWidth: 0,
};
