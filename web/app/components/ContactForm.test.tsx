import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ContactForm } from "./ContactForm";

type Reply = { status: number; body: unknown };
let replies: Record<string, Reply[]>;
let requests: { url: string; body?: unknown }[];

function json(status: number, body: unknown): Reply {
  return { status, body };
}

beforeEach(() => {
  requests = [];
  replies = {
    "/api/contact/question": [json(200, { question: "What is seven plus 4?", token: "t1" })],
    "/api/contact": [],
  };
  vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
    requests.push({ url, body: init?.body ? JSON.parse(String(init.body)) : undefined });
    const r = replies[url]?.shift();
    if (!r) throw new TypeError("network down");
    return new Response(JSON.stringify(r.body), { status: r.status, headers: { "Content-Type": "application/json" } });
  }));
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function renderForm() {
  render(<MemoryRouter><ContactForm /></MemoryRouter>);
  return userEvent.setup();
}

async function fillIn(user: ReturnType<typeof userEvent.setup>) {
  await user.type(screen.getByLabelText("Name"), "Ada Lovelace");
  await user.type(screen.getByLabelText("Email"), "ada@example.com");
  await user.selectOptions(screen.getByLabelText("Topic"), "Retail");
  await user.type(screen.getByLabelText("Message"), "We'd like to stock your playmats.");
  await user.type(screen.getByLabelText("Quick check"), "11");
}

describe("ContactForm", () => {
  it("shows the question it loads", async () => {
    renderForm();
    expect(await screen.findByText("What is seven plus 4?")).toBeTruthy();
    expect((screen.getByRole("button", { name: "Send message" }) as HTMLButtonElement).disabled).toBe(false);
  });

  it("sends the message with the question's token", async () => {
    replies["/api/contact"].push(json(200, { ok: true }));
    const user = renderForm();
    await screen.findByText("What is seven plus 4?");
    await fillIn(user);
    await user.click(screen.getByRole("button", { name: "Send message" }));

    expect(await screen.findByText("Thank you, your message is on its way.")).toBeTruthy();
    const sent = requests.find((r) => r.url === "/api/contact");
    expect(sent?.body).toMatchObject({
      name: "Ada Lovelace", email: "ada@example.com", topic: "Retail",
      message: "We'd like to stock your playmats.", answer: "11", token: "t1", website: "",
    });
  });

  it("shows the server's field errors and its new question", async () => {
    replies["/api/contact"].push(json(422, {
      errors: { email: "Please enter a valid email address.", answer: "That's not the right answer. Please try this new question." },
      question: "What is three plus 5?", token: "t2",
    }));
    const user = renderForm();
    await screen.findByText("What is seven plus 4?");
    await fillIn(user);
    await user.click(screen.getByRole("button", { name: "Send message" }));

    expect(await screen.findByText("Please enter a valid email address.")).toBeTruthy();
    expect(screen.getByText("What is three plus 5?")).toBeTruthy();
    expect(screen.getByLabelText("Email").getAttribute("aria-invalid")).toBe("true");
    expect((screen.getByLabelText("Quick check") as HTMLInputElement).value).toBe("");
    expect((screen.getByLabelText("Name") as HTMLInputElement).value).toBe("Ada Lovelace");
    await waitFor(() => expect(document.activeElement).toBe(screen.getByLabelText("Email")));
  });

  it("explains a failed send and keeps what was typed", async () => {
    replies["/api/contact/question"].push(json(200, { question: "What is two plus 2?", token: "t3" }));
    const user = renderForm();
    await screen.findByText("What is seven plus 4?");
    await fillIn(user);
    await user.click(screen.getByRole("button", { name: "Send message" })); // no reply queued: network error

    expect(await screen.findByRole("alert")).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toContain("support@arcane-fortress.com");
    expect(await screen.findByText("What is two plus 2?")).toBeTruthy();
    expect((screen.getByLabelText("Message") as HTMLTextAreaElement).value).toBe("We'd like to stock your playmats.");
  });

  it("offers the email address when the question can't load", async () => {
    replies["/api/contact/question"] = [];
    renderForm();
    expect(await screen.findByText(/couldn't load the question/)).toBeTruthy();
    expect(screen.getByRole("link", { name: "support@arcane-fortress.com" }).getAttribute("href")).toBe("mailto:support@arcane-fortress.com");
    expect((screen.getByRole("button", { name: "Send message" }) as HTMLButtonElement).disabled).toBe(true);
  });
});
