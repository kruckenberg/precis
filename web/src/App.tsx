import { useEffect, useMemo, useState } from "react";
import { fetchBrief } from "./api";
import { ChapterNav } from "./components/ChapterNav";
import { ChapterView } from "./components/ChapterView";
import { MermaidDiagram } from "./components/MermaidDiagram";
import { QAPanel } from "./components/QAPanel";
import type { ReviewBrief } from "./types";

export function App() {
  const [brief, setBrief] = useState<ReviewBrief | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [chapterId, setChapterId] = useState<string | null>(null);

  useEffect(() => {
    fetchBrief()
      .then((next) => {
        setBrief(next);
        setChapterId(next.chapters[0]?.id ?? null);
      })
      .catch((err: unknown) => {
        setError(err instanceof Error ? err.message : "failed to load brief");
      });
  }, []);

  const chapter = useMemo(
    () => brief?.chapters.find((item) => item.id === chapterId) ?? brief?.chapters[0],
    [brief, chapterId],
  );

  if (error) {
    return (
      <main className="shell">
        <p className="error">{error}</p>
      </main>
    );
  }

  if (!brief) {
    return (
      <main className="shell">
        <p>Loading review brief…</p>
      </main>
    );
  }

  return (
    <div className="layout">
      <ChapterNav
        chapters={brief.chapters}
        activeId={chapter?.id ?? null}
        onSelect={setChapterId}
      />
      <main className="shell">
        <header className="hero">
          <p className="eyebrow">precis review brief</p>
          <h1>
            {brief.metadata.baseRef} → {brief.metadata.headRef}
          </h1>
          <p className="meta">
            {brief.metadata.fileCount} files · +{brief.metadata.additions}/−
            {brief.metadata.deletions} · {brief.metadata.range}
          </p>
          <p className="summary">{brief.summary}</p>
          <p className={brief.provider.offline ? "mode offline" : "mode live"}>
            {brief.provider.offline
              ? "Offline deterministic analyzer — no LLM is configured."
              : `LLM provider: ${brief.provider.llm}`}
          </p>
        </header>
        <MermaidDiagram source={brief.diagram.source} />
        {chapter ? <ChapterView chapter={chapter} /> : <p>No chapters in this diff.</p>}
      </main>
      <QAPanel offline={brief.provider.offline} provider={brief.provider.llm} />
    </div>
  );
}
