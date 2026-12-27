import type { Chapter } from "../types";

interface Props {
  chapters: Chapter[];
  activeId: string | null;
  onSelect: (id: string) => void;
}

export function ChapterNav({ chapters, activeId, onSelect }: Props) {
  return (
    <nav className="nav" aria-label="Narrative chapters">
      <p className="eyebrow">Story order</p>
      <ol>
        {chapters.map((chapter, index) => (
          <li key={chapter.id}>
            <button
              type="button"
              className={chapter.id === activeId ? "active" : ""}
              onClick={() => onSelect(chapter.id)}
            >
              <span>{index + 1}</span>
              {chapter.title}
            </button>
          </li>
        ))}
      </ol>
    </nav>
  );
}
