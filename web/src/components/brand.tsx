/* Rellia mark: two coordinated paths joined by a bright, durable center. */
import type { SVGProps } from "react";

export function RelliaMark({
  size = 24,
  ...rest
}: SVGProps<SVGSVGElement> & { size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 32 32"
      fill="none"
      aria-hidden="true"
      {...rest}
    >
      <path
        d="M6.5 10.5h5l4.5 5 4.5 5h5M25.5 10.5h-5L16 15.5l-4.5 5h-5"
        stroke="var(--primary, #67c352)"
        strokeWidth="2.35"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <circle cx="6.5" cy="10.5" r="2" fill="var(--lime-bright, #aee762)" />
      <circle cx="25.5" cy="20.5" r="2" fill="var(--lime-bright, #aee762)" />
      <circle cx="16" cy="15.5" r="2.4" fill="var(--lime-bright, #aee762)" />
    </svg>
  );
}
