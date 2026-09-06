from collections.abc import Callable
from types import TracebackType
from typing import Protocol, Self

from sqlalchemy.ext.asyncio import AsyncSession

from src.adapters.orm import SqlAlchemyUserRepository
from src.domain.ports import UserRepository


class AbstractUnitOfWork(Protocol):
    """Unit of Work pattern for managing transactions."""

    users: UserRepository  # Abstract interface, not concrete implementation

    async def __aenter__(self) -> Self: ...
    async def __aexit__(
        self,
        exc_type: type[BaseException] | None,
        exc_value: BaseException | None,
        traceback: TracebackType | None,
    ) -> None: ...
    async def commit(self) -> None: ...
    async def rollback(self) -> None: ...


class SqlAlchemyUnitOfWork:
    """
    Manages the atomicity of the business transaction.
    Either everything happens, or nothing happens.
    """

    def __init__(self, session_factory: Callable[[], AsyncSession]):
        self.session_factory = session_factory
        self.session: AsyncSession | None = None
        self.users: UserRepository

    async def __aenter__(self) -> Self:
        self.session = self.session_factory()
        self.users = SqlAlchemyUserRepository(self.session)
        return self

    async def __aexit__(
        self,
        exc_type: type[BaseException] | None,
        exc_value: BaseException | None,
        traceback: TracebackType | None,
    ) -> None:
        session = self._session
        try:
            if exc_type or session.in_transaction():
                await self.rollback()
        finally:
            await session.close()
            self.session = None

    async def commit(self) -> None:
        """Commit the current transaction."""
        await self._session.commit()

    async def rollback(self) -> None:
        """Rollback the current transaction."""
        await self._session.rollback()

    @property
    def _session(self) -> AsyncSession:
        if self.session is None:
            raise RuntimeError("Unit of work must be used inside an async context")
        return self.session
