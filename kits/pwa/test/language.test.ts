import { expect, test } from "vitest";
import { GERMAN } from "../src/app/german.ts";
import { preferredLanguage, translate } from "../src/kit/language.ts";

test("takes the first supported language", () => {
  expect(preferredLanguage(["fr-FR", "de-AT", "en"])).toBe("de");
  expect(preferredLanguage(["en-GB", "de"])).toBe("en");
  expect(preferredLanguage(["den", "fr"])).toBe("en");
  expect(preferredLanguage([])).toBe("en");
});

test("fills in values", () => {
  expect(translate("en", "Edit: {text}", { text: "$& {text}" })).toBe("Edit: $& {text}");
  expect(translate("de", "Edit: {text}", { text: "Milch" })).toBe("Bearbeiten: Milch");
});

test("a text without a German translation is a type error", () => {
  // @ts-expect-error
  translate("en", "Not translated");
  // @ts-expect-error
  expect(() => translate("en", "Edit: {text}")).not.toThrow();
});

test("both languages use the same placeholders", () => {
  const names = (text: string) => (text.match(/\{\w+\}/g) ?? []).sort();
  for (const [english, german] of Object.entries(GERMAN))
    expect(names(german), english).toEqual(names(english));
});
