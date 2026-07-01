import qrcode
from pathlib import Path
from PIL import Image


COMMAND_NAME = "Generate Custom QR"


# Optional fallback text
HARDCODED_TEXT = """KELOMPOK 1 MLTI
Nabila M. Yusuf (531424098)
Cindera Dewi Tomayahu (531424101)
Muhammad Dhiya Ulhaq Tuloli (531424103)
"""


def ask_color(label: str, default: str) -> str:

    print(f"\nMasukkan warna untuk {label}")
    print("Contoh:")
    print("- black")
    print("- white")
    print("- blue")
    print("- #ff0000")
    print(f"Kosong = default ({default})")

    color = input("> ").strip()

    return color or default


def ask_yes_no(question: str) -> bool:

    print(f"\n{question} (y/n)")

    answer = input("> ").strip().lower()

    return answer in ["y", "yes"]


def add_center_icon(qr_image, icon_path: Path):

    if not icon_path.exists():
        print(f"Icon tidak ditemukan: {icon_path}")
        return qr_image

    icon = Image.open(icon_path).convert("RGBA")

    qr_image = qr_image.convert("RGBA")

    qr_width, qr_height = qr_image.size

    # Ukuran icon sekitar 20% dari QR
    icon_size = int(qr_width * 0.20)

    icon.thumbnail((icon_size, icon_size))

    icon_width, icon_height = icon.size

    pos = (
        (qr_width - icon_width) // 2,
        (qr_height - icon_height) // 2
    )

    qr_image.paste(icon, pos, mask=icon)

    return qr_image


def run():

    print("=== CUSTOM QR GENERATOR ===")

    print("\nMasukkan text/link")
    print("Ketik 0 untuk menggunakan hardcoded text")

    text = input("> ")

    if text.strip() == "0":
        text = HARDCODED_TEXT
        print("Menggunakan hardcoded text")

    elif not text.strip():
        print("Input kosong")
        return

    # Warna QR
    fill_color = ask_color(
        "warna QR",
        "black"
    )

    # Warna background
    back_color = ask_color(
        "warna background",
        "white"
    )

    # Tanya icon
    use_icon = ask_yes_no(
        "Apakah ingin menambahkan icon di tengah?"
    )

    output_dir = Path("output")
    output_dir.mkdir(exist_ok=True)

    output_file = output_dir / "qr_text_custom.png"

    qr = qrcode.QRCode(
        version=1,
        error_correction=qrcode.constants.ERROR_CORRECT_H,
        box_size=10,
        border=4
    )

    qr.add_data(text)

    qr.make(fit=True)

    img = qr.make_image(
        fill_color=fill_color,
        back_color=back_color
    )

    # Tambahkan icon jika dipilih
    if use_icon:

        print("\nMasukkan nama file icon dari folder tmp/")
        print("Contoh:")
        print("logo.png")
        print("icon.jpg")

        icon_name = input("> ").strip()

        if icon_name:

            icon_path = Path("tmp") / icon_name

            img = add_center_icon(img, icon_path)

        else:
            print("Nama file icon kosong")

    img.save(output_file)

    print(f"\nQR berhasil disimpan ke:")
    print(output_file)