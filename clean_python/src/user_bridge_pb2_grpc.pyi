"""Types for the generated server registration surface.

The grpcio-tools generator does not currently emit a stub for this module.
Keep this minimal hand-written boundary alongside the generated implementation.
"""

from typing import Any

class UserServiceServicer: ...

def add_UserServiceServicer_to_server(
    servicer: UserServiceServicer, server: Any
) -> None: ...
