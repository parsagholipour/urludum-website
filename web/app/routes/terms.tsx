import { pageMeta } from "../lib/site";

export const meta = () =>
  pageMeta({
    title: "Terms & Conditions | Urludum Corp",
    description: "Terms and conditions governing use of the Urludum Corp corporate website.",
    path: "/terms-and-conditions/",
  });

export default function Terms() {
  return (
    <section className="page-hero legal grid-lines pad">
      <div className="content">
        <div className="kicker">Legal</div>
        <h1>Terms &amp; <em>Conditions.</em></h1>
        <div className="policy">
        <p className="effective">Effective December 9, 2026</p>
        <p>Welcome to the corporate website of Urludum Corp ("Urludum," "we," "us," or "our"). These Terms &amp; Conditions govern your use of <a href="https://urludum.com/">urludum.com</a> (the "Website"). Please read them before using the Website. By using the Website, you agree to these terms to the extent permitted by applicable law. If you do not agree, please discontinue your use of the Website.</p>
        <h2>1. Purpose of the Website</h2>
        <p>The Website provides general information about Urludum Corp, its brands, activities, and business contact details. It is an informational corporate website and does not process purchases, payments, or customer accounts. Purchases and other transactions through our individual brand websites are governed by the applicable terms of those websites.</p>
        <h2>2. Intellectual property</h2>
        <p>The Website and its content, including text, logos, brand names, photographs, graphics, artwork, and design elements, are owned by Urludum Corp or used with permission from their respective rights holders and are protected by applicable intellectual property laws.</p>
        <p>You may view the Website and use its content for personal, informational purposes. Unless permitted by law or authorized in writing by the relevant rights holder, you may not reproduce, distribute, modify, commercially exploit, or otherwise use protected content. All third-party trademarks and artwork remain the property of their respective owners.</p>
        <h2>3. Acceptable use</h2>
        <p>You agree to use the Website lawfully and not to interfere with its operation or security, attempt unauthorized access, introduce malicious software, or use the Website to infringe the rights of others. We reserve the right to restrict access where reasonably necessary to protect the Website or its users.</p>
        <h2>4. Third-party and brand websites</h2>
        <p>The Website may contain links to our brand websites and other external resources for your convenience. Those websites may have their own terms, policies, and practices. We are not responsible for the content or practices of independent third-party websites. Please review the applicable terms and privacy notices before using any external website.</p>
        <h2>5. Information and availability</h2>
        <p>We aim to keep the information on the Website accurate and up to date. However, information may change, and we do not guarantee its accuracy, completeness, or continued availability. The Website may be updated, suspended, or discontinued from time to time. Nothing on the Website constitutes a binding offer or a commitment to enter into a business relationship.</p>
        <h2>6. Disclaimer and limitation of liability</h2>
        <p>To the fullest extent permitted by applicable law, the Website and its content are provided on an "as is" and "as available" basis, without warranties of any kind, whether express or implied. To the fullest extent permitted by law, Urludum Corp is not liable for indirect, incidental, special, or consequential damages arising from use of, or inability to use, the Website. Nothing in these terms excludes or limits liability or rights that cannot lawfully be excluded or limited.</p>
        <h2>7. Governing law</h2>
        <p>These terms are governed by the laws of the State of Delaware, United States, without regard to its conflict-of-laws rules, except where mandatory applicable law provides otherwise. Nothing in these terms deprives you of protections or rights that cannot be waived under applicable law.</p>
        <h2>8. Changes to these terms</h2>
        <p>We may update these Terms &amp; Conditions from time to time. The current version will be posted on this page with its effective date. Changes will apply prospectively to the extent permitted by applicable law. If any provision is found unenforceable, the remaining provisions will continue to apply to the extent permitted by law.</p>
        <h2>9. Contact us</h2>
        <p>For questions about these Terms &amp; Conditions, please contact:</p>
        <address><strong>Urludum Corp</strong><br />8 The Green, STE R<br />Dover, Delaware 19901<br />United States<br /><a href="tel:+15303808338">+1 (530) 380-8338</a><br /><a href="mailto:support@arcane-fortress.com">support@arcane-fortress.com</a></address>
        </div>
      </div>
    </section>
  );
}
