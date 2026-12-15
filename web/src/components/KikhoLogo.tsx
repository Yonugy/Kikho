// The Kikho logo: the wordmark with the amber keycap (2026-12, from his
// design, redrawn as SVG in public/kikho-logo.svg). White letters, for
// the site's dark look. public/kikho-logo-dark.svg has near-black
// letters, used by the light share card.
export default function KikhoLogo({ height = 24 }: { height?: number }) {
  return (
    <img
      src="/kikho-logo.svg"
      alt="Kikho"
      width={Math.round((height * 758) / 204)}
      height={height}
      style={{ display: "block", height, width: "auto" }}
    />
  );
}
