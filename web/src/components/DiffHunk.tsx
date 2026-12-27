import { useState } from "react";
import { fetchContext } from "../api";
import type { FileSlice, Hunk } from "../types";

export function DiffHunk({ hunk }: { hunk: Hunk }) {
  const [open, setOpen] = useState(false);
  const [slice, setSlice] = useState<FileSlice | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function expand() {
    const next = !open;
    setOpen(next);
    if (!next || slice) {
      return;
    }
    const start = Math.max(1, hunk.newStart - 8);
    const end = hunk.newStart + Math.max(hunk.newLines, 1) + 8;
    try {
      setSlice(await fetchContext(hunk.path, "head", start, end));
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "failed to load context");
    }
  }

  return (
    <article className="hunk">
      <header>
        <div>
          <strong>{hunk.path}</strong>
          <span className="status">{hunk.status}</span>
        </div>
        <button type="button" onClick={() => void expand()}>
          {open ? "Hide surrounding context" : "Expand surrounding context"}
        </button>
      </header>
      <pre className="diff">
        {hunk.header ? <div className="hunk-header">{hunk.header}</div> : null}
        {hunk.lines.map((line, index) => (
          <div key={`${hunk.id}-${index}`} className={`line ${line.kind}`}>
            <span className="mark">
              {line.kind === "add" ? "+" : line.kind === "del" ? "−" : line.kind === "meta" ? "\\" : " "}
            </span>
            {line.text}
          </div>
        ))}
      </pre>
      {open ? (
        <div className="context">
          {error ? <p className="error">{error}</p> : null}
          {slice?.missing ? <p>File is missing at head.</p> : null}
          {slice && !slice.missing ? (
            <pre>
              {slice.lines.map((line, index) => (
                <div key={`${slice.path}-${slice.start + index}`}>
                  <span className="lineno">{slice.start + index}</span>
                  {line}
                </div>
              ))}
            </pre>
          ) : null}
        </div>
      ) : null}
    </article>
  );
}
