import { pageMeta } from "../lib/site";

export const meta = () =>
  pageMeta({
    title: "About Us | Urludum Corp",
    description: "Urludum Corp is an independent, founder-led company creating and developing gaming brands with a passion for players, creativity and community.",
    path: "/about/",
  });

export default function About() {
  return (
    <section className="page-hero grid-lines pad">
      <div className="content">
        <div className="kicker">About us</div>
        <h1>Built by passion.<br /><em>Inspired by players.</em></h1>
        <div className="copy">
          <p>Urludum is an independent, founder-led company dedicated to creating and developing brands within the gaming industry. Our story began with a genuine love for gaming. With our founder having spent 20 years as a trading card game player, we understand firsthand how much these games can mean to the people who play them.</p>
          <p>To us, gaming has always been about more than the game itself. It is about imagination, friendships, competition, creativity, memories, and the communities we become part of along the way. As players ourselves, we know how personal that connection can be.</p>
          <p>That passion shapes everything we create. Through innovation, thoughtful design, and attention to detail, we aim to make products that celebrate individuality and enrich the gaming experience. We care about the people who use our products, the artists we collaborate with, and the stores and partners who help bring them to the gaming community.</p>
        </div>
      </div>
    </section>
  );
}
