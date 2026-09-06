from __future__ import annotations

from dataclasses import dataclass
from decimal import Decimal, InvalidOperation


class InvalidProduct(ValueError):
    """Raised when a product value violates a domain invariant."""


@dataclass(frozen=True, slots=True)
class Inventory:
    available: int

    def __post_init__(self) -> None:
        if self.available < 0:
            raise InvalidProduct("Inventory cannot be negative")


@dataclass(frozen=True, slots=True)
class Price:
    currency: str
    amount: Decimal

    def __post_init__(self) -> None:
        normalized_currency = self.currency.upper()
        if len(normalized_currency) != 3 or not normalized_currency.isalpha():
            raise InvalidProduct("Currency must be a three-letter ISO code")
        if not isinstance(self.amount, Decimal):
            raise InvalidProduct("Price amounts must use Decimal")
        if self.amount < Decimal(0):
            raise InvalidProduct("Price cannot be negative")
        object.__setattr__(self, "currency", normalized_currency)

    @classmethod
    def from_wire(cls, currency: str, amount: object) -> Price:
        """Create a price without ever passing binary floating point into the domain."""
        try:
            decimal_amount = Decimal(str(amount))
        except (InvalidOperation, ValueError) as exc:
            raise InvalidProduct("Price amount must be a decimal number") from exc
        return cls(currency=currency, amount=decimal_amount)


@dataclass(frozen=True, slots=True)
class Product:
    id: str
    inventory: Inventory
    price: Price
    reviews: tuple[str, ...]

    def __post_init__(self) -> None:
        if not self.id.strip():
            raise InvalidProduct("Product id must not be blank")
