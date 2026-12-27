import { useEffect, useId, useState } from "react";
import mermaid from "mermaid";

mermaid.initialize({ startOnLoad: false, theme: "neutral", securityLevel: "strict" });

export function MermaidDiagram({ source }: { source: string }) {
  const reactId = useId().replace(/:/g, "");
  const [svg, setSvg] = useState<string>("");
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    mermaid
      .render(`precis-${reactId}`, source)
      .then((result) => {
        if (!cancelled) {
          setSvg(result.svg);
          setError(null);
        }
      })
      .catch((err: unknown) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : "diagram failed");
        }
      });
    return () => {
      cancelled = true;
    };
  }, [reactId, source]);

  return (
    <section className="diagram" aria-label="Change diagram">
      <h2>Change map</h2>
      {error ? <p className="error">{error}</p> : null}
      {svg ? <div className="diagram-svg" dangerouslySetInnerHTML={{ __html: svg }} /> : <pre>{source}</pre>}
    </section>
  );
}
