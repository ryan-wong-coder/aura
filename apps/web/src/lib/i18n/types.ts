export const localeCodes = ["zh-CN", "en-US"] as const;

export type Locale = (typeof localeCodes)[number];

export type TranslationValue = string | string[];

export type TranslationDictionary = Record<string, TranslationValue>;
