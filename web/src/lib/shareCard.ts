import type { AppStat, DayStat, Range, Stats } from "../api";
import { toLocalISODate } from "../utils";

// Share card (2026-12): a 1080x1920 story-size picture of your stats,
// drawn on a canvas in this browser. Nothing is uploaded: the picture
// only leaves the device if you download, copy or share it yourself.
// Plan and decisions: plans/share-cards.md in the claude.ai project.

export const CARD_WIDTH = 1080;
export const CARD_HEIGHT = 1920;

export type CardTheme = "dark" | "light";

export interface CardOptions {
  range: Range;
  theme: CardTheme;
  showCalendar: boolean;
  showLink: boolean;
  showApps: boolean;
}

export interface CardData {
  username: string;
  stats: Stats;
  // Daily totals for the last 90 days (sparse is fine, missing days are 0).
  history: DayStat[];
  // Per-app totals for the period, biggest first. Only drawn when
  // showApps is on. Comes from /v1/me/apps-breakdown as it is (see
  // web/README.md, "Share cards", for what that number does and doesn't
  // cover).
  apps?: AppStat[];
  // Host the profile link points at, e.g. "kikho.app".
  host: string;
}

// Same font as the site (index.css --font-display). A canvas doesn't use
// font-size-adjust, so the card's sizes are set for Jersey 10 as is.
const FONT = '"Jersey 10", system-ui, sans-serif';

// Card colors. Dark copies index.css (amber accent since 2026-12). The
// site itself is dark only now, but the card keeps a light look, with a
// deeper amber so the big number still reads on a light background.
const PALETTES = {
  dark: {
    bg: "#0d0d0d",
    dots: "rgba(255, 255, 255, 0.06)",
    surface: "#1a1a19",
    border: "rgba(255, 255, 255, 0.14)",
    text: "#ffffff",
    secondary: "#c3c2b7",
    muted: "#898781",
    accent: "#e8a44a",
    seq: ["#2c2c2a", "#5a3b0e", "#7b5113", "#9d6717", "#c2832b", "#e8a44a"],
  },
  light: {
    bg: "#f9f9f7",
    dots: "rgba(11, 11, 11, 0.07)",
    surface: "#fcfcfb",
    border: "rgba(11, 11, 11, 0.14)",
    text: "#0b0b0b",
    secondary: "#52514e",
    muted: "#898781",
    accent: "#b17000",
    seq: ["#e1e0d9", "#f6e2c2", "#efc88c", "#e3ab55", "#c98b2c", "#a86f12"],
  },
};
type Palette = (typeof PALETTES)["dark"];

const PAD = 90;
const INNER = CARD_WIDTH - PAD * 2;

export function periodLabel(range: Range, now = new Date()): string {
  switch (range) {
    case "today":
      return `Today, ${now.toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" })}`;
    case "week":
      return "Past 7 days";
    case "month":
      return "Past month";
    case "all":
      return "All time";
  }
}

// The Kikho logo (2026-12) drawn at the top of the card: white letters on
// the dark card, near-black letters on the light one. Loaded once.
const LOGO_RATIO = 758 / 204;
const logos: Partial<Record<CardTheme, HTMLImageElement>> = {};

function loadImage(src: string): Promise<HTMLImageElement | undefined> {
  return new Promise((resolve) => {
    const img = new Image();
    img.onload = () => resolve(img);
    img.onerror = () => resolve(undefined);
    img.src = src;
  });
}

// The site font and the logo have to be loaded before the canvas can draw
// with them.
export async function loadCardFonts(): Promise<void> {
  const [dark, light] = await Promise.all([
    loadImage("/kikho-logo.svg"),
    loadImage("/kikho-logo-dark.svg"),
    document.fonts
      ? Promise.all([document.fonts.load(`400 40px ${FONT}`), document.fonts.load(`700 40px ${FONT}`)]).catch(() => {})
      : undefined,
  ]);
  if (dark) logos.dark = dark;
  if (light) logos.light = light;
}

function font(weight: number, size: number): string {
  return `${weight} ${size}px ${FONT}`;
}

// Largest size up to `max` at which `text` fits in `width`.
function fitSize(ctx: CanvasRenderingContext2D, text: string, weight: number, max: number, width: number): number {
  let size = max;
  ctx.font = font(weight, size);
  while (size > 12 && ctx.measureText(text).width > width) {
    size -= 2;
    ctx.font = font(weight, size);
  }
  return size;
}

// `text`, cut with "..." so it fits in `width` at the current font.
function clip(ctx: CanvasRenderingContext2D, text: string, width: number): string {
  if (ctx.measureText(text).width <= width) return text;
  let t = text;
  while (t.length > 1 && ctx.measureText(t + "...").width > width) t = t.slice(0, -1);
  return t + "...";
}

function roundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath();
  ctx.moveTo(x + r, y);
  ctx.arcTo(x + w, y, x + w, y + h, r);
  ctx.arcTo(x + w, y + h, x, y + h, r);
  ctx.arcTo(x, y + h, x, y, r);
  ctx.arcTo(x, y, x + w, y, r);
  ctx.closePath();
}

function plural(n: number, word: string): string {
  return `${n.toLocaleString()} ${word}${n === 1 ? "" : "s"}`;
}

// --- sections. Each returns its height so the layout can be centred. ---

function calendarCells(history: DayStat[]) {
  const byDate = new Map(history.map((d) => [d.date, d]));
  const today = new Date();
  today.setHours(0, 0, 0, 0);
  const start = new Date(today);
  start.setDate(start.getDate() - 89);
  start.setDate(start.getDate() - start.getDay()); // back to Sunday, like the dashboard's calendar
  const cells: { value: number; clicks: number; future: boolean }[] = [];
  const cursor = new Date(start);
  // Run to the end of this week so the last column is full height.
  const end = new Date(today);
  end.setDate(end.getDate() + (6 - end.getDay()));
  while (cursor <= end) {
    const d = byDate.get(toLocalISODate(cursor));
    cells.push({ value: d?.total_keystrokes ?? 0, clicks: d?.total_clicks ?? 0, future: cursor > today });
    cursor.setDate(cursor.getDate() + 1);
  }
  return cells;
}

const CAL_GAP = 9;
const CAL_TITLE = 64;

function calendarHeight(cols: number, width: number): number {
  const cell = Math.floor((width - CAL_GAP * (cols - 1)) / cols);
  return CAL_TITLE + cell * 7 + CAL_GAP * 6;
}

function drawCalendar(ctx: CanvasRenderingContext2D, p: Palette, history: DayStat[], y: number, width: number): number {
  const cells = calendarCells(history);
  const cols = Math.ceil(cells.length / 7);
  const cell = Math.floor((width - CAL_GAP * (cols - 1)) / cols);
  const gridWidth = cell * cols + CAL_GAP * (cols - 1);
  const x0 = PAD + (INNER - gridWidth) / 2;

  ctx.fillStyle = p.muted;
  ctx.font = font(400, 32);
  ctx.textBaseline = "top";
  ctx.textAlign = "left";
  ctx.fillText("Last 90 days", x0, y);

  // Same scale as the dashboard calendar: five steps relative to your own
  // busiest day in the window.
  const max = Math.max(1, ...cells.map((c) => c.value));
  cells.forEach((c, i) => {
    const col = Math.floor(i / 7);
    const row = i % 7;
    const cx = x0 + col * (cell + CAL_GAP);
    const cy = y + CAL_TITLE + row * (cell + CAL_GAP);
    if (c.future) return;
    const step = c.value === 0 ? 0 : Math.min(5, Math.max(1, Math.ceil((c.value / max) * 5)));
    roundRect(ctx, cx, cy, cell, cell, Math.round(cell / 5));
    ctx.fillStyle = p.seq[step];
    ctx.fill();
    if (step === 0 && c.clicks > 0) {
      // A day with clicks but no keystrokes still counts for the streak.
      ctx.strokeStyle = p.seq[3];
      ctx.lineWidth = 4;
      roundRect(ctx, cx + 2, cy + 2, cell - 4, cell - 4, Math.round(cell / 5));
      ctx.stroke();
    }
  });
  return calendarHeight(cols, width);
}

const TILE_H = 170;
const TILE_GAP = 24;

function drawTiles(ctx: CanvasRenderingContext2D, p: Palette, stats: Stats, range: Range, y: number): number {
  // All time cards show the longest streak (2026-12, his choice): every
  // other number on them is all-time too, and it never drops back to 0.
  // The shorter periods keep the current streak.
  const streak =
    range === "all"
      ? { label: "Longest streak", value: plural(stats.longest_streak, "day") }
      : { label: "Current streak", value: plural(stats.current_streak, "day") };
  const tiles = [
    { label: "Clicks", value: stats.total_clicks.toLocaleString() },
    { label: "Active minutes", value: stats.active_minutes.toLocaleString() },
    streak,
  ];
  const w = (INNER - TILE_GAP * 2) / 3;
  tiles.forEach((t, i) => {
    const x = PAD + i * (w + TILE_GAP);
    roundRect(ctx, x, y, w, TILE_H, 22);
    ctx.fillStyle = p.surface;
    ctx.fill();
    ctx.strokeStyle = p.border;
    ctx.lineWidth = 2;
    ctx.stroke();

    ctx.textAlign = "left";
    ctx.textBaseline = "top";
    ctx.fillStyle = p.muted;
    ctx.font = font(400, 27);
    ctx.fillText(clip(ctx, t.label, w - 56), x + 28, y + 30);
    ctx.fillStyle = p.text;
    const size = fitSize(ctx, t.value, 700, 58, w - 56);
    ctx.font = font(700, size);
    ctx.fillText(t.value, x + 28, y + 82);
  });
  return TILE_H;
}

const APPS_TITLE = 64;

function drawApps(ctx: CanvasRenderingContext2D, p: Palette, apps: AppStat[], y: number, rowHeight: number): number {
  const top = apps.filter((a) => a.keystrokes > 0).slice(0, 3);
  ctx.textBaseline = "top";
  ctx.textAlign = "left";
  ctx.fillStyle = p.muted;
  ctx.font = font(400, 32);
  ctx.fillText("Top apps", PAD, y);
  if (top.length === 0) {
    ctx.fillStyle = p.secondary;
    ctx.font = font(400, 34);
    ctx.fillText("No app data for this period", PAD, y + APPS_TITLE);
    return APPS_TITLE + rowHeight;
  }
  const max = top[0].keystrokes;
  top.forEach((a, i) => {
    const ry = y + APPS_TITLE + i * rowHeight;
    const value = a.keystrokes.toLocaleString();
    ctx.font = font(400, 34);
    const valueWidth = ctx.measureText(value).width;
    ctx.fillStyle = p.secondary;
    ctx.textAlign = "right";
    ctx.fillText(value, PAD + INNER, ry);
    ctx.textAlign = "left";
    ctx.fillStyle = p.text;
    ctx.fillText(clip(ctx, a.app_name || "Unknown app", INNER - valueWidth - 40), PAD, ry);
    // Bar under the name, relative to the top app.
    roundRect(ctx, PAD, ry + 50, INNER, 12, 6);
    ctx.fillStyle = p.seq[0];
    ctx.fill();
    roundRect(ctx, PAD, ry + 50, Math.max(12, (INNER * a.keystrokes) / max), 12, 6);
    ctx.fillStyle = p.accent;
    ctx.fill();
  });
  return APPS_TITLE + top.length * rowHeight;
}

// Two layouts: roomy, and a tighter one used when the calendar and the
// top apps together would not fit between the header and the footer.
const LAYOUTS = [
  { gap: 84, bigMax: 210, calWidth: INNER, appRow: 96 },
  { gap: 56, bigMax: 150, calWidth: 720, appRow: 84 },
];

export function drawShareCard(canvas: HTMLCanvasElement, data: CardData, opts: CardOptions): void {
  canvas.width = CARD_WIDTH;
  canvas.height = CARD_HEIGHT;
  const ctx = canvas.getContext("2d");
  if (!ctx) return;
  const p = PALETTES[opts.theme];

  // Background with a faint dot grid, a nod to the pixel font.
  ctx.fillStyle = p.bg;
  ctx.fillRect(0, 0, CARD_WIDTH, CARD_HEIGHT);
  ctx.fillStyle = p.dots;
  for (let x = 30; x < CARD_WIDTH; x += 40) {
    for (let y = 30; y < CARD_HEIGHT; y += 40) {
      ctx.beginPath();
      ctx.arc(x, y, 2.5, 0, Math.PI * 2);
      ctx.fill();
    }
  }

  // Header: the logo (or the name, if the logo didn't load) and slogan.
  ctx.textBaseline = "top";
  ctx.textAlign = "left";
  const logo = logos[opts.theme];
  if (logo) {
    const h = 66;
    ctx.drawImage(logo, PAD, 104, h * LOGO_RATIO, h);
  } else {
    ctx.fillStyle = p.text;
    ctx.font = font(700, 64);
    ctx.fillText("Kikho", PAD, 110);
  }
  ctx.fillStyle = p.muted;
  ctx.font = font(400, 30);
  ctx.fillText("Every key counts", PAD, 190);

  // Footer: profile link (or just the site) and the privacy line.
  ctx.textAlign = "center";
  ctx.fillStyle = p.secondary;
  const link = opts.showLink ? `${data.host}/u/${data.username}` : data.host;
  const linkSize = fitSize(ctx, link, 400, 34, INNER);
  ctx.font = font(400, linkSize);
  ctx.fillText(link, CARD_WIDTH / 2, CARD_HEIGHT - 190);
  ctx.fillStyle = p.muted;
  ctx.font = font(400, 26);
  ctx.fillText("Counts your keys and clicks. Never what you type.", CARD_WIDTH / 2, CARD_HEIGHT - 130);

  // Middle block, centred between header and footer.
  const keys = data.stats.total_keystrokes.toLocaleString();
  const cols = Math.ceil(calendarCells(data.history).length / 7);
  const appsCount = Math.max(1, Math.min(3, (data.apps ?? []).filter((a) => a.keystrokes > 0).length));
  const top = 270;
  const bottom = CARD_HEIGHT - 240;
  const measure = (l: (typeof LAYOUTS)[number]) => {
    const bigSize = fitSize(ctx, keys, 700, l.bigMax, INNER);
    const sections = [70 + 70 + Math.round(bigSize * 0.95) + 26 + 44, TILE_H];
    if (opts.showCalendar) sections.push(calendarHeight(cols, l.calWidth));
    if (opts.showApps && data.apps) sections.push(APPS_TITLE + appsCount * l.appRow);
    return { bigSize, total: sections.reduce((a, b) => a + b, 0) + l.gap * (sections.length - 1) };
  };
  let layout = LAYOUTS[0];
  let m = measure(layout);
  if (m.total > bottom - top) {
    layout = LAYOUTS[1];
    m = measure(layout);
  }
  const bigSize = m.bigSize;
  let y = Math.max(top, top + (bottom - top - m.total) / 2);

  // Hero: username, period, the big keystroke number.
  ctx.textAlign = "left";
  ctx.fillStyle = p.text;
  const nameSize = fitSize(ctx, data.username, 700, 60, INNER);
  ctx.font = font(700, nameSize);
  ctx.fillText(data.username, PAD, y);
  y += 70;
  ctx.fillStyle = p.accent;
  ctx.font = font(400, 34);
  ctx.fillText(periodLabel(opts.range), PAD, y);
  y += 70;
  ctx.fillStyle = p.accent;
  ctx.font = font(700, bigSize);
  ctx.fillText(keys, PAD, y);
  y += Math.round(bigSize * 0.95) + 26;
  ctx.fillStyle = p.secondary;
  ctx.font = font(400, 40);
  ctx.fillText(data.stats.total_keystrokes === 1 ? "keystroke" : "keystrokes", PAD, y);
  y += 44 + layout.gap;

  y += drawTiles(ctx, p, data.stats, opts.range, y) + layout.gap;
  if (opts.showCalendar) y += drawCalendar(ctx, p, data.history, y, layout.calWidth) + layout.gap;
  if (opts.showApps && data.apps) drawApps(ctx, p, data.apps, y, layout.appRow);
}

export function cardFileName(username: string, range: Range): string {
  const safe = username.replace(/[^a-zA-Z0-9_-]/g, "") || "me";
  const period = range === "all" ? "all-time" : range;
  return `kikho-${safe}-${period}.png`;
}

export function canvasToBlob(canvas: HTMLCanvasElement): Promise<Blob> {
  return new Promise((resolve, reject) => {
    canvas.toBlob((b) => (b ? resolve(b) : reject(new Error("Could not make the picture."))), "image/png");
  });
}
