import fs from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

const rootDir = path.resolve(__dirname, "..");
const templateFile = "";

const input = process.argv[2];

if (!input) {
    console.log("Usage:");
    console.log("npm run make:file fileName");
    console.log("npm run make:file fileName.js");
    console.log("npm run make:file folderName/fileName");
    console.log("npm run make:file folderName/fileName.js");
    process.exit(1);
}

function parseTarget(inputPath) {
    const normalized = inputPath.trim().replace(/\\/g, "/").replace(/^\/+/, "");

    const parts = normalized.split("/").filter(Boolean);
    const lastPart = parts.pop();

    if (!lastPart || lastPart === "." || lastPart === "..") {
        throw new Error("Nama file tidak valid");
    }

    // Regex untuk ambil ekstensi di akhir nama file
    // Contoh:
    // fileName      -> base: fileName, ext: .js
    // fileName.ts   -> base: fileName, ext: .ts
    // file.min.js   -> base: file.min, ext: .js
    const match = lastPart.match(/^(.*?)(\.[^.\\/]+)?$/);

    if (!match) {
        throw new Error("Nama file tidak valid");
    }

    const baseName = match[1];
    const ext = match[2] || ".js";

    return {
        dirParts: parts,
        fileName: `${baseName}${ext}`,
    };
}

function assertInsideRoot(targetPath) {
    const relative = path.relative(rootDir, targetPath);

    if (
        relative.startsWith("..") ||
        path.isAbsolute(relative)
    ) {
        throw new Error("Path keluar dari root project, ditolak");
    }
}

const { dirParts, fileName } = parseTarget(input);

const outputFile = path.resolve(
    rootDir,
    ...dirParts,
    fileName
);

assertInsideRoot(outputFile);

try {
    await fs.access(outputFile);
    console.log("File sudah ada:");
    console.log(path.relative(rootDir, outputFile));
    process.exit(1);
} catch {}

await fs.mkdir(path.dirname(outputFile), { recursive: true });

const template = "";

const commandName = path.basename(fileName, path.extname(fileName));

const finalContent = template.replaceAll(
    "{{COMMAND_NAME}}",
    commandName
);

await fs.writeFile(outputFile, finalContent);

console.log("✓ File berhasil dibuat");
console.log(`→ ${path.relative(rootDir, outputFile)}`);