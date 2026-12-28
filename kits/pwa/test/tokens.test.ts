import { readFileSync } from "node:fs";
import { describe, expect, test } from "vitest";

const css = readFileSync("src/kit/tokens.css", "utf8");
const colors = new Map(
  [...css.matchAll(/--([\w-]+): light-dark\((#[\da-f]{6}), (#[\da-f]{6})\)/g)].map(
    ([, role, light, dark]) => [role, { light, dark }],
  ),
);

function luminance(hex: string): number {
  const [red = 0, green = 0, blue = 0] = [1, 3, 5].map((start) => {
    const channel = Number.parseInt(hex.slice(start, start + 2), 16) / 255;
    return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
}

function contrast(first: string, second: string): number {
  const [low = 0, high = 0] = [luminance(first), luminance(second)].sort((a, b) => a - b);
  return (high + 0.05) / (low + 0.05);
}

const surfaces = ["background", "surface"];
const pairs: [string, string, number][] = [
  ...["foreground", "muted-foreground", "success", "warning", "error"].flatMap((role) =>
    surfaces.map((surface): [string, string, number] => [role, surface, 4.5]),
  ),
  ...["border", "accent", "focus"].flatMap((role) =>
    surfaces.map((surface): [string, string, number] => [role, surface, 3]),
  ),
  ["accent-foreground", "accent", 4.5],
  ["selection-foreground", "selection", 4.5],
];

describe.each(["light", "dark"] as const)("%s", (scheme) => {
  const color = (role: string) => colors.get(role)?.[scheme] ?? expect.fail(`No color for ${role}`);
  test.each(pairs)("%s on %s has at least %d:1", (role, surface, minimum) => {
    expect(contrast(color(role), color(surface))).toBeGreaterThanOrEqual(minimum);
  });
});

test("every color is checked", () => {
  expect(new Set(pairs.flatMap((pair) => pair.slice(0, 2)))).toEqual(new Set(colors.keys()));
});
