export type FileStatus = "added" | "modified" | "deleted" | "renamed" | "copied";
export type LineKind = "context" | "add" | "del" | "meta";

export interface DiffLine {
  kind: LineKind;
  text: string;
}

export interface Hunk {
  id: string;
  path: string;
  oldPath?: string;
  status: FileStatus;
  header: string;
  oldStart: number;
  oldLines: number;
  newStart: number;
  newLines: number;
  lines: DiffLine[];
}

export interface RiskNote {
  severity: string;
  text: string;
}

export interface Chapter {
  id: string;
  title: string;
  rationale: string;
  risks: RiskNote[];
  hunkIds: string[];
  hunks: Hunk[];
}

export interface Diagram {
  format: string;
  source: string;
}

export interface Metadata {
  repo: string;
  baseRef: string;
  headRef: string;
  baseSha: string;
  headSha: string;
  range: string;
  fileCount: number;
  additions: number;
  deletions: number;
  generatedAt: string;
}

export interface ProviderInfo {
  forge: string;
  issues: string;
  llm: string;
  offline: boolean;
}

export interface ReviewBrief {
  id: string;
  summary: string;
  chapters: Chapter[];
  diagram: Diagram;
  metadata: Metadata;
  provider: ProviderInfo;
}

export interface FileSlice {
  path: string;
  ref: string;
  sha: string;
  start: number;
  end: number;
  totalLines: number;
  lines: string[];
  missing: boolean;
}

export interface Answer {
  text: string;
  provider: string;
  offline: boolean;
}
