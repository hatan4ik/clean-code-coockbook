import pytest

from src.domain.models import User


def test_user_creation():
    """Test that a User object can be created with valid data."""
    user = User(username="testuser", email="test@example.com")
    assert user.username == "testuser"
    assert user.email == "test@example.com"
    assert user.is_active
    assert user.id is not None
    assert user.created_at is not None


def test_username_validator_accepts_valid_name():
    """Test that the username validator passes with a valid username."""
    user = User(username="good_user_123", email="test@example.com")
    assert user.username == "good_user_123"


def test_username_validator_rejects_invalid_name():
    """Test that the username validator raises a ValueError for an invalid username."""
    with pytest.raises(ValueError, match="Username must start with letter"):
        User(username="invalid-user!", email="test@example.com")


def test_email_is_normalized_and_validated():
    user = User(username="testuser", email="  TEST@EXAMPLE.COM ")

    assert user.email == "test@example.com"

    with pytest.raises(ValueError, match="Email must be a valid address"):
        User(username="testuser", email="not-an-email")


def test_can_receive_email_for_active_user():
    """Test that an active user can receive emails."""
    user = User(username="test", email="test@example.com", is_active=True)
    assert user.can_receive_email()


def test_can_receive_email_for_inactive_user():
    """Test that an inactive user cannot receive emails."""
    user = User(username="test", email="test@example.com", is_active=False)
    assert not user.can_receive_email()
