import { GERMAN } from "../app/german.ts";

export type Language = "en" | "de";

/** English text is its own key. A text without a translation is a type error. */
export type Text = keyof typeof GERMAN;

type Names<T extends string> = T extends `${string}{${infer Name}}${infer Rest}`
  ? Name | Names<Rest>
  : never;
/** One value for each {placeholder} in the text, and no argument at all if there is none. */
type Values<K extends Text> = [Names<K>] extends [never] ? [] : [Record<Names<K>, string | number>];

/** The first supported language in the browser's order of preference. */
export function preferredLanguage(preferences: readonly string[]): Language {
  const tags = preferences.map((tag) => tag.toLowerCase().split("-")[0]);
  return tags.find((tag): tag is Language => tag === "de" || tag === "en") ?? "en";
}

export const language = preferredLanguage(navigator.languages);

export function translate<K extends Text>(to: Language, key: K, ...[values]: Values<K>): string {
  const given = values as Record<string, string | number> | undefined;
  return (to === "de" ? GERMAN[key] : key).replace(/\{(\w+)\}/g, (_, name) =>
    String(given?.[name]),
  );
}

export const t = <K extends Text>(key: K, ...values: Values<K>): string =>
  translate(language, key, ...values);

const dates = new Intl.DateTimeFormat(language, { dateStyle: "medium", timeStyle: "short" });
export const formatDate = (date: number | string): string => dates.format(new Date(date));
