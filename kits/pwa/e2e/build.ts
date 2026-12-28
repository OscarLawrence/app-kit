import { execFile } from "node:child_process";
import { promisify } from "node:util";

const run = promisify(execFile);
const build = (outDir: string, version: string) =>
  run("npx", ["vite", "build", "--outDir", outDir], {
    env: { ...process.env, APP_VERSION: version },
  });

/** Two real production builds, to test updating from one to the other. Vite allows one at a time. */
export default async () => {
  await build(".e2e/v1", "1.0.0");
  await build(".e2e/v2", "2.0.0");
};
