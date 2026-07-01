from commands import COMMANDS


def show_menu():

    print("\n=== MENU ===")

    for index, (key, value) in enumerate(COMMANDS.items(), start=1):

        print(f"{index}. {value['name']}")

    print("0. Exit")


def execute(choice):

    keys = list(COMMANDS.keys())

    try:

        selected_key = keys[int(choice) - 1]

        COMMANDS[selected_key]["handler"]()

    except Exception as e:
        print("Menu tidak valid")
        print(f"Error: {e}")

# from commands import COMMANDS


# def show_menu():
#     print("\n=== MENU ===")

#     for key, value in COMMANDS.items():
#         print(f"{key}. {value['name']}")

#     print("0. Exit")


# def execute(choice):
#     command = COMMANDS.get(choice)

#     if not command:
#         print("Menu tidak valid")
#         return

#     handler = command["handler"]
#     handler()