// Builds dist/Horali.exe (a hidden Windows program, about 5 MB). Run: npm run build:horali
// The settings come from the repo's .env and go into the .exe. None of them is a real secret:
// HORALI_CLIENT_ID (the "with Horali" app ID), HORAYA_URL, HORALI_KEY (same value as in Horaya's host .env),
// HORALI_ONLY_USER (optional: the one Discord account that may show the card).
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";

const env = {};
try {
  for (const line of readFileSync(new URL("../.env", import.meta.url), "utf8").split(/\r?\n/)) {
    const m = line.match(/^\s*([A-Z_]+)\s*=\s*(.*?)\s*$/);
    if (m) env[m[1]] = m[2].replace(/^["']|["']$/g, "");
  }
} catch {}
const need = ["HORALI_CLIENT_ID", "HORAYA_URL", "HORALI_KEY"];
const missing = need.filter((k) => !env[k]);
if (missing.length) {
  console.error(`Missing in .env: ${missing.join(", ")}. See horali/README.md.`);
  process.exit(1);
}
const x = (name, value) => `-X main.${name}=${value}`;
const ldflags = [
  "-H windowsgui", // no console window
  "-s -w", // smaller file
  x("clientID", env.HORALI_CLIENT_ID),
  x("horayaURL", env.HORAYA_URL),
  x("horaliKey", env.HORALI_KEY),
  x("onlyUser", env.HORALI_ONLY_USER || ""),
].join(" ");
execFileSync("go", ["build", "-trimpath", "-ldflags", ldflags, "-o", "../dist/Horali.exe", "."], {
  cwd: new URL(".", import.meta.url),
  stdio: "inherit",
});
console.log("Built dist/Horali.exe");
