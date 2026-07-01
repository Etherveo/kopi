import qrcode
from pathlib import Path


COMMAND_NAME = "Generate QR From Text"

# Fallback text multi-line
HARDCODED_TEXT = """KELOMPOK 1 MLTI
Nabila M. Yusuf (531424098)
Cindera Dewi Tomayahu (531424101)
Muhammad Dhiya Ulhaq Tuloli (531424103)
Syabila Musaqina Mue (531424104)
Moh Ihsan Muktadilah Benawan (531424105)
Eka Ayu Puspita Sari (531424107)
Andara Pramesti Putri (531424108)
Yasir Ramadhan Podungge (531424109)
Abdul Mufid Dama (531424110)
Muhammad Robby Darmawan (531424112)
Ilman Sulaiman Yunus (531424115)
"""


def run():

    print("Masukkan text/link")
    print("Ketik 0 untuk menggunakan text multi-line bawaan file")

    text = input("> ")

    # Jika input 0, gunakan fallback hardcoded text
    if text.strip() == "0":
        text = HARDCODED_TEXT
        print("Menggunakan hardcoded multi-line text")

    elif not text.strip():
        print("Input kosong")
        return

    output_dir = Path("output")
    output_dir.mkdir(exist_ok=True)

    output_file = output_dir / "qr_text.png"

    qr = qrcode.QRCode(
        version=1,
        box_size=10,
        border=4
    )

    qr.add_data(text)
    qr.make(fit=True)

    img = qr.make_image(fill_color="black", back_color="white")

    img.save(output_file)

    print(f"QR berhasil disimpan ke: {output_file}")