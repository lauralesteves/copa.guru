// Wire types of the Copa.Guru backend API. Each one mirrors a DTO in
// backend/internal/models/*_dtos.go; dates arrive as ISO 8601 strings.

export type MatchStatus =
  | 'SCHEDULED'
  | 'LIVE'
  | 'FINISHED'
  | 'POSTPONED'
  | 'CANCELLED';

export type MatchStage =
  | 'GROUP_STAGE'
  | 'ROUND_OF_32'
  | 'ROUND_OF_16'
  | 'QUARTER_FINALS'
  | 'SEMI_FINALS'
  | 'THIRD_PLACE'
  | 'FINAL';

// Auth

export interface UserDTO {
  id: string;
  email: string;
  name: string;
  picture: string;
  lastLoginAt: string | null;
  createdAt: string;
}

export interface GoogleLoginRequestDTO {
  code: string;
  redirectUri: string;
}

export interface LoginResponseDTO {
  accessToken: string;
  refreshToken: string;
  user: UserDTO;
}

export interface RefreshResponseDTO {
  accessToken: string;
  refreshToken: string;
}

export interface LogoutResponseDTO {
  message: string;
}

// Leaderboard

export interface LeaderboardEntryDTO {
  userId: string;
  userName: string;
  userPicture: string;
  totalPoints: number;
  exactScores: number;
  correctResults: number;
  totalPredictions: number;
  rank: number;
}

export interface LeaderboardResponseDTO {
  entries: LeaderboardEntryDTO[];
  total: number;
}

export interface LeaderboardParams {
  /** Max results per page (backend default 20, max 100). */
  limit?: number;
  /** Results to skip (backend default 0). */
  offset?: number;
}

// Matches

export interface MatchDTO {
  id: string;
  externalId?: string;
  matchNumber: number;
  team1: string;
  team2: string;
  goals1: number | null;
  goals2: number | null;
  date: string;
  stadium?: string;
  city?: string;
  group?: string;
  stage: MatchStage;
  status: MatchStatus;
  updatedAt: string;
}

export interface PredictionDistributionDTO {
  homeWin: number;
  draw: number;
  awayWin: number;
}

/** GET /matches/{matchNumber}; distribution is present once the match is FINISHED. */
export interface MatchDetailDTO extends MatchDTO {
  predictionCount: number;
  distribution?: PredictionDistributionDTO;
}

export interface MatchListResponseDTO {
  matches: MatchDTO[];
  total: number;
}

export interface MatchFilters {
  stage?: MatchStage;
  /** Group letter, "A" to "L". */
  group?: string;
  status?: MatchStatus;
}

// Predictions

export interface PredictionMatchDTO {
  team1: string;
  team2: string;
  goals1: number | null;
  goals2: number | null;
  date: string;
  group?: string;
  stage: MatchStage;
  status: MatchStatus;
}

export interface PredictionDTO {
  id: string;
  matchId: string;
  matchNumber: number;
  goals1: number;
  goals2: number;
  points: number | null;
  match?: PredictionMatchDTO;
  createdAt: string;
  updatedAt: string;
}

export interface PredictionInputDTO {
  matchNumber: number;
  goals1: number;
  goals2: number;
}

export type RejectionCode =
  | 'GOALS_REQUIRED'
  | 'INVALID_SCORE'
  | 'MATCH_NOT_FOUND'
  | 'PREDICTION_CLOSED'
  | 'DUPLICATED_MATCH';

export interface RejectedPredictionDTO {
  /** Position of the item in the request. */
  index: number;
  matchNumber: number;
  /** Stable identifier to translate from; `reason` is English only. */
  code: RejectionCode;
  reason: string;
}

export interface BatchUpsertResponseDTO {
  saved: number;
  rejected: RejectedPredictionDTO[];
}

export interface PredictionSummaryDTO {
  total: number;
  exactScores: number;
  correctResults: number;
  totalPoints: number;
}

export interface MyPredictionsResponseDTO {
  predictions: PredictionDTO[];
  summary: PredictionSummaryDTO;
}

export interface MyPredictionsFilters {
  stage?: MatchStage;
  group?: string;
}

export interface MatchPredictionDTO {
  prediction: PredictionDTO;
  userName: string;
  userPicture: string;
}

export interface MatchPredictionsResponseDTO {
  match: MatchDTO;
  predictions: MatchPredictionDTO[];
}
