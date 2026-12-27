import { useState, type FormEvent } from "react";
import { askQuestion } from "../api";
import type { Answer } from "../types";

interface Props {
  offline: boolean;
  provider: string;
}

export function QAPanel({ offline, provider }: Props) {
  const [question, setQuestion] = useState("");
  const [answer, setAnswer] = useState<Answer | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);

  async function onSubmit(event: FormEvent) {
    event.preventDefault();
    setPending(true);
    setError(null);
    try {
      setAnswer(await askQuestion(question));
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "question failed");
    } finally {
      setPending(false);
    }
  }

  return (
    <aside className="qa">
      <p className="eyebrow">Follow-up</p>
      <h2>Probe the change</h2>
      <p className={offline ? "mode offline" : "mode live"}>
        {offline
          ? "Running in offline/deterministic mode. Answers are heuristic, not model-generated."
          : `Answers come from ${provider}.`}
      </p>
      <form onSubmit={(event) => void onSubmit(event)}>
        <label htmlFor="question">Question</label>
        <textarea
          id="question"
          value={question}
          onChange={(event) => setQuestion(event.target.value)}
          placeholder="What tradeoffs should I look at?"
          rows={4}
        />
        <button type="submit" disabled={pending || question.trim() === ""}>
          {pending ? "Asking…" : "Ask"}
        </button>
      </form>
      {error ? <p className="error">{error}</p> : null}
      {answer ? <pre className="answer">{answer.text}</pre> : null}
    </aside>
  );
}
