import { enUS } from "./locales/en-US";
import { zhCN } from "./locales/zh-CN";
import type { Locale, TranslationDictionary } from "./types";

export const dictionaries: Record<Locale, TranslationDictionary> = {
  "zh-CN": zhCN,
  "en-US": enUS,
};
