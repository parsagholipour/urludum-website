import { NavLink } from "react-router";

export function SiteFooter() {
  return (
    <footer className="footer pad">
      <strong>URLUDUM</strong>
      <span>© Urludum Corp, a Delaware corporation.</span>
      <span className="footer-links">
        <NavLink to="/about/">About us</NavLink>
        <NavLink to="/contact/">Contact</NavLink>
        <NavLink to="/terms-and-conditions/">Terms &amp; Conditions</NavLink>
      </span>
    </footer>
  );
}
