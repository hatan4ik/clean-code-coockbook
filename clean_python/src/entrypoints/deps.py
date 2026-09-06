from collections.abc import Callable
from functools import lru_cache

from sqlalchemy.ext.asyncio import AsyncSession, async_sessionmaker, create_async_engine

from src.config import Settings
from src.service_layer.unit_of_work import SqlAlchemyUnitOfWork


@lru_cache
def get_settings() -> Settings:
    """Build and validate configuration once, at the composition boundary."""
    # Settings values are supplied through environment aliases at runtime.
    return Settings()  # type: ignore[call-arg]


@lru_cache
def get_session_factory() -> async_sessionmaker[AsyncSession]:
    settings = get_settings()
    engine = create_async_engine(settings.database_url, echo=settings.echo_sql)
    return async_sessionmaker(bind=engine, expire_on_commit=False)


def get_uow() -> SqlAlchemyUnitOfWork:
    session_factory: Callable[[], AsyncSession] = get_session_factory()
    return SqlAlchemyUnitOfWork(session_factory)
