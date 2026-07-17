import { type CopyShape, type Locale, type LocalizedCopy } from "./locales";

type Assert<T extends true> = T;
type Equals<Left, Right> =
  (<T>() => T extends Left ? 1 : 2) extends <T>() => T extends Right ? 1 : 2 ? true : false;

const englishCopy = {
  title: "Overview",
  actions: {
    open: "Open",
  },
  items: [{ label: "Skill" }],
} as const;

type ExampleCopy = CopyShape<typeof englishCopy>;

type _LocaleContract = Assert<Equals<Locale, "en" | "zh-CN">>;

const _localizedCopy = {
  en: englishCopy,
  "zh-CN": {
    title: "总览",
    actions: {
      open: "打开",
    },
    items: [{ label: "Skill" }],
  },
} satisfies LocalizedCopy<ExampleCopy>;
