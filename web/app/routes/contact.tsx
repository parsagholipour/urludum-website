import { ContactForm } from "../components/ContactForm";
import { CONTACT_EMAIL, PHONE, pageMeta } from "../lib/site";

export const meta = () =>
  pageMeta({
    title: "Contact Us | Urludum Corp",
    description: "Contact Urludum Corp for business inquiries, partnerships, retail and distribution.",
    path: "/contact/",
  });

export default function Contact() {
  return (
    <section className="page-hero grid-lines pad">
      <div className="content">
        <div className="kicker">Contact us</div>
        <h1>Let's <em>talk.</em></h1>
        <div className="copy"><p>We welcome business inquiries from distributors, retailers, suppliers, artists, and potential partners.</p></div>
      </div>
      <div className="contact-layout">
        <div className="card">
          <ContactForm />
        </div>
        <aside className="contact-details" aria-label="Contact details">
          <div>
            <div className="contact-label">Email</div>
            <a className="contact-link" href={`mailto:${CONTACT_EMAIL}`}>{CONTACT_EMAIL}</a>
          </div>
          <div>
            <div className="contact-label">Phone</div>
            <a className="contact-link" href={PHONE.href}>{PHONE.display}</a>
          </div>
          <div>
            <div className="contact-label">Company &amp; registered address</div>
            <address><strong>Urludum Corp</strong><br />8 The Green, STE R<br />Dover, Delaware 19901<br />United States</address>
          </div>
        </aside>
      </div>
    </section>
  );
}
