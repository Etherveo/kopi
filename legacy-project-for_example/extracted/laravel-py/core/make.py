from pathlib import Path


BASE_COMMAND_DIR = Path("commands")


COMMAND_TEMPLATE = '''COMMAND_NAME = "{command_name}"

def run():
    print("{upper_name}")
'''


def make_command(path: str) -> None:
    """
    Create command file like:
    make:command admin/tools/ping
    """

    path = path.strip().replace("\\", "/")

    if not path:
        print("Path command kosong")
        return

    # Hilangkan .py kalau user nulis
    if path.endswith(".py"):
        path = path[:-3]

    full_path = BASE_COMMAND_DIR / f"{path}.py"

    # Buat folder otomatis
    full_path.parent.mkdir(parents=True, exist_ok=True)

    # Auto create __init__.py
    current = BASE_COMMAND_DIR

    for part in Path(path).parts[:-1]:

        current = current / part

        init_file = current / "__init__.py"

        if not init_file.exists():
            init_file.write_text("", encoding="utf-8")

    # Cegah overwrite
    if full_path.exists():
        print(f"Command sudah ada: {full_path}")
        return

    command_name = full_path.stem.replace("_", " ").title()

    content = COMMAND_TEMPLATE.format(
        command_name=command_name,
        upper_name=command_name.upper()
    )

    full_path.write_text(content, encoding="utf-8")

    print(f"Berhasil membuat command:")
    print(full_path)