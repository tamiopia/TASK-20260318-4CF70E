import type { Candidate, Position } from "../../stores/workspace";

export type MatchResult = {
  candidate: Candidate;
  position: Position;
  score: number;
  reasons: string[];
  similarCandidates: Candidate[];
  similarPositions: Position[];
  matchedSkills: string[];
  missingSkills: string[];
  experienceGap: number;
  educationRequirement: string;
};
