import ogImage from "../assets/og-image.jpg";

export const SITE_URL = "https://urludum.com";
export const CONTACT_EMAIL = "support@arcane-fortress.com";
export const PHONE = { display: "+1 (530) 380-8338", href: "tel:+15303808338" };

// Keep in sync with topics in contact/form.go (the server checks the value).
export const TOPICS = ["Distribution", "Retail", "Partnership", "Artist collaboration", "Other"] as const;

type PageMeta = { title: string; description: string; path: string; noindex?: boolean };

/** Title, description, canonical URL and the link-preview card for a page. */
export function pageMeta({ title, description, path, noindex }: PageMeta) {
  const url = SITE_URL + path;
  return [
    { title },
    { name: "description", content: description },
    ...(noindex
      ? [{ name: "robots", content: "noindex" }]
      : [{ tagName: "link", rel: "canonical", href: url }]),
    { property: "og:type", content: "website" },
    { property: "og:site_name", content: "Urludum Corp" },
    { property: "og:title", content: title },
    { property: "og:description", content: description },
    { property: "og:url", content: url },
    { property: "og:image", content: SITE_URL + ogImage },
    { property: "og:image:width", content: "1200" },
    { property: "og:image:height", content: "630" },
    { property: "og:image:alt", content: "Players holding trading cards above colorful gaming playmats" },
    { name: "twitter:card", content: "summary_large_image" },
  ];
}
