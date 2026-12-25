// Guards the i18n catalogues: every key must exist in both languages, no key
// may be duplicated, and no Chinese text may leak back into the source tree.
// Usage: pnpm run check:i18n (or: node scripts/check-i18n.mjs)
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const ROOT = join(fileURLToPath(new URL(".", import.meta.url)), "..");
const SRC = join(ROOT, "src");
const CATALOG_DIR = join(SRC, "i18n");
const KEY_PATTERN = /^\s*"([A-Za-z0-9_.]+)"\s*:/gm;

function readKeys(file) {
  const text = readFileSync(file, "utf8");
  const keys = [];
  let match;
  while ((match = KEY_PATTERN.exec(text)) !== null) keys.push(match[1]);
  KEY_PATTERN.lastIndex = 0;
  return keys;
}

function walk(dir, files = []) {
  for (const entry of readdirSync(dir)) {
    const full = join(dir, entry);
    if (statSync(full).isDirectory()) walk(full, files);
    else if (/\.(jsx?|mjs)$/.test(entry)) files.push(full);
  }
  return files;
}

function duplicates(keys) {
  const seen = new Set();
  const duplicated = new Set();
  for (const key of keys) {
    if (seen.has(key)) duplicated.add(key);
    seen.add(key);
  }
  return [...duplicated];
}

const zhPath = join(CATALOG_DIR, "zh-CN.js");
const enPath = join(CATALOG_DIR, "en-US.js");
const zh = readKeys(zhPath);
const en = readKeys(enPath);
const zhSet = new Set(zh);
const enSet = new Set(en);

const problems = [];

const duplicateKeys = [...duplicates(zh), ...duplicates(en)];
if (duplicateKeys.length) {
  problems.push(`duplicate keys: ${duplicateKeys.join(", ")}`);
}

const missingInEnglish = [...zhSet].filter((key) => !enSet.has(key));
const missingInChinese = [...enSet].filter((key) => !zhSet.has(key));
if (missingInEnglish.length) problems.push(`missing in en-US: ${missingInEnglish.join(", ")}`);
if (missingInChinese.length) problems.push(`missing in zh-CN: ${missingInChinese.join(", ")}`);

// Chinese text outside the Chinese catalogue is always a leftover literal.
const hanPattern = /\p{Script=Han}/u;
const leftovers = [];
for (const file of walk(SRC)) {
  if (file.startsWith(CATALOG_DIR)) continue;
  const lines = readFileSync(file, "utf8").split("\n");
  lines.forEach((line, index) => {
    const trimmed = line.trim();
    if (trimmed.startsWith("//") || trimmed.startsWith("*") || trimmed.startsWith("/*")) return;
    if (hanPattern.test(line)) leftovers.push(`${relative(ROOT, file)}:${index + 1}`);
  });
}
if (leftovers.length) problems.push(`Chinese literals outside i18n: ${leftovers.slice(0, 20).join(", ")}`);

if (problems.length) {
  console.error("i18n check failed:");
  for (const problem of problems) console.error(`  - ${problem}`);
  process.exit(1);
}

console.log(`i18n check passed: ${zh.length} keys in zh-CN and en-US, no Chinese literals outside the catalogues.`);
