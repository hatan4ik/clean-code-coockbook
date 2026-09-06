import asyncio
from decimal import Decimal
from typing import Generic, TypeVar

import pytest

from python.services.catalog.domain.models import Inventory, Price
from python.services.catalog.service_layer.queries import (
    UpstreamTimeout,
    fetch_product,
)

Result = TypeVar("Result")


class StubClient(Generic[Result]):
    def __init__(
        self,
        value: Result,
        delay: float = 0.0,
        raises: Exception | None = None,
    ) -> None:
        self.value = value
        self.delay = delay
        self.raises = raises
        self.cancelled = False

    async def get(self, product_id: str, *, timeout: float | None = None) -> Result:
        try:
            if self.delay:
                await asyncio.sleep(self.delay)
            if self.raises:
                raise self.raises
        except asyncio.CancelledError:
            self.cancelled = True
            raise
        return self.value


@pytest.mark.asyncio
async def test_fetch_product_happy_path() -> None:
    inv = StubClient(Inventory(available=3))
    price = StubClient(Price(currency="USD", amount=Decimal("9.99")))
    reviews = StubClient(["ok", "great"])

    product = await fetch_product(
        "p1", inventory=inv, pricing=price, reviews=reviews, timeout_seconds=0.2
    )

    assert product.id == "p1"
    assert product.inventory.available == 3
    assert product.price.amount == Decimal("9.99")
    assert product.reviews == ("ok", "great")


@pytest.mark.asyncio
async def test_fetch_product_timeout_bubbles() -> None:
    inv = StubClient(Inventory(available=3), delay=0.3)
    price = StubClient(Price(currency="USD", amount=Decimal("9.99")), delay=0.3)
    reviews = StubClient(["ok"], delay=0.3)

    with pytest.raises(UpstreamTimeout):
        await fetch_product(
            "p1", inventory=inv, pricing=price, reviews=reviews, timeout_seconds=0.1
        )

    assert inv.cancelled or price.cancelled or reviews.cancelled
