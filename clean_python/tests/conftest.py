from collections.abc import AsyncIterator

import pytest_asyncio
from sqlalchemy.ext.asyncio import (
    AsyncEngine,
    AsyncSession,
    async_sessionmaker,
    create_async_engine,
)

from src.adapters.orm import Base
from src.service_layer.unit_of_work import SqlAlchemyUnitOfWork


@pytest_asyncio.fixture
async def db_engine() -> AsyncIterator[AsyncEngine]:
    """Create in-memory database engine for testing."""
    engine = create_async_engine("sqlite+aiosqlite:///:memory:")
    async with engine.begin() as conn:
        await conn.run_sync(Base.metadata.create_all)
    yield engine
    await engine.dispose()


@pytest_asyncio.fixture
async def test_db_session(db_engine: AsyncEngine) -> AsyncIterator[AsyncSession]:
    session_factory = async_sessionmaker(bind=db_engine, expire_on_commit=False)
    async with session_factory() as session:
        yield session


@pytest_asyncio.fixture
async def uow(db_engine: AsyncEngine) -> AsyncIterator[SqlAlchemyUnitOfWork]:
    """Provide Unit of Work for tests."""
    session_factory = async_sessionmaker(bind=db_engine, expire_on_commit=False)
    yield SqlAlchemyUnitOfWork(session_factory)
