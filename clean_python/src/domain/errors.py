"""Domain errors that callers can handle without parsing error messages."""


class UserAlreadyExists(Exception):
    """Raised when an email address is already registered."""
