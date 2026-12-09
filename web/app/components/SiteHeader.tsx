import { Link, NavLink } from "react-router";

export function SiteHeader() {
  return (
    <header className="nav pad">
      <Link to="/" className="logo" aria-label="Urludum, home" prefetch="intent">
        URLUDUM<small>BRANDS &amp; COMPANY</small>
      </Link>
      <nav className="navitems" aria-label="Site navigation">
        <Link to="/#brands">Our brands</Link>
        <NavLink to="/about/" prefetch="intent">About us</NavLink>
        <NavLink to="/contact/" className="navcta" prefetch="intent">Contact</NavLink>
      </nav>
    </header>
  );
}
