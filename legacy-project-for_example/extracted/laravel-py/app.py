import sys

from core.make import make_command
from core.registry import show_menu, execute


def handle_cli():
    """
    Handle artisan-like command
    """

    args = sys.argv

    if len(args) < 2:
        return False

    command = args[1]

    # python app.py make:command test/ping
    if command == "make:command":

        if len(args) < 3:
            print("Usage:")
            print("python app.py make:command path/to/file")
            return True

        make_command(args[2])
        return True

    return False


def main():

    # Jalankan CLI handler dulu
    if handle_cli():
        return

    # Interactive menu
    while True:

        show_menu()

        choice = input("\nPilih menu: ")

        if choice == "0":
            print("Bye")
            break

        execute(choice)


if __name__ == "__main__":
    main()