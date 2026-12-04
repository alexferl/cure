export function BrandMark(props: { class?: string }) {
  return (
    <svg viewBox="0 0 64 64" class={props.class} aria-hidden="true">
      <defs>
        <linearGradient id="cure-brand" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stop-color="#6cb4ff" />
          <stop offset="1" stop-color="#0a6dff" />
        </linearGradient>
      </defs>
      <rect width="64" height="64" rx="15" fill="url(#cure-brand)" />
      <path
        d="M26.5 16.5h11a2.5 2.5 0 0 1 2.5 2.5v7.5H47.5a2.5 2.5 0 0 1 2.5 2.5v8a2.5 2.5 0 0 1-2.5 2.5H40V48a2.5 2.5 0 0 1-2.5 2.5h-11A2.5 2.5 0 0 1 24 48v-8.5h-7.5A2.5 2.5 0 0 1 14 37v-8a2.5 2.5 0 0 1 2.5-2.5H24V19a2.5 2.5 0 0 1 2.5-2.5Z"
        fill="white"
        opacity="0.96"
      />
      <circle cx="49" cy="15" r="4.5" fill="white" opacity="0.75" />
    </svg>
  )
}
