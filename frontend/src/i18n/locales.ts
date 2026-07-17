import {
  computed,
  inject,
  readonly,
  shallowRef,
  watch,
  type App,
  type ComputedRef,
  type InjectionKey,
  type ShallowRef,
} from "vue";

export type Locale = "en" | "zh-CN";

export const DEFAULT_LOCALE: Locale = "en";
export const LOCALE_STORAGE_KEY = "skill-king:locale";

export const SUPPORTED_LOCALES: readonly { value: Locale; label: string; nativeLabel: string }[] = [
  { value: "en", label: "English", nativeLabel: "English" },
  { value: "zh-CN", label: "Chinese", nativeLabel: "中文" },
];

export type CopyShape<T> = T extends (...args: infer Args) => infer Result
  ? (...args: Args) => CopyShape<Result>
  : T extends string
    ? string
    : T extends number | boolean | null | undefined
      ? T
      : T extends readonly (infer Item)[]
        ? readonly CopyShape<Item>[]
        : { [Key in keyof T]: CopyShape<T[Key]> };

export type LocalizedCopy<T> = {
  en: CopyShape<T>;
  "zh-CN": CopyShape<T>;
};

interface LocaleContextValue {
  locale: Readonly<ShallowRef<Locale>>;
  setLocale: (locale: Locale) => void;
  supportedLocales: typeof SUPPORTED_LOCALES;
}

const LocaleContextKey: InjectionKey<LocaleContextValue> = Symbol("LocaleContext");

export function isLocale(value: unknown): value is Locale {
  return value === "en" || value === "zh-CN";
}

function readStoredLocale(): Locale {
  try {
    const stored = window.localStorage.getItem(LOCALE_STORAGE_KEY);
    return isLocale(stored) ? stored : DEFAULT_LOCALE;
  } catch {
    return DEFAULT_LOCALE;
  }
}

function writeStoredLocale(locale: Locale): void {
  try {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, locale);
  } catch {
    // Storage may be unavailable in private or restricted browser contexts.
  }
}

export function createLocalePlugin() {
  return {
    install(app: App) {
      const locale = shallowRef<Locale>(typeof window === "undefined" ? DEFAULT_LOCALE : readStoredLocale());

      watch(
        locale,
        (nextLocale) => {
          if (typeof document !== "undefined") {
            document.documentElement.lang = nextLocale;
          }
          writeStoredLocale(nextLocale);
        },
        { immediate: true },
      );

      function setLocale(nextLocale: Locale) {
        locale.value = nextLocale;
      }

      app.provide(LocaleContextKey, {
        locale: readonly(locale),
        setLocale,
        supportedLocales: SUPPORTED_LOCALES,
      });
    },
  };
}

export function useLocale(): LocaleContextValue {
  const context = inject(LocaleContextKey);
  if (context) {
    return context;
  }

  const locale = shallowRef<Locale>(DEFAULT_LOCALE);
  return {
    locale: readonly(locale),
    setLocale: () => undefined,
    supportedLocales: SUPPORTED_LOCALES,
  };
}

export function useLocalizedCopy<T>(copy: LocalizedCopy<T>): ComputedRef<CopyShape<T>> {
  const { locale } = useLocale();
  return computed(() => copy[locale.value] ?? copy.en);
}
