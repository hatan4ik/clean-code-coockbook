import re
from datetime import UTC, datetime
from uuid import UUID, uuid4

from pydantic import BaseModel, ConfigDict, Field, field_validator

EMAIL_PATTERN = re.compile(r"^[^@\s]+@[^@\s]+\.[^@\s]+$")


class User(BaseModel):
    """
    Rich Domain Model.
    Contains both data AND business rules validation.
    """

    model_config = ConfigDict(frozen=True)

    id: UUID = Field(default_factory=uuid4)
    username: str
    email: str
    is_active: bool = True
    created_at: datetime = Field(default_factory=lambda: datetime.now(UTC))

    @field_validator("username")
    @classmethod
    def validate_username(cls, v: str) -> str:
        """Validate username with comprehensive rules."""
        normalized = v.strip()
        if len(normalized) < 3 or len(normalized) > 30:
            raise ValueError("Username must be 3-30 characters")
        if not re.fullmatch(r"[a-zA-Z][a-zA-Z0-9_]*", normalized):
            raise ValueError(
                "Username must start with letter, contain only alphanumeric and underscore"
            )
        if normalized.endswith("_"):
            raise ValueError("Username cannot end with underscore")
        return normalized.lower()

    @field_validator("email")
    @classmethod
    def validate_email(cls, value: str) -> str:
        normalized = value.strip().casefold()
        if len(normalized) > 254 or not EMAIL_PATTERN.fullmatch(normalized):
            raise ValueError("Email must be a valid address")
        return normalized

    @field_validator("created_at")
    @classmethod
    def normalize_created_at(cls, value: datetime) -> datetime:
        if value.tzinfo is None:
            return value.replace(tzinfo=UTC)
        return value.astimezone(UTC)

    def can_receive_email(self) -> bool:
        """Pure business logic method."""
        return self.is_active
