import type { Config } from "@react-router/dev/config";

// A static SPA: every page is prerendered to HTML at build time (search
// engines and link previews get full pages), then React takes over and
// navigates client-side. No server runtime; Caddy serves build/client.
export default {
  ssr: false,
  prerender: ["/", "/about/", "/contact/", "/terms-and-conditions/", "/404"],
  // No server to answer manifest requests: ship the route manifest up front.
  routeDiscovery: { mode: "initial" },
} satisfies Config;
