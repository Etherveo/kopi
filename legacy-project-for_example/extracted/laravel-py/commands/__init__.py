import importlib
import pkgutil
import commands

COMMANDS = {}

for _, module_name, _ in pkgutil.iter_modules(commands.__path__):

    module = importlib.import_module(f"commands.{module_name}")

    if hasattr(module, "run"):

        COMMANDS[module_name] = {
            "name": getattr(
                module,
                "COMMAND_NAME",
                module_name
            ),
            "handler": module.run
        }

# from .hello import run as hello_run
# from .math_tools import run as math_run
# from .system_info import run as system_run

# COMMANDS = {
#     "1": {
#         "name": "Hello World",
#         "handler": hello_run
#     },
#     "2": {
#         "name": "Math Tools",
#         "handler": math_run
#     },
#     "3": {
#         "name": "System Info",
#         "handler": system_run
#     }
# }