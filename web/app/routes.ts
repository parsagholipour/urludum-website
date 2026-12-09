import { type RouteConfig, index, route } from "@react-router/dev/routes";

export default [
  index("routes/home.tsx"),
  route("about", "routes/about.tsx"),
  route("contact", "routes/contact.tsx"),
  route("terms-and-conditions", "routes/terms.tsx"),
  // Anything else; also prerendered as /404 (served as the 404 page).
  route("*", "routes/not-found.tsx"),
] satisfies RouteConfig;
