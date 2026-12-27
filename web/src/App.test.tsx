import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";
import type { ReviewBrief } from "./types";

const brief: ReviewBrief = {
  id: "abc",
  summary: "A guided story of the change.",
  chapters: [
    {
      id: "ch1",
      title: "Domain model",
      rationale: "Keep the domain together.",
      risks: [{ severity: "low", text: "Check invariants." }],
      hunkIds: ["h1"],
      hunks: [
        {
          id: "h1",
          path: "internal/domain/brief.go",
          status: "modified",
          header: "@@ -1,1 +1,2 @@",
          oldStart: 1,
          oldLines: 1,
          newStart: 1,
          newLines: 2,
          lines: [{ kind: "add", text: "type Brief struct{}" }],
        },
      ],
    },
  ],
  diagram: { format: "mermaid", source: "flowchart TD\n  a-->b" },
  metadata: {
    repo: "/tmp/demo",
    baseRef: "HEAD~1",
    headRef: "HEAD",
    baseSha: "aaa",
    headSha: "bbb",
    range: "HEAD~1..HEAD",
    fileCount: 1,
    additions: 1,
    deletions: 0,
    generatedAt: "2026-12-27T00:00:00Z",
  },
  provider: { forge: "localgit", issues: "noop", llm: "offline", offline: true },
};

vi.mock("mermaid", () => ({
  default: {
    initialize: vi.fn(),
    render: vi.fn(async () => ({ svg: "<svg></svg>" })),
  },
}));

describe("App", () => {
  beforeEach(() => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo) => {
        const url = String(input);
        if (url.includes("/api/brief")) {
          return new Response(JSON.stringify(brief), { status: 200 });
        }
        return new Response(JSON.stringify({ error: "not found" }), { status: 404 });
      }),
    );
  });

  it("renders the narrative brief and offline mode", async () => {
    render(<App />);
    expect(await screen.findByText("A guided story of the change.")).toBeTruthy();
    expect(screen.getAllByText("Domain model").length).toBeGreaterThan(0);
    expect(screen.getByText(/Offline deterministic analyzer/)).toBeTruthy();
    expect(screen.getByText(/offline\/deterministic mode/)).toBeTruthy();
  });
});
