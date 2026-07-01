// app.js
import fs from "node:fs/promises";
import path from "node:path";
import process from "node:process";
import readline from "node:readline/promises";
import { fileURLToPath, pathToFileURL } from "node:url";
import { toDisplayName } from "./core/naming.js";
import { startProjectMirrorSync } from "./lib/services/projectMirrorSync.js";

const stopMirror = startProjectMirrorSync({
  intervalMs: 1000,
  log: (msg) => console.log(msg),
  bootstrapFromLocal: true,
});

process.on("SIGINT", () => {
  stopMirror();
  process.exit(0);
});

process.on("SIGTERM", () => {
  stopMirror();
  process.exit(0);
});

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const COMMANDS_DIR = path.join(__dirname, "commands");

const dirHasCommandCache = new Map();

function normalizeLabel(value, fallback) {
  if (typeof value !== "string") return fallback;
  const trimmed = value.trim();
  if (!trimmed) return fallback;
  if (trimmed.includes("{{") || trimmed.includes("}}")) return fallback;
  return trimmed;
}

function getDirFromParts(parts = []) {
  return path.join(COMMANDS_DIR, ...parts);
}

function formatBreadcrumb(parts = []) {
  return parts.length ? `commands/${parts.join("/")}` : "commands";
}

async function directoryHasCommands(dirPath) {
  if (dirHasCommandCache.has(dirPath)) {
    return dirHasCommandCache.get(dirPath);
  }

  let entries = [];
  try {
    entries = await fs.readdir(dirPath, { withFileTypes: true });
  } catch {
    dirHasCommandCache.set(dirPath, false);
    return false;
  }

  for (const entry of entries) {
    const fullPath = path.join(dirPath, entry.name);

    if (entry.isFile() && entry.name.endsWith(".js") && entry.name !== "index.js") {
      dirHasCommandCache.set(dirPath, true);
      return true;
    }

    if (entry.isDirectory()) {
      const childHasCommands = await directoryHasCommands(fullPath);
      if (childHasCommands) {
        dirHasCommandCache.set(dirPath, true);
        return true;
      }
    }
  }

  dirHasCommandCache.set(dirPath, false);
  return false;
}

async function readDirectorySnapshot(dirPath) {
  let entries = [];

  try {
    entries = await fs.readdir(dirPath, { withFileTypes: true });
  } catch (error) {
    if (error.code === "ENOENT") {
      return { files: [], folders: [] };
    }
    throw error;
  }

  const files = entries
    .filter((entry) => entry.isFile() && entry.name.endsWith(".js") && entry.name !== "index.js")
    .map((entry) => entry.name)
    .sort((a, b) => a.localeCompare(b));

  const folderChecks = entries
    .filter((entry) => entry.isDirectory())
    .map(async (entry) => {
      const fullPath = path.join(dirPath, entry.name);
      const hasCommands = await directoryHasCommands(fullPath);
      return hasCommands ? entry.name : null;
    });

  const folders = (await Promise.all(folderChecks))
    .filter(Boolean)
    .sort((a, b) => a.localeCompare(b));

  return { files, folders };
}

async function loadCommandModule(fullPath) {
  const stat = await fs.stat(fullPath);
  const moduleUrl = `${pathToFileURL(fullPath).href}?v=${stat.mtimeMs}`;
  const mod = await import(moduleUrl);

  const exported = mod.default ?? mod;
  const handler =
    typeof exported === "function"
      ? exported
      : typeof exported.run === "function"
        ? exported.run
        : typeof mod.run === "function"
          ? mod.run
          : null;

  if (typeof handler !== "function") {
    return null;
  }

  const fileName = path.basename(fullPath, ".js");

  const name = normalizeLabel(
    exported.name ?? mod.COMMAND_NAME ?? exported.COMMAND_NAME,
    toDisplayName(fileName)
  );

  const description = normalizeLabel(
    exported.description ?? mod.COMMAND_DESCRIPTION ?? exported.COMMAND_DESCRIPTION,
    ""
  );

  return {
    key: fileName,
    name,
    description,
    handler,
  };
}

async function loadCommandsInDir(dirPath) {
  const snapshot = await readDirectorySnapshot(dirPath);
  const commands = [];

  for (const fileName of snapshot.files) {
    const fullPath = path.join(dirPath, fileName);

    try {
      const command = await loadCommandModule(fullPath);
      if (command) commands.push(command);
    } catch (error) {
      console.error(`Gagal memuat command "${fileName}":`, error.message);
    }
  }

  return { commands, folders: snapshot.folders };
}

function printRootMenu(commands, folders) {
  console.clear();
  console.log("=== MENU ===");
  console.log(`Lokasi: ${formatBreadcrumb([])}`);
  console.log("");

  if (commands.length === 0 && folders.length === 0) {
    console.log("Belum ada command di folder /commands");
    console.log("Buat file command pertama, lalu jalankan lagi.");
    console.log("0. Exit");
    return;
  }

  commands.forEach((command, index) => {
    const line = `${index + 1}. ${command.name}`;
    console.log(command.description ? `${line} - ${command.description}` : line);
  });

  if (folders.length > 0) {
    console.log("00. Buka menu lainnya");
  }

  console.log("0. Exit");
}

function printCategoryMenu(parts, folders) {
  console.clear();
  console.log("=== MENU KATEGORI ===");
  console.log(`Lokasi: ${formatBreadcrumb(parts)}`);
  console.log("");

  if (folders.length === 0) {
    console.log("Folder ini belum punya subfolder.");
    console.log("0. Back");
    console.log("esc. Kembali ke root");
    return;
  }

  folders.forEach((folder, index) => {
    console.log(`${index + 1}. ${toDisplayName(folder)}`);
  });

  console.log("");
  console.log("0. Back");
  console.log("esc. Kembali ke root");
}

function printFolderMenu(parts, commands, folders) {
  console.clear();
  console.log("=== MENU COMMAND ===");
  console.log(`Lokasi: ${formatBreadcrumb(parts)}`);
  console.log("");

  if (commands.length === 0) {
    console.log("Folder ini belum berisi command.");
  } else {
    commands.forEach((command, index) => {
      const line = `${index + 1}. ${command.name}`;
      console.log(command.description ? `${line} - ${command.description}` : line);
    });
  }

  if (folders.length > 0) {
    console.log("");
    console.log("00. Buka menu lainnya");
  }

  console.log("0. Back");
  console.log("esc. Kembali ke root");
}

async function runCommand(command, context) {
  try {
    await command.handler(context);
  } catch (error) {
    console.error("\nTerjadi error saat menjalankan command:");
    console.error(error);
  }
}

function findCommandByInput(commands, input) {
  if (/^\d+$/.test(input)) {
    const index = Number(input) - 1;
    return commands[index] ?? null;
  }

  return (
    commands.find(
      (command) =>
        command.key.toLowerCase() === input.toLowerCase() ||
        command.name.toLowerCase() === input.toLowerCase()
    ) ?? null
  );
}

function findFolderByInput(folders, input) {
  if (/^\d+$/.test(input)) {
    const index = Number(input) - 1;
    return folders[index] ?? null;
  }

  return (
    folders.find(
      (folder) =>
        folder.toLowerCase() === input.toLowerCase() ||
        toDisplayName(folder).toLowerCase() === input.toLowerCase()
    ) ?? null
  );
}

async function main() {
  const rl = readline.createInterface({
    input: process.stdin,
    output: process.stdout,
  });

  const context = {
    rl,
    prompt: (question) => rl.question(question),
    log: (...args) => console.log(...args),
  };

  const stack = [
    {
      mode: "root",
      parts: [],
    },
  ];

  try {
    while (true) {
      const current = stack[stack.length - 1];
      const dirPath = getDirFromParts(current.parts);
      const { commands, folders } = await loadCommandsInDir(dirPath);

      if (current.mode === "root") {
        printRootMenu(commands, folders);
      } else if (current.mode === "categories") {
        printCategoryMenu(current.parts, folders);
      } else {
        printFolderMenu(current.parts, commands, folders);
      }

      const input = (await rl.question("\nPilih menu: ")).trim();

      if (input.toLowerCase() === "esc") {
        stack.length = 1;
        continue;
      }

      if (current.mode === "root") {
        if (input === "0") {
          console.log("Bye!");
          break;
        }

        if (input === "00") {
          if (folders.length === 0) {
            console.log("Tidak ada folder menu lain.");
            await rl.question("Tekan Enter untuk lanjut...");
            continue;
          }

          stack.push({
            mode: "categories",
            parts: [],
          });

          continue;
        }

        const selectedCommand = findCommandByInput(commands, input);

        if (!selectedCommand) {
          console.log("Menu tidak valid.");
          await rl.question("Tekan Enter untuk lanjut...");
          continue;
        }

        await runCommand(selectedCommand, {
          ...context,
          cwd: dirPath,
          commandPath: path.join(dirPath, `${selectedCommand.key}.js`),
        });

        await rl.question("\nTekan Enter untuk kembali ke menu...");
        continue;
      }

      if (current.mode === "categories") {
        if (input === "0") {
          stack.pop();
          continue;
        }

        const selectedFolder = findFolderByInput(folders, input);

        if (!selectedFolder) {
          console.log("Menu tidak valid.");
          await rl.question("Tekan Enter untuk lanjut...");
          continue;
        }

        stack.push({
          mode: "folder",
          parts: [...current.parts, selectedFolder],
        });

        continue;
      }

      if (current.mode === "folder") {
        if (input === "0") {
          stack.pop();
          continue;
        }

        if (input === "00") {
          if (folders.length === 0) {
            console.log("Tidak ada folder menu lain.");
            await rl.question("Tekan Enter untuk lanjut...");
            continue;
          }

          stack.push({
            mode: "categories",
            parts: [...current.parts],
          });

          continue;
        }

        const selectedCommand = findCommandByInput(commands, input);

        if (!selectedCommand) {
          console.log("Menu tidak valid.");
          await rl.question("Tekan Enter untuk lanjut...");
          continue;
        }

        await runCommand(selectedCommand, {
          ...context,
          cwd: dirPath,
          commandPath: path.join(dirPath, `${selectedCommand.key}.js`),
        });

        await rl.question("\nTekan Enter untuk kembali ke menu...");
      }
    }
  } finally {
    rl.close();
  }
}

const isMain = process.argv[1] && path.resolve(process.argv[1]) === __filename;

if (isMain) {
  main().catch((error) => {
    console.error("Fatal error:", error);
    process.exit(1);
  });
}
