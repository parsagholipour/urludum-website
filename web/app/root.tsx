import type { ReactNode } from "react";
import { Link, Links, Meta, Outlet, Scripts, ScrollRestoration, isRouteErrorResponse } from "react-router";
import type { Route } from "./+types/root";
import "./app.css";
import favicon from "./assets/favicon.svg";
import { SiteFooter } from "./components/SiteFooter";
import { SiteHeader } from "./components/SiteHeader";

export const links: Route.LinksFunction = () => [{ rel: "icon", type: "image/svg+xml", href: favicon }];

export function Layout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width,initial-scale=1" />
        <meta name="theme-color" content="#050508" />
        <Meta />
        <Links />
      </head>
      <body>
        <a className="skip" href="#main">Skip to content</a>
        <SiteHeader />
        <main id="main">{children}</main>
        <SiteFooter />
        <ScrollRestoration />
        <Scripts />
      </body>
    </html>
  );
}

export default function App() {
  return <Outlet />;
}

export function ErrorBoundary({ error }: Route.ErrorBoundaryProps) {
  const notFound = isRouteErrorResponse(error) && error.status === 404;
  if (import.meta.env.DEV && !notFound) console.error(error);
  return (
    <section className="page-hero grid-lines pad not-found">
      <div className="content">
        <div className="kicker">{notFound ? "404" : "Error"}</div>
        <h1>{notFound ? <>This page <em>isn't here.</em></> : <>Something <em>went wrong.</em></>}</h1>
        <div className="copy"><p>{notFound ? "The page you're looking for doesn't exist or has moved." : "Please reload the page or try again in a moment."}</p></div>
        <Link className="btn" to="/">Back to Urludum</Link>
      </div>
    </section>
  );
}
