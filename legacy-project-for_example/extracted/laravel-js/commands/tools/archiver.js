import fs from "fs/promises";
import path from "path";
import os from "os";
import { spawn } from "child_process";

export const COMMAND_NAME = "Archiver";
export const COMMAND_DESCRIPTION = "Membuat archive ZIP project dengan mode penuh, pengecualian, atau folder tertentu.";

const PROJECT_ROOT = process.cwd();
const OUTPUT_DIR = path.join(os.homedir(), "storage", "downloads", "laravel-js", "src", "archiver");

function toPosix(p) {
  return p.split(path.sep).join("/");
}

function joinRel(base, name) {
  return base ? `${base}/${name}` : name;
}

function isUnder(fileRel, targetRel) {
  return fileRel === targetRel || fileRel.startsWith(`${targetRel}/`);
}

function isNodeModulesPath(relPath) {
  return relPath.split("/").includes("node_modules");
}

function sanitizeName(name) {
  return String(name)
    .replace(/[\\/:*?"<>|]+/g, "_")
    .replace(/\s+/g, " ")
    .trim()
    .replace(/\.+$/g, "") || "archive";
}

function timestamp() {
  const d = new Date();
  const pad = (n) => String(n).padStart(2, "0");
  return `${d.getFullYear()}${pad(d.getMonth() + 1)}${pad(d.getDate())}-${pad(d.getHours())}${pad(d.getMinutes())}${pad(d.getSeconds())}`;
}

async function ensureDir(dir) {
  await fs.mkdir(dir, { recursive: true });
}

async function collectTree(absDir, relDir = "") {
  const entries = await fs.readdir(absDir, { withFileTypes: true });
  const files = [];
  const dirs = [];

  for (const entry of entries) {
    if (entry.name === "node_modules") continue;

    const nextRel = joinRel(relDir, entry.name);
    const nextAbs = path.join(absDir, entry.name);

    if (entry.isDirectory()) {
      dirs.push(nextRel);
      const child = await collectTree(nextAbs, nextRel);
      files.push(...child.files);
      dirs.push(...child.dirs);
    } else if (entry.isFile()) {
      files.push(nextRel);
    }
  }

  return { files, dirs };
}

async function listDirsAt(absDir) {
  const entries = await fs.readdir(absDir, { withFileTypes: true });
  return entries
    .filter((e) => e.isDirectory() && e.name !== "node_modules")
    .map((e) => e.name)
    .sort((a, b) => a.localeCompare(b));
}

function runZip(outputPath, files, log) {
  return new Promise((resolve, reject) => {
    const child = spawn("zip", ["-q", outputPath, "-@"], {
      cwd: PROJECT_ROOT,
      stdio: ["pipe", "inherit", "pipe"],
    });

    let stderr = "";

    child.stderr.on("data", (d) => {
      stderr += d.toString();
    });

    child.on("error", reject);

    child.on("close", (code) => {
      if (code === 0) return resolve();
      reject(new Error(stderr || `zip keluar dengan kode ${code}`));
    });

    child.stdin.write(files.join("\n") + "\n");
    child.stdin.end();
  });
}

function archiveName(label) {
  return sanitizeName(`laravel-js_${label}_${timestamp()}.zip`);
}

async function archiveWithFiles(files, label, log) {
  await ensureDir(OUTPUT_DIR);

  const filtered = files
    .map(toPosix)
    .filter((p) => p && !isNodeModulesPath(p))
    .sort((a, b) => a.localeCompare(b));

  if (!filtered.length) {
    throw new Error("Tidak ada file yang bisa diarsipkan.");
  }

  const outputPath = path.join(OUTPUT_DIR, archiveName(label));
  await runZip(outputPath, filtered, log);

  log("");
  log(`Selesai.`);
  log(`Hasil: ${outputPath}`);
}

async function chooseFolderInteractive(prompt, log) {
  let currentRel = "";

  while (true) {
    const currentAbs = currentRel ? path.join(PROJECT_ROOT, currentRel) : PROJECT_ROOT;
    const folders = await listDirsAt(currentAbs);

    log("");
    log("=== PILIH FOLDER ===");
    log(`Lokasi: ${currentRel || "[ROOT]"}`);
    log("0  = kembali");
    log("00 = ke root");
    log("y  = pilih folder ini");

    if (folders.length) {
      log("");
      folders.forEach((folder, idx) => {
        log(`${idx + 1}. ${folder}`);
      });
    } else {
      log("(Tidak ada folder di sini)");
    }

    const input = String(await prompt("Pilih: ")).trim().toLowerCase();

    if (input === "y") return currentRel;
    if (input === "00") {
      currentRel = "";
      continue;
    }
    if (input === "0") {
      if (!currentRel) {
        log("Sudah di root.");
        continue;
      }
      currentRel = currentRel.split("/").slice(0, -1).join("/");
      continue;
    }

    const picked = Number(input);
    if (Number.isInteger(picked) && picked >= 1 && picked <= folders.length) {
      currentRel = joinRel(currentRel, folders[picked - 1]);
      continue;
    }

    log("Input tidak valid.");
  }
}

export async function run({ prompt, log }) {
  try {
    log("");
    log("=== ARCHIVER ===");
    log("1. Archive seluruh project (kecuali node_modules)");
    log("2. Archive seluruh project, kecuali folder/file spesifik");
    log("3. Archive hanya folder tertentu");

    const mode = String(await prompt("Pilihan: ")).trim();

    if (mode === "1") {
      const tree = await collectTree(PROJECT_ROOT);
      await archiveWithFiles(tree.files, "full", log);
      return;
    }

    if (mode === "2") {
      const tree = await collectTree(PROJECT_ROOT);
      const allPaths = [...new Set([...tree.files, ...tree.dirs])]
        .map(toPosix)
        .filter((p) => p && !isNodeModulesPath(p));

      const exclusions = new Set();

      while (true) {
        const term = String(await prompt("Masukkan nama folder/file yang mau dikecualikan: ")).trim();

        if (!term) {
          log("Nama tidak boleh kosong.");
          continue;
        }

        const q = term.toLowerCase();
        const matches = allPaths.filter((p) => p.toLowerCase().includes(q));

        if (!matches.length) {
          log("Tidak ditemukan. Silakan masukkan nama lain.");
          continue;
        }

        log("");
        log("Hasil cocok:");
        matches.slice(0, 20).forEach((m, i) => {
          log(`${i + 1}. ${m}`);
        });
        if (matches.length > 20) {
          log(`... dan ${matches.length - 20} hasil lainnya`);
        }

        for (const m of matches) exclusions.add(m);

        const again = String(await prompt("Ada lagi? (y/n): ")).trim().toLowerCase();
        if (again !== "y") break;
      }

      const filteredFiles = tree.files.filter((fileRel) => {
        if (isNodeModulesPath(fileRel)) return false;
        for (const ex of exclusions) {
          if (isUnder(fileRel, ex)) return false;
        }
        return true;
      });

      await archiveWithFiles(filteredFiles, "exclude", log);
      return;
    }

    if (mode === "3") {
      const selectedRel = await chooseFolderInteractive(prompt, log);
      const selectedAbs = selectedRel ? path.join(PROJECT_ROOT, selectedRel) : PROJECT_ROOT;

      const tree = await collectTree(selectedAbs, selectedRel);
      await archiveWithFiles(tree.files, selectedRel ? `folder_${selectedRel.replace(/[\\/]+/g, "_")}` : "root", log);
      return;
    }

    log("Pilihan tidak dikenal.");
  } catch (err) {
    log("");
    log("Gagal membuat archive:");
    log(err?.message || String(err));
  }
}
