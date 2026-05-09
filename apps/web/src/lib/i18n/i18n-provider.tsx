import { createContext, useContext, useMemo, useState, type PropsWithChildren } from "react";

import { dictionaries } from "./dictionaries";
import { localeCodes, type Locale, type TranslationValue } from "./types";

type I18nContextValue = {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: (key: string) => string;
  tList: (key: string) => string[];
  formatNumber: (value: number) => string;
  formatTime: (value: Date) => string;
};

const defaultLocale = getInitialLocale();

const I18nContext = createContext<I18nContextValue | null>(null);

export const supportedLocales = localeCodes;

export function I18nProvider({ children }: PropsWithChildren) {
  const [locale, setLocaleState] = useState<Locale>(defaultLocale);

  const value = useMemo<I18nContextValue>(() => {
    const dictionary = dictionaries[locale];

    return {
      locale,
      setLocale(nextLocale) {
        window.localStorage.setItem("aura.locale", nextLocale);
        document.documentElement.lang = nextLocale;
        setLocaleState(nextLocale);
      },
      t(key) {
        const value = getValue(dictionary, key);
        return typeof value === "string" ? value : key;
      },
      tList(key) {
        const value = getValue(dictionary, key);
        return Array.isArray(value) ? value : [];
      },
      formatNumber(valueToFormat) {
        return new Intl.NumberFormat(locale).format(valueToFormat);
      },
      formatTime(valueToFormat) {
        return new Intl.DateTimeFormat(locale, {
          hour: "2-digit",
          minute: "2-digit",
          month: "short",
          day: "numeric",
        }).format(valueToFormat);
      },
    };
  }, [locale]);

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

export function useI18n() {
  const value = useContext(I18nContext);
  if (!value) {
    throw new Error("useI18n must be used inside I18nProvider");
  }
  return value;
}

function getInitialLocale(): Locale {
  const saved = window.localStorage.getItem("aura.locale");
  if (isLocale(saved)) {
    return saved;
  }

  const configured = import.meta.env.VITE_AURA_DEFAULT_LOCALE;
  if (isLocale(configured)) {
    return configured;
  }

  return "zh-CN";
}

function isLocale(value: unknown): value is Locale {
  return typeof value === "string" && localeCodes.includes(value as Locale);
}

function getValue(dictionary: Record<string, TranslationValue>, key: string) {
  return dictionary[key] ?? dictionaries["en-US"][key] ?? key;
}
