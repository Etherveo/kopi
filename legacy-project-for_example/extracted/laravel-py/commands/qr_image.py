import base64
from pathlib import Path

import qrcode


COMMAND_NAME = "Generate QR From Local Image"


def run():

    image_path = Path("/tmp/test.png")

    if not image_path.exists():
        print(f"File tidak ditemukan: {image_path}")
        return

    with open(image_path, "rb") as f:
        image_bytes = f.read()

    encoded = base64.b64encode(image_bytes).decode("utf-8")

    qr = qrcode.QRCode(
        version=40,
        box_size=4,
        border=2
    )

    qr.add_data(encoded)
    qr.make(fit=True)

    img = qr.make_image(fill_color="black", back_color="white")

    output_dir = Path("output")
    output_dir.mkdir(exist_ok=True)

    output_file = output_dir / "qr_image.png"

    img.save(output_file)

    print(f"QR image berhasil dibuat: {output_file}")