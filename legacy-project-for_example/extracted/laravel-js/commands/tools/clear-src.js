import fs from "fs/promises";
import path from "path";

export const COMMAND_NAME = "Clear Src";
export const COMMAND_DESCRIPTION = "Menghapus isi folder di dalam src/ dengan navigasi aman dan opsi rekursif.";

const PROJECT_ROOT = process.cwd();
const SRC_ROOT = path.join(PROJECT_ROOT, "src");

function toPosix(p) {
  return p.split(path.sep).join("/");
}

function joinRel(base, name) {
  return base ? `${base}/${name}` : name;
}

function normalizeInput(value) {
  return String(value ?? "").trim();
}

function isValidChildPath(baseAbs, childAbs) {
  const base = path.resolve(baseAbs) + path.sep;
  const child = path.resolve(childAbs);
  return child === path.resolve(baseAbs) || child.startsWith(base);
}

async function ensureSrcRootExists() {
  const stat = await fs.stat(SRC_ROOT).catch(() => null);
  if (!stat || !stat.isDirectory()) {
    throw new Error(`Folder src/ tidak ditemukan di: ${SRC_ROOT}`);
  }
}

async function safeRealPath(targetAbs) {
  const real = await fs.realpath(targetAbs);
  const srcReal = await fs.realpath(SRC_ROOT);

  const srcPrefix = srcReal.endsWith(path.sep) ? srcReal : srcReal + path.sep;
  if (real !== srcReal && !real.startsWith(srcPrefix)) {
    throw new Error("Target berada di luar src/. Operasi dibatalkan.");
  }

  return real;
}

async function listDirsAt(absDir) {
  const entries = await fs.readdir(absDir, { withFileTypes: true });
  return entries
    .filter((e) => e.isDirectory())
    .map((e) => e.name)
    .sort((a, b) => a.localeCompare(b));
}

async function listEntriesAt(absDir) {
  const entries = await fs.readdir(absDir, { withFileTypes: true });
  return entries.sort((a, b) => a.name.localeCompare(b.name));
}

async function chooseFolderInteractive(prompt, log) {
  let currentRel = "";

  while (true) {
    const currentAbs = currentRel ? path.join(SRC_ROOT, currentRel) : SRC_ROOT;
    const folders = await listDirsAt(currentAbs);

    log("");
    log("=== PILIH FOLDER DI src/ ===");
    log(`Lokasi: ${currentRel || "[ROOT src]"}`);
    log("0  = kembali");
    log("00 = ke root src/");
    log("y  = pilih folder ini");

    if (folders.length) {
      log("");
      folders.forEach((folder, idx) => {
        log(`${idx + 1}. ${folder}`);
      });
    } else {
      log("(Tidak ada folder di sini)");
    }

    const input = normalizeInput(await prompt("Pilih: ")).toLowerCase();

    if (input === "y") return currentRel;

    if (input === "00") {
      currentRel = "";
      continue;
    }

    if (input === "0") {
      if (!currentRel) {
        log("Sudah di root src/.");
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

function parseConfirmation(input) {
  const text = normalizeInput(input).toLowerCase();
  const isYes = /^y(\s|$)/.test(text);
  const recursive = /\s-r(\s|$)|\b-recursive\b/.test(text);
  return { isYes, recursive };
}

async function removeChildren(targetAbs, recursive, log) {
  const entries = await listEntriesAt(targetAbs);

  if (!entries.length) {
    log("Folder sudah kosong.");
    return 0;
  }

  let removed = 0;

  for (const entry of entries) {
    const childAbs = path.join(targetAbs, entry.name);

    if (!isValidChildPath(SRC_ROOT, childAbs)) {
      log(`Lewati path berbahaya: ${toPosix(childAbs)}`);
      continue;
    }

    if (entry.isDirectory()) {
      if (!recursive) {
        log(`Lewati folder (butuh -r): ${entry.name}`);
        continue;
      }
      await fs.rm(childAbs, { recursive: true, force: true });
      removed++;
      log(`Dihapus folder: ${entry.name}`);
    } else {
      await fs.rm(childAbs, { force: true });
      removed++;
      log(`Dihapus file: ${entry.name}`);
    }
  }

  return removed;
}

export async function run({ prompt, log }) {
  try {
    await ensureSrcRootExists();

    log("");
    log("=== CLEAR SRC ===");
    log("Pilih folder di dalam src/ lalu kosongkan isinya.");
    log("Konfirmasi hapus rekursif: ketik `y -r`");
    log("Contoh: `y` = hapus file langsung, `y -r` = hapus isi folder beserta subfolder");

    const selectedRel = await chooseFolderInteractive(prompt, log);
    const selectedAbs = selectedRel ? path.join(SRC_ROOT, selectedRel) : SRC_ROOT;

    const resolvedTarget = await safeRealPath(selectedAbs);

    log("");
    log(`Target terpilih: ${selectedRel || "[ROOT src]"}`);
    log(`Path: ${resolvedTarget}`);
    log("");
    log("Perhatian: folder yang dipilih tidak akan dihapus, hanya isinya.");

    const confirm = parseConfirmation(await prompt('Konfirmasi hapus? ketik "y" atau "y -r": '));

    if (!confirm.isYes) {
      log("Dibatalkan.");
      return;
    }

    const removed = await removeChildren(resolvedTarget, confirm.recursive, log);

    log("");
    log(`Selesai. Total item dihapus: ${removed}`);
    if (!confirm.recursive) {
      log("Catatan: folder tidak rekursif dilewati.");
    }
  } catch (err) {
    log("");
    log("Gagal membersihkan src:");
    log(err?.message || String(err));
  }
}
