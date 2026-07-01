// cli/rem-cmd.js
import fs from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { toKebabCase } from "../core/naming.js";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const rootDir = path.join(__dirname, "..");
const commandsDir = path.join(rootDir, "commands");

const input = process.argv[2];

if (!input) {
  console.log("Usage:");
  console.log("npm run rem:cmd Ping");
  console.log("npm run rem:cmd info/Ping");
  process.exit(1);
}

function normalizeTarget(target) {
  const normalized = target.replace(/\\/g, "/").replace(/^\/+|\/+$/g, "");
  const segments = normalized.split("/").filter(Boolean);

  if (segments.length === 0) {
    return null;
  }

  const fileSegment = segments.pop();
  const folders = segments.map((segment) => toKebabCase(segment));
  const fileName = toKebabCase(fileSegment).replace(/\.js$/i, "") + ".js";

  return path.join(commandsDir, ...folders, fileName);
}

async function removeEmptyParents(startPath) {
  let current = path.dirname(startPath);

  while (current.startsWith(commandsDir) && current !== commandsDir) {
    const entries = await fs.readdir(current, { withFileTypes: true });
    if (entries.length > 0) break;

    await fs.rmdir(current);
    current = path.dirname(current);
  }
}

const targetFile = normalizeTarget(input);

if (!targetFile) {
  console.log("Target tidak valid.");
  process.exit(1);
}

try {
  const stat = await fs.stat(targetFile);

  if (!stat.isFile()) {
    console.log("Target bukan file command.");
    process.exit(1);
  }

  await fs.unlink(targetFile);
  await removeEmptyParents(targetFile);

  console.log("✓ Command berhasil dihapus");
  console.log(`→ ${path.relative(rootDir, targetFile)}`);
} catch (error) {
  if (error.code === "ENOENT") {
    console.log("Command tidak ditemukan:");
    console.log(`→ ${path.relative(rootDir, targetFile)}`);
    process.exit(1);
  }

  throw error;
}
