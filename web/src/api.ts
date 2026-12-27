import type { Answer, FileSlice, ReviewBrief } from "./types";

async function readJSON<T>(res: Response): Promise<T> {
  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as { error?: string };
    throw new Error(body.error ?? `request failed: ${res.status}`);
  }
  return (await res.json()) as T;
}

export async function fetchBrief(): Promise<ReviewBrief> {
  return readJSON<ReviewBrief>(await fetch("/api/brief"));
}

export async function fetchContext(
  path: string,
  side: "base" | "head",
  start: number,
  end: number,
): Promise<FileSlice> {
  const params = new URLSearchParams({
    path,
    side,
    start: String(start),
    end: String(end),
  });
  return readJSON<FileSlice>(await fetch(`/api/context?${params.toString()}`));
}

export async function askQuestion(question: string): Promise<Answer> {
  return readJSON<Answer>(
    await fetch("/api/ask", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ question }),
    }),
  );
}
