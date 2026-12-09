import { Link } from "react-router";
import arcane1448 from "../assets/arcane-fortress-1448.webp";
import arcane720 from "../assets/arcane-fortress-720.webp";
import hero1400 from "../assets/hero-tabletop-1400.webp";
import hero800 from "../assets/hero-tabletop-800.webp";
import playmat1351 from "../assets/your-playmat-1351.webp";
import playmat720 from "../assets/your-playmat-720.webp";
import { CONTACT_EMAIL, PHONE, SITE_URL, pageMeta } from "../lib/site";

export const meta = () => [
  ...pageMeta({
    title: "Urludum Corp | Gaming, Creativity & Design",
    description: "Urludum Corp creates and develops gaming brands guided by imagination, thoughtful design and the belief that the worlds we love are worth sharing.",
    path: "/",
  }),
  {
    "script:ld+json": {
      "@context": "https://schema.org",
      "@type": "Organization",
      name: "Urludum Corp",
      url: `${SITE_URL}/`,
      email: CONTACT_EMAIL,
      telephone: PHONE.href.replace("tel:", ""),
      address: { "@type": "PostalAddress", streetAddress: "8 The Green, STE R", addressLocality: "Dover", addressRegion: "DE", postalCode: "19901", addressCountry: "US" },
    },
  },
];

const principles = [
  { title: "Your world, on the table", text: "We create room for personal expression and the stories people want to share.", icon: "M16 3 20 12 29 16 20 20 16 29 12 20 3 16 12 12Z" },
  { title: "Cohesive by design", text: "We think in collections, so products feel like they belong together.", icon: "M4 10h24v13H4z M10 10V6h12v4 M10 16h12 M16 10v13" },
  { title: "For players and stores", text: "We consider both the table where products are used and the shelf where they're found.", icon: "M5 27V9l11-5 11 5v18 M5 13h22 M11 27v-8h10v8" },
  { title: "Quality you can feel", text: "Materials, fit, finish, and the little details all matter.", icon: "M16 3 27 8v9c-1 6-5 10-11 12C10 27 6 23 5 17V8Z M10 16l4 4 8-9" },
  { title: "Working with artists", text: "We collaborate with artists and continue developing new creative partnerships.", icon: "M7 24 22 9l4 4-15 15H7z M19 12l4 4 M6 7h7 M9.5 3.5v7" },
];

export default function Home() {
  return (
    <>
      <section className="home-hero grid-lines pad">
        <div>
          <div className="kicker">A company built around the love of play</div>
          <h1>Bring your world <em>to the table.</em></h1>
          <p>Gaming is about more than what happens at the table. It is the worlds we imagine, the stories we share, and the people we meet along the way. At Urludum, those ideas shape everything we create.</p>
          <div className="btns">
            <a className="btn" href="#brands">Explore our brands</a>
            <Link className="btn dark" to="/contact/" prefetch="intent">Business inquiries</Link>
          </div>
        </div>
        <img
          className="hero-photo"
          src={hero1400}
          srcSet={`${hero800} 800w, ${hero1400} 1400w`}
          sizes="(max-width: 850px) 88vw, 700px"
          width={1400}
          height={656}
          alt="Players' hands holding trading cards above colorful gaming playmats and card accessories"
          fetchPriority="high"
        />
      </section>

      <section className="section pad" id="brands">
        <div className="section-head">
          <div>
            <div className="eyebrow">Created and developed by Urludum</div>
            <h2>Our house of brands.</h2>
          </div>
          <p className="lead">Our brands grow from the same belief: the worlds people care about deserve to be expressed, enjoyed, and protected.</p>
        </div>
        <div className="brands">
          <article className="brandcard">
            <div className="brandvisual">
              <img src={arcane1448} srcSet={`${arcane720} 720w, ${arcane1448} 1448w`} sizes="(max-width: 850px) 88vw, 620px" width={1448} height={517} alt="PRIMUS Astra card sleeve box by Arcane Fortress on a dark purple background" loading="lazy" decoding="async" />
            </div>
            <div className="branddesc">
              <div className="tag">TCG accessories &amp; collections</div>
              <h3>Arcane Fortress</h3>
              <h4>Protect your world.</h4>
              <p>Every collection holds memories, stories, and worlds worth protecting. Arcane Fortress brings that respect for the game into artful, cohesive accessories made for players and the stores that serve them—from card sleeves to deck boxes, binders, and playmats.</p>
              <a className="brandlink" href="https://www.arcane-fortress.com/" target="_blank" rel="noopener">Explore Arcane Fortress</a>
            </div>
          </article>
          <article className="brandcard playmat">
            <div className="brandvisual">
              <img src={playmat1351} srcSet={`${playmat720} 720w, ${playmat1351} 1351w`} sizes="(max-width: 850px) 88vw, 620px" width={1351} height={613} alt="Your Playmat custom playmat featuring a blue wolf and a kimono-clad woman against a neon city" loading="lazy" decoding="async" />
            </div>
            <div className="branddesc">
              <div className="tag">Custom playmats &amp; desk accessories</div>
              <h3>Your Playmat</h3>
              <h4>Bring your world to life.</h4>
              <p>Your Playmat celebrates self-expression and the interests that make us who we are. Custom playmats and desk accessories let people proudly share what they love, spark conversations, and connect with others who share their passions.</p>
              <a className="brandlink" href="https://www.yourplaymat.com/" target="_blank" rel="noopener">Explore Your Playmat</a>
            </div>
          </article>
        </div>
      </section>

      <section className="section approach pad" id="approach">
        <div className="eyebrow">What we believe</div>
        <h2>Our gaming approach.</h2>
        <p className="lead">We start with how gaming makes people feel, then bring that understanding into the ideas, products, and partnerships we build.</p>
        <div className="principles">
          {principles.map((p) => (
            <div className="principle" key={p.title}>
              <svg viewBox="0 0 32 32" aria-hidden="true"><path d={p.icon} /></svg>
              <h3>{p.title}</h3>
              <p>{p.text}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="section about-teaser pad" id="about">
        <div>
          <div className="eyebrow">About the company</div>
          <h2>Created from a passion for gaming.</h2>
        </div>
        <div className="body">
          <p>Urludum Corp is a founder-led company born from a lifelong love of gaming. We believe that what people bring to the table can say something about who they are, what inspires them, and the worlds they care about.</p>
          <p>That belief guides how we create brands, develop products, work with artists and partners, and build lasting connections with gaming communities.</p>
        </div>
      </section>

      <section className="section contact-teaser pad" id="contact">
        <div>
          <div className="eyebrow">Get in touch</div>
          <h2>Let's talk.</h2>
          <p className="lead">We welcome inquiries from distributors, retailers, business partners, lenders, and artists.</p>
        </div>
        <Link className="btn" to="/contact/" prefetch="intent">Contact us ↗</Link>
      </section>
    </>
  );
}
