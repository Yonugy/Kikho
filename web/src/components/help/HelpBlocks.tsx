import { Fragment, type ReactNode } from "react";
import { Link } from "react-router-dom";
import type { Block } from "../../content/help/types";

// Renders the small block format the help articles and the download
// guide are written in (see content/help/types.ts). No HTML from the
// content is ever injected: text is split into plain strings, bold,
// code and links, and each becomes a React element.

const INLINE = /(\*\*[^*]+\*\*|`[^`]+`|\[[^\]]+\]\([^)]+\))/g;

export function Inline({ text }: { text: string }) {
  const parts = text.split(INLINE).filter((p) => p !== "");
  return (
    <>
      {parts.map((part, i) => {
        if (part.startsWith("**") && part.endsWith("**")) {
          return (
            <strong key={i} style={{ color: "var(--text-primary)", fontWeight: 600 }}>
              {part.slice(2, -2)}
            </strong>
          );
        }
        if (part.startsWith("`") && part.endsWith("`")) {
          return (
            <code key={i} style={inlineCodeStyle}>
              {part.slice(1, -1)}
            </code>
          );
        }
        const link = part.match(/^\[([^\]]+)\]\(([^)]+)\)$/);
        if (link) {
          const [, label, href] = link;
          return href.startsWith("/") ? (
            <Link key={i} to={href} data-click-sound style={linkStyle}>
              {label}
            </Link>
          ) : (
            <a key={i} href={href} target="_blank" rel="noopener noreferrer" data-click-sound style={linkStyle}>
              {label}
            </a>
          );
        }
        return <Fragment key={i}>{part}</Fragment>;
      })}
    </>
  );
}

export default function HelpBlocks({ blocks }: { blocks: Block[] }) {
  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 14 }}>
      {blocks.map((b, i) => (
        <BlockView key={i} block={b} />
      ))}
    </div>
  );
}

function BlockView({ block }: { block: Block }): ReactNode {
  switch (block.type) {
    case "h":
      return (
        <h2 style={{ fontSize: 17, margin: "14px 0 0", color: "var(--text-primary)", fontWeight: 600 }}>
          <Inline text={block.text} />
        </h2>
      );
    case "p":
      return (
        <p style={paragraphStyle}>
          <Inline text={block.text} />
        </p>
      );
    case "steps":
    case "list": {
      const items = block.items.map((item, i) => (
        <li key={i} style={{ paddingLeft: 4 }}>
          <Inline text={item} />
        </li>
      ));
      const listStyle: React.CSSProperties = {
        ...paragraphStyle,
        paddingLeft: 22,
        display: "flex",
        flexDirection: "column",
        gap: 8,
      };
      return block.type === "steps" ? <ol style={listStyle}>{items}</ol> : <ul style={listStyle}>{items}</ul>;
    }
    case "note":
    case "warn":
      return (
        <div
          role="note"
          style={{
            ...paragraphStyle,
            background: "var(--surface-1)",
            border: "1px solid " + (block.type === "warn" ? "var(--accent)" : "var(--border)"),
            borderLeftWidth: 3,
            borderRadius: 8,
            padding: "12px 14px",
          }}
        >
          <Inline text={block.text} />
        </div>
      );
    case "code":
      return (
        <pre
          style={{
            margin: 0,
            background: "var(--plane)",
            border: "1px solid var(--border)",
            borderRadius: 6,
            padding: "10px 14px",
            fontSize: 13,
            color: "var(--text-primary)",
            overflowX: "auto",
            whiteSpace: "pre",
          }}
        >
          <code>{block.text}</code>
        </pre>
      );
  }
}

const paragraphStyle: React.CSSProperties = {
  margin: 0,
  fontSize: 15,
  lineHeight: 1.65,
  color: "var(--text-secondary)",
  overflowWrap: "anywhere",
};

const inlineCodeStyle: React.CSSProperties = {
  background: "var(--surface-1)",
  border: "1px solid var(--border)",
  borderRadius: 4,
  padding: "1px 5px",
  fontSize: "0.9em",
  color: "var(--text-primary)",
  overflowWrap: "anywhere",
};

const linkStyle: React.CSSProperties = {
  color: "var(--accent)",
  textDecoration: "underline",
  textUnderlineOffset: 2,
};
