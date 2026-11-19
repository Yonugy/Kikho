import { getArticle } from "./help";
import type { Block } from "./help/types";

// The open-on-click sections under the download buttons (2026-11).
//
// Most sections reuse the Help Center articles instead of repeating them,
// so the download page and the Help Center can never say two different
// things. Edit the article in content/help/articles and both update.
// The "Verify your download" section is built in DownloadPage.tsx because
// it shows the live file names and checksums.

export interface GuideSection {
  id: string;
  title: string;
  blocks: Block[];
}

// The blocks of `slug` that sit under the sub-heading `heading`, up to
// the next sub-heading. With no heading: the whole article.
function fromArticle(slug: string, heading?: string): Block[] {
  const article = getArticle(slug);
  if (!article) return [];
  if (!heading) return article.blocks;
  const start = article.blocks.findIndex((b) => b.type === "h" && b.text === heading);
  if (start === -1) return [];
  const rest = article.blocks.slice(start + 1);
  const end = rest.findIndex((b) => b.type === "h");
  return end === -1 ? rest : rest.slice(0, end);
}

export function downloadGuide(): GuideSection[] {
  return [
    {
      id: "requirements",
      title: "System requirements",
      blocks: fromArticle("faq-requirements"),
    },
    {
      id: "install-windows",
      title: "Install on Windows",
      blocks: fromArticle("install-windows"),
    },
    {
      id: "install-mac",
      title: "Install on macOS",
      blocks: fromArticle("install-mac"),
    },
    {
      id: "first-launch",
      title: "What happens on first launch",
      blocks: [
        {
          type: "list",
          items: [
            "The KeyCount window opens. On Windows this happens when the installer finishes with **Run KeyCount** ticked.",
            "An icon appears in the Windows tray or the macOS menu bar. Closing the window keeps KeyCount running there.",
            "KeyCount switches on **Start KeyCount when I sign in to this computer**, so it starts with your computer. Untick it in the window's **Settings** box if you do not want that.",
            "On macOS, KeyCount asks for Input Monitoring. Until you allow it, clicks count but keys do not.",
            "The status line under **Today** says **Starting input tracking** for a moment, then **Counting**.",
          ],
        },
      ],
    },
    {
      id: "find-icon",
      title: "Find the KeyCount icon",
      blocks: [
        ...fromArticle("window-closed-still-running", "Find the icon on Windows"),
        ...fromArticle("window-closed-still-running", "Find the icon on macOS"),
        ...fromArticle("window-closed-still-running", "Using the icon"),
      ],
    },
    {
      id: "sign-in",
      title: "Sign in",
      blocks: fromArticle("first-launch", "Sign in"),
    },
    {
      id: "check-counting",
      title: "Check it is counting",
      blocks: [
        ...fromArticle("first-launch", "Check it is counting"),
        ...fromArticle("first-launch", "See it on the dashboard"),
      ],
    },
  ];
}
