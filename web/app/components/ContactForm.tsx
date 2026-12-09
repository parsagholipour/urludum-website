import { type ChangeEvent, type FormEvent, useCallback, useEffect, useRef, useState } from "react";
import { Link } from "react-router";
import { type ContactFields, type FieldErrors, type Question, fetchQuestion, submitContact } from "../lib/contact-api";
import { CONTACT_EMAIL, TOPICS } from "../lib/site";

const empty: ContactFields = { name: "", email: "", company: "", topic: "", message: "", answer: "", website: "" };
const fieldOrder: (keyof ContactFields)[] = ["name", "email", "company", "topic", "message", "answer"];

export function ContactForm() {
  const [values, setValues] = useState<ContactFields>(empty);
  const [question, setQuestion] = useState<Question | null>(null);
  const [questionFailed, setQuestionFailed] = useState(false);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [notice, setNotice] = useState("");
  const [status, setStatus] = useState<"idle" | "sending" | "sent">("idle");
  const formRef = useRef<HTMLFormElement>(null);
  const doneRef = useRef<HTMLHeadingElement>(null);

  const loadQuestion = useCallback(async (signal?: AbortSignal) => {
    setQuestionFailed(false);
    try {
      setQuestion(await fetchQuestion(signal));
    } catch {
      if (!signal?.aborted) setQuestionFailed(true);
    }
  }, []);

  useEffect(() => {
    const ctl = new AbortController();
    void loadQuestion(ctl.signal);
    return () => ctl.abort();
  }, [loadQuestion]);

  useEffect(() => {
    if (status === "sent") doneRef.current?.focus();
  }, [status]);

  const update = (e: ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>) =>
    setValues((v) => ({ ...v, [e.target.name]: e.target.value }));

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (!question || status === "sending") return;
    setStatus("sending");
    setNotice("");
    const result = await submitContact(values, question.token);
    if (result.ok) {
      setStatus("sent");
      return;
    }
    setStatus("idle");
    setErrors(result.errors);
    setNotice(result.error ?? (Object.keys(result.errors).length ? "" : `We couldn't send your message just now. Please try again, or email us at ${CONTACT_EMAIL}.`));
    // A question works once: take the new one, or ask for one.
    setValues((v) => ({ ...v, answer: "" }));
    if (result.question) setQuestion(result.question);
    else void loadQuestion();
    const first = fieldOrder.find((f) => result.errors[f]);
    if (first) requestAnimationFrame(() => formRef.current?.querySelector<HTMLElement>(`[name="${first}"]`)?.focus());
  }

  if (status === "sent") {
    return (
      <div className="success" role="status">
        <span className="success-mark" aria-hidden="true">✓</span>
        <h2 ref={doneRef} tabIndex={-1}>Thank you, your message is on its way.</h2>
        <p>We read every message and will reply to the email address you gave us.</p>
        <Link className="btn" to="/">Back to Urludum</Link>
      </div>
    );
  }

  const invalid = (f: keyof ContactFields) =>
    errors[f] ? { "aria-invalid": true as const, "aria-describedby": `${f}-error` } : {};
  const errorFor = (f: keyof ContactFields) =>
    errors[f] ? <p className="error" id={`${f}-error`}>{errors[f]}</p> : null;

  return (
    <form ref={formRef} onSubmit={onSubmit}>
      <div aria-live="polite">{notice && <p className="notice" role="alert">{notice}</p>}</div>
      <div className="grid2">
        <div className="field">
          <label htmlFor="name">Name</label>
          <input id="name" name="name" autoComplete="name" required maxLength={100} value={values.name} onChange={update} {...invalid("name")} />
          {errorFor("name")}
        </div>
        <div className="field">
          <label htmlFor="email">Email</label>
          <input id="email" name="email" type="email" autoComplete="email" required maxLength={254} value={values.email} onChange={update} {...invalid("email")} />
          {errorFor("email")}
        </div>
        <div className="field">
          <label htmlFor="company">Company <span className="optional">(optional)</span></label>
          <input id="company" name="company" autoComplete="organization" maxLength={150} value={values.company} onChange={update} {...invalid("company")} />
          {errorFor("company")}
        </div>
        <div className="field">
          <label htmlFor="topic">Topic</label>
          <select id="topic" name="topic" required value={values.topic} onChange={update} {...invalid("topic")}>
            <option value="">Choose one</option>
            {TOPICS.map((t) => <option key={t}>{t}</option>)}
          </select>
          {errorFor("topic")}
        </div>
      </div>
      <div className="field">
        <label htmlFor="message">Message</label>
        <textarea id="message" name="message" required minLength={10} maxLength={5000} value={values.message} onChange={update} {...invalid("message")} />
        {errorFor("message")}
      </div>
      <div className="check">
        <label className="label" htmlFor="answer">Quick check</label>
        <p className="question" id="question">
          {question ? question.question : questionFailed ? "" : "Loading a question…"}
        </p>
        {questionFailed && (
          <p className="error">
            We couldn't load the question. <button type="button" className="linkish" onClick={() => void loadQuestion()}>Try again</button>, or email us at <a href={`mailto:${CONTACT_EMAIL}`}>{CONTACT_EMAIL}</a>.
          </p>
        )}
        <input
          id="answer" name="answer" inputMode="numeric" autoComplete="off" required maxLength={10}
          value={values.answer} onChange={update}
          aria-describedby={errors.answer ? "question answer-error" : "question"}
          {...(errors.answer ? { "aria-invalid": true as const } : {})}
        />
        {errorFor("answer")}
        <p className="hint">Answer with a number. It helps us keep spam out.</p>
      </div>
      <div className="hp" aria-hidden="true">
        <label htmlFor="website">Website</label>
        <input id="website" name="website" tabIndex={-1} autoComplete="off" value={values.website} onChange={update} />
      </div>
      <button className="btn" type="submit" disabled={!question || status === "sending"}>
        {status === "sending" ? "Sending…" : "Send message"}
      </button>
    </form>
  );
}
