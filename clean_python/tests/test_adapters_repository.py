from __future__ import annotations

import pytest
from sqlalchemy.ext.asyncio import AsyncSession

from src.adapters.orm import SqlAlchemyUserRepository
from src.domain.errors import UserAlreadyExists
from src.domain.models import User

pytestmark = pytest.mark.asyncio


async def test_repository_can_add_and_get_user(test_db_session: AsyncSession):
    """
    Test that the repository can add a user to the database and retrieve it.
    """
    repo = SqlAlchemyUserRepository(test_db_session)
    user = User(username="testuser", email="test@example.com")

    # Add user and commit
    await repo.add(user)
    await test_db_session.commit()

    # Retrieve user
    retrieved_user = await repo.get_by_email("test@example.com")

    assert retrieved_user is not None
    assert retrieved_user.username == "testuser"
    assert retrieved_user.email == "test@example.com"
    assert retrieved_user.id == user.id


async def test_repository_get_returns_none_for_nonexistent_user(
    test_db_session: AsyncSession,
):
    """
    Test that the repository returns None when trying to get a user that does not exist.
    """
    repo = SqlAlchemyUserRepository(test_db_session)
    retrieved_user = await repo.get_by_email("nonexistent@example.com")
    assert retrieved_user is None


async def test_repository_maps_unique_email_constraint_to_domain_error(
    test_db_session: AsyncSession,
):
    repo = SqlAlchemyUserRepository(test_db_session)
    await repo.add(User(username="firstuser", email="same@example.com"))

    with pytest.raises(UserAlreadyExists):
        await repo.add(User(username="seconduser", email="same@example.com"))
