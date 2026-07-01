export const COMMAND_NAME = "Hello World";
export const COMMAND_DESCRIPTION = "Contoh command pertama";

export async function run({ prompt, log }) {
  const name = await prompt("Masukkan nama: ");
  log("");
  log(`Halo ${name}`);
}
