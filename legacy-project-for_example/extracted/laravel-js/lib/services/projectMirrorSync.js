// this is entry baseline for beginning

import fs from "fs/promises";
import path from "path";
import os from "os";

const LOCAL_ROOT = path.join(os.homedir(), "laravel-js");
const BACKUP_ROOT = path.join(os.homedir(), "storage", "downloads", "y", "laravel-js");

const EXCLUDED_DIRS = new Set(["node_modules", ".git"]);

function joinRel(base, name) {
  return base ? `${base}/${name}` : name;
}

function normalizeRel(rel) {
  return rel.split(path.sep).join("/");
}

function isNodeExcluded(rel) {
  return rel.split("/").some((p) => EXCLUDED_DIRS.has(p));
}

async function safeStat(target) {
  try {
    return await fs.stat(target);
  } catch {
    return null;
  }
}

async function ensureDir(dir) {
  await fs.mkdir(dir, { recursive: true });
}

async function scanTree(root) {
  const files = new Map();
  const dirs = new Set();

  async function walk(rel = "") {
    const abs = rel ? path.join(root, rel) : root;
    const entries = await fs.readdir(abs, { withFileTypes: true }).catch(() => []);

    for (const entry of entries) {
      if (entry.isDirectory() && EXCLUDED_DIRS.has(entry.name)) continue;

      const nextRel = normalizeRel(joinRel(rel, entry.name));
      const nextAbs = path.join(root, nextRel);

      if (entry.isDirectory()) {
        dirs.add(nextRel);
        await walk(nextRel);
      } else if (entry.isFile()) {
        const st = await safeStat(nextAbs);
        if (!st) continue;
        files.set(nextRel, { mtimeMs: st.mtimeMs, size: st.size });
      }
    }
  }

  await walk("");
  return { files, dirs };
}

async function copyFilePreserveMtime(srcRoot, dstRoot, rel, sourceInfo) {
  const srcAbs = path.join(srcRoot, rel);
  const dstAbs = path.join(dstRoot, rel);

  await ensureDir(path.dirname(dstAbs));
  await fs.copyFile(srcAbs, dstAbs);

  const mtime = new Date(sourceInfo.mtimeMs);
  await fs.utimes(dstAbs, mtime, mtime).catch(() => {});
}

async function copyDir(dstRoot, rel) {
  const dstAbs = path.join(dstRoot, rel);
  await ensureDir(dstAbs);
}

async function removePath(root, rel) {
  const abs = path.join(root, rel);
  await fs.rm(abs, { recursive: true, force: true });
}

function getType(info, rel) {
  if (info.files.has(rel)) return "file";
  if (info.dirs.has(rel)) return "dir";
  return null;
}

function isUnder(fileRel, targetRel) {
  return fileRel === targetRel || fileRel.startsWith(`${targetRel}/`);
}

async function bootstrapLocalToBackup(log) {
  await ensureDir(LOCAL_ROOT);
  await ensureDir(BACKUP_ROOT);

  const local = await scanTree(LOCAL_ROOT);
  const backup = await scanTree(BACKUP_ROOT);

  for (const dir of [...local.dirs].sort((a, b) => a.localeCompare(b))) {
    await copyDir(BACKUP_ROOT, dir);
  }

  for (const [rel, info] of [...local.files.entries()].sort((a, b) => a[0].localeCompare(b[0]))) {
    if (isNodeExcluded(rel)) continue;
    await copyFilePreserveMtime(LOCAL_ROOT, BACKUP_ROOT, rel, info);
  }

  for (const rel of [...backup.files.keys()].sort((a, b) => b.localeCompare(a))) {
    if (isNodeExcluded(rel)) continue;
    if (!local.files.has(rel)) {
      await removePath(BACKUP_ROOT, rel);
    }
  }

  for (const rel of [...backup.dirs].sort((a, b) => b.localeCompare(a))) {
    if (isNodeExcluded(rel)) continue;
    if (!local.dirs.has(rel)) {
      await removePath(BACKUP_ROOT, rel);
    }
  }

  log?.("[mirror] bootstrap selesai: lokal -> storage");
}

function buildOps(prevA, prevB, curA, curB) {
  const all = new Set([
    ...curA.files.keys(),
    ...curA.dirs,
    ...curB.files.keys(),
    ...curB.dirs,
  ]);

  const ops = [];

  for (const rel of [...all].sort((a, b) => a.localeCompare(b))) {
    if (isNodeExcluded(rel)) continue;

    const aType = getType(curA, rel);
    const bType = getType(curB, rel);

    const prevHasA = prevA ? (prevA.files.has(rel) || prevA.dirs.has(rel)) : false;
    const prevHasB = prevB ? (prevB.files.has(rel) || prevB.dirs.has(rel)) : false;

    if (aType && bType) {
      if (aType === "dir" && bType === "dir") continue;

      if (aType === "file" && bType === "file") {
        const aInfo = curA.files.get(rel);
        const bInfo = curB.files.get(rel);

        const sameSize = aInfo.size === bInfo.size;
        const closeTime = Math.abs(aInfo.mtimeMs - bInfo.mtimeMs) < 1000;

        if (sameSize && closeTime) continue;

        if (aInfo.mtimeMs >= bInfo.mtimeMs) {
          ops.push({ kind: "copyFile", from: "A", rel });
        } else {
          ops.push({ kind: "copyFile", from: "B", rel });
        }
        continue;
      }

      if (aType === "file" && bType === "dir") {
        ops.push({ kind: "copyFile", from: "A", rel, replaceTarget: true });
      } else if (aType === "dir" && bType === "file") {
        ops.push({ kind: "copyFile", from: "B", rel, replaceTarget: true });
      }
      continue;
    }

    if (aType && !bType) {
      if (prevHasA && prevHasB) {
        ops.push({ kind: "delete", root: "A", rel });
      } else {
        ops.push({ kind: aType === "file" ? "copyFile" : "copyDir", from: "A", rel });
      }
      continue;
    }

    if (!aType && bType) {
      if (prevHasA && prevHasB) {
        ops.push({ kind: "delete", root: "B", rel });
      } else {
        ops.push({ kind: bType === "file" ? "copyFile" : "copyDir", from: "B", rel });
      }
    }
  }

  return ops;
}

async function applyOps(ops, log) {
  for (const op of ops) {
    if (op.kind === "delete") {
      if (op.root === "A") {
        await removePath(LOCAL_ROOT, op.rel);
      } else {
        await removePath(BACKUP_ROOT, op.rel);
      }
      log?.(`[mirror] delete ${op.root}: ${op.rel}`);
      continue;
    }

    if (op.kind === "copyDir") {
      if (op.from === "A") {
        await copyDir(BACKUP_ROOT, op.rel);
        log?.(`[mirror] mkdir B: ${op.rel}`);
      } else {
        await copyDir(LOCAL_ROOT, op.rel);
        log?.(`[mirror] mkdir A: ${op.rel}`);
      }
      continue;
    }

    if (op.kind === "copyFile") {
      if (op.from === "A") {
        const srcInfo = (await scanTree(LOCAL_ROOT)).files.get(op.rel);
        if (!srcInfo) continue;
        await copyFilePreserveMtime(LOCAL_ROOT, BACKUP_ROOT, op.rel, srcInfo);
        log?.(`[mirror] A -> B: ${op.rel}`);
      } else {
        const srcInfo = (await scanTree(BACKUP_ROOT)).files.get(op.rel);
        if (!srcInfo) continue;
        await copyFilePreserveMtime(BACKUP_ROOT, LOCAL_ROOT, op.rel, srcInfo);
        log?.(`[mirror] B -> A: ${op.rel}`);
      }
    }
  }
}

export function startProjectMirrorSync({
  intervalMs = 1200,
  log = console.log,
  bootstrapFromLocal = true,
} = {}) {
  let stopped = false;
  let busy = false;
  let firstRun = true;
  let prevA = null;
  let prevB = null;
  let timer = null;

  async function tick() {
    if (stopped || busy) return;
    busy = true;

    try {
      await ensureDir(LOCAL_ROOT);
      await ensureDir(BACKUP_ROOT);

      if (firstRun && bootstrapFromLocal) {
        await bootstrapLocalToBackup(log);
        prevA = await scanTree(LOCAL_ROOT);
        prevB = await scanTree(BACKUP_ROOT);
        firstRun = false;
        return;
      }

      const curA = await scanTree(LOCAL_ROOT);
      const curB = await scanTree(BACKUP_ROOT);

      const ops = buildOps(firstRun ? null : prevA, firstRun ? null : prevB, curA, curB);

      if (ops.length) {
        log?.(`[mirror] sync ${ops.length} perubahan...`);
        await applyOps(ops, log);
        prevA = await scanTree(LOCAL_ROOT);
        prevB = await scanTree(BACKUP_ROOT);
      } else {
        prevA = curA;
        prevB = curB;
      }

      firstRun = false;
    } catch (err) {
      log?.(`[mirror] error: ${err?.message || String(err)}`);
    } finally {
      busy = false;
    }
  }

  timer = setInterval(tick, intervalMs);
  tick();

  return function stop() {
    stopped = true;
    if (timer) clearInterval(timer);
  };
}
