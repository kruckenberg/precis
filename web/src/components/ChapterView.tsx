import type { Chapter } from "../types";
import { DiffHunk } from "./DiffHunk";

export function ChapterView({ chapter }: { chapter: Chapter }) {
  return (
    <section className="chapter">
      <h2>{chapter.title}</h2>
      <p className="rationale">{chapter.rationale}</p>
      <ul className="risks">
        {chapter.risks.map((risk) => (
          <li key={risk.text} data-severity={risk.severity}>
            <strong>{risk.severity}</strong> {risk.text}
          </li>
        ))}
      </ul>
      {chapter.hunks.map((hunk) => (
        <DiffHunk key={hunk.id} hunk={hunk} />
      ))}
    </section>
  );
}
