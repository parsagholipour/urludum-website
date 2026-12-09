// Client for the contact form service (contact/ in this repo, served at /api/).

export type Question = { question: string; token: string };

export type ContactFields = {
  name: string;
  email: string;
  company: string;
  topic: string;
  message: string;
  answer: string;
  website: string; // honeypot: people never see it
};

export type FieldErrors = Partial<Record<keyof ContactFields, string>>;

export type ContactResult =
  | { ok: true }
  | { ok: false; status: number; errors: FieldErrors; error?: string; question?: Question };

/** A fresh captcha question; each one is good for a single submission. */
export async function fetchQuestion(signal?: AbortSignal): Promise<Question> {
  const res = await fetch("/api/contact/question", { headers: { Accept: "application/json" }, cache: "no-store", signal });
  if (!res.ok) throw new Error(`question: HTTP ${res.status}`);
  return (await res.json()) as Question;
}

export async function submitContact(fields: ContactFields, token: string): Promise<ContactResult> {
  let res: Response;
  try {
    res = await fetch("/api/contact", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({ ...fields, token }),
    });
  } catch {
    return { ok: false, status: 0, errors: {} };
  }
  if (res.ok) return { ok: true };
  let data: { errors?: FieldErrors; error?: string; question?: string; token?: string } = {};
  try {
    data = await res.json();
  } catch {
    // Not JSON (a proxy error page): treated like a network failure below.
  }
  return {
    ok: false,
    status: res.status,
    errors: data.errors ?? {},
    error: data.error,
    question: data.question && data.token ? { question: data.question, token: data.token } : undefined,
  };
}
