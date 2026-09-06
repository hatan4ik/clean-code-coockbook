from __future__ import annotations

import asyncio

from ..domain.models import InvalidProduct, Product
from ..ports import InventoryClient, PricingClient, ReviewsClient


class UpstreamTimeout(RuntimeError):
    """Raised when any upstream exceeds its deadline."""


class UpstreamFailure(RuntimeError):
    """Raised when an upstream returns an invalid response or fails."""


def _contains_timeout(error: BaseExceptionGroup[BaseException]) -> bool:
    for nested in error.exceptions:
        if isinstance(nested, TimeoutError):
            return True
        if isinstance(nested, BaseExceptionGroup) and _contains_timeout(nested):
            return True
    return False


async def fetch_product(
    product_id: str,
    *,
    inventory: InventoryClient,
    pricing: PricingClient,
    reviews: ReviewsClient,
    timeout_seconds: float = 0.2,
) -> Product:
    """Fetch a product with one deadline shared by all upstream operations."""
    if not product_id.strip():
        raise InvalidProduct("Product id must not be blank")
    if timeout_seconds <= 0:
        raise ValueError("Timeout must be positive")

    try:
        async with asyncio.timeout(timeout_seconds):
            async with asyncio.TaskGroup() as task_group:
                inventory_task = task_group.create_task(
                    inventory.get(product_id, timeout=timeout_seconds)
                )
                price_task = task_group.create_task(
                    pricing.get(product_id, timeout=timeout_seconds)
                )
                reviews_task = task_group.create_task(
                    reviews.get(product_id, timeout=timeout_seconds)
                )
    except TimeoutError as exc:
        raise UpstreamTimeout("Upstream timed out") from exc
    except BaseExceptionGroup as exc:
        if _contains_timeout(exc):
            raise UpstreamTimeout("Upstream timed out") from exc
        raise UpstreamFailure("An upstream dependency failed") from exc

    return Product(
        id=product_id,
        inventory=inventory_task.result(),
        price=price_task.result(),
        reviews=tuple(reviews_task.result()),
    )
