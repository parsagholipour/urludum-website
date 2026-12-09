import { Link } from "react-router";
import { pageMeta } from "../lib/site";

export const meta = () =>
  pageMeta({ title: "Page not found | Urludum Corp", description: "This page doesn't exist.", path: "/404", noindex: true });

export default function NotFound() {
  return (
    <section className="page-hero grid-lines pad not-found">
      <div className="content">
        <div className="kicker">404</div>
        <h1>This page <em>isn't here.</em></h1>
        <div className="copy"><p>The page you're looking for doesn't exist or has moved.</p></div>
        <Link className="btn" to="/">Back to Urludum</Link>
      </div>
    </section>
  );
}
