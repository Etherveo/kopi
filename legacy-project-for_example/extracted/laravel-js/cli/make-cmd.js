// cli/make-cmd.js
import fs from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { toKebabCase, toDisplayName } from "../core/naming.js";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const rootDir = path.join(__dirname, "..");
const commandsDir = path.join(rootDir, "commands");

const input = process.argv[2];

if (!input) {
  console.log("Usage:");
  console.log("npm run make:cmd Ping");
  console.log("npm run make:cmd info/Ping");
  process.exit(1);
}

const normalizedInput = input.replace(/\\/g, "/").replace(/^\/+|\/+$/g, "");
const segments = normalizedInput.split("/").filter(Boolean);

if (segments.length === 0) {
  console.log("Input command tidak valid.");
  process.exit(1);
}

const rawFileName = segments.pop();
const nestedFolders = segments.map((segment) => toKebabCase(segment));
const fileName = `${toKebabCase(rawFileName)}.js`;

const targetDir = path.join(commandsDir, ...nestedFolders);
const outputFile = path.join(targetDir, fileName);

await fs.mkdir(targetDir, { recursive: true });

try {
  await fs.access(outputFile);
  console.log("Command sudah ada:");
  console.log(outputFile);
  process.exit(1);
} catch {}

const commandName = toDisplayName(rawFileName);

const content = `export const COMMAND_NAME = ${JSON.stringify(commandName)};
export const COMMAND_DESCRIPTION = "";

export async function run({ log }) {
  log(${JSON.stringify(`${rawFileName} berjalan`)});
}
`;

await fs.writeFile(outputFile, content, "utf8");

console.log("✓ Command berhasil dibuat");
console.log(`→ ${path.relative(rootDir, outputFile)}`);
