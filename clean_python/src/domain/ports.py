from typing import Protocol

from .models import User


class UserRepository(Protocol):
    """
    The Port (Interface).
    The domain says: "I need a way to save users, I don't care how."
    """

    async def add(self, user: User) -> None:
        """Add a user and surface a duplicate-email conflict before commit."""
        ...

    async def get_by_email(self, email: str) -> User | None:
        """Retrieve user by email (async I/O operation)."""
        ...
