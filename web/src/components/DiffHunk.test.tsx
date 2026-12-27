import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { DiffHunk } from "./DiffHunk";
import type { Hunk } from "../types";

const hunk: Hunk = {
  id: "h1",
  path: "hello.txt",
  status: "modified",
  header: "@@ -1,2 +1,2 @@",
  oldStart: 1,
  oldLines: 2,
  newStart: 1,
  newLines: 2,
  lines: [
    { kind: "del", text: "two" },
    { kind: "add", text: "TWO" },
  ],
};

describe("DiffHunk", () => {
  it("loads surrounding context from the API", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        new Response(
          JSON.stringify({
            path: "hello.txt",
            ref: "HEAD",
            sha: "abc",
            start: 1,
            end: 3,
            totalLines: 3,
            lines: ["one", "TWO", "three"],
            missing: false,
          }),
          { status: 200 },
        ),
      ),
    );

    render(<DiffHunk hunk={hunk} />);
    await userEvent.click(screen.getByRole("button", { name: /expand surrounding context/i }));
    expect(await screen.findByText("three")).toBeTruthy();
    expect(screen.getAllByText("TWO").length).toBeGreaterThan(1);
  });
});
