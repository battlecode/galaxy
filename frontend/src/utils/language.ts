import { LanguageEnum } from "api/_autogen";

export const LANGUAGE_LABELS: Record<LanguageEnum, string> = {
  [LanguageEnum.Java8]: "Java 8",
  [LanguageEnum.Java21]: "Java",
  [LanguageEnum.Py3]: "Python",
  [LanguageEnum.Cpp]: "C++",
  [LanguageEnum.Rust]: "Rust",
};

/** Languages a team may submit in an episode with WASM submissions enabled. */
export const WASM_SUBMISSION_LANGUAGES: LanguageEnum[] = [
  LanguageEnum.Java21,
  LanguageEnum.Py3,
  LanguageEnum.Cpp,
  LanguageEnum.Rust,
];

/**
 * Whether teams in this episode may choose their submission language. Only Java
 * 21 episodes can run WASM bots.
 */
export const allowsLanguageChoice = (episode: {
  language: LanguageEnum;
  wasm_enabled?: boolean;
}): boolean =>
  episode.wasm_enabled === true && episode.language === LanguageEnum.Java21;
