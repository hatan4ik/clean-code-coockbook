from __future__ import annotations

import asyncio
from collections.abc import Mapping
from dataclasses import dataclass
from typing import Protocol

from ..domain.models import InvalidProduct, Inventory, Price


class HttpResponse(Protocol):
    """The small part of an HTTP response this adapter needs."""

    def raise_for_status(self) -> None: ...

    def json(self) -> object: ...


class AsyncHttpClient(Protocol):
    """A substitutable asynchronous HTTP client."""

    async def get(self, url: str, *, timeout: float | None = None) -> HttpResponse: ...


def _json_object(response: HttpResponse) -> Mapping[str, object]:
    response.raise_for_status()
    data = response.json()
    if not isinstance(data, Mapping) or not all(isinstance(key, str) for key in data):
        raise InvalidProduct("Upstream response must be a JSON object")
    return data


@dataclass(slots=True)
class InventoryHttpClient:
    http: AsyncHttpClient

    async def get(self, product_id: str, *, timeout: float | None = None) -> Inventory:
        response = await self.http.get(f"/inventory/{product_id}", timeout=timeout)
        data = _json_object(response)
        try:
            available = data["available"]
            if isinstance(available, bool) or not isinstance(available, (int, str)):
                raise TypeError("available must be an integer")
            return Inventory(available=int(available))
        except (KeyError, TypeError, ValueError) as exc:
            raise InvalidProduct("Upstream inventory is invalid") from exc


@dataclass(slots=True)
class PricingHttpClient:
    http: AsyncHttpClient

    async def get(self, product_id: str, *, timeout: float | None = None) -> Price:
        response = await self.http.get(f"/pricing/{product_id}", timeout=timeout)
        data = _json_object(response)
        try:
            currency = data["currency"]
            if not isinstance(currency, str):
                raise TypeError("currency must be a string")
            return Price.from_wire(currency=currency, amount=data["amount"])
        except (KeyError, TypeError, ValueError) as exc:
            raise InvalidProduct("Upstream price is invalid") from exc


@dataclass(slots=True)
class ReviewsHttpClient:
    http: AsyncHttpClient

    async def get(self, product_id: str, *, timeout: float | None = None) -> list[str]:
        response = await self.http.get(f"/reviews/{product_id}", timeout=timeout)
        data = _json_object(response)
        raw_reviews = data.get("reviews", [])
        if not isinstance(raw_reviews, list):
            raise InvalidProduct("Upstream reviews must be a list")
        await asyncio.sleep(0)
        return [str(review) for review in raw_reviews]
