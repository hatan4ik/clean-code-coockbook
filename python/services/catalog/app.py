from __future__ import annotations

from collections.abc import AsyncIterator
from decimal import Decimal
from typing import Annotated, TypeAlias

import httpx
from fastapi import Depends, FastAPI, HTTPException
from pydantic import BaseModel

from .adapters.http_clients import (
    AsyncHttpClient,
    InventoryHttpClient,
    PricingHttpClient,
    ReviewsHttpClient,
)
from .domain.models import InvalidProduct
from .ports import InventoryClient, PricingClient, ReviewsClient
from .service_layer.queries import UpstreamFailure, UpstreamTimeout, fetch_product

app = FastAPI(title="Catalog Service (Clean Code Cookbook)")


class ProductResponse(BaseModel):
    id: str
    inventory: int
    price: Decimal
    currency: str
    reviews: list[str]


async def get_http_client() -> AsyncIterator[httpx.AsyncClient]:
    async with httpx.AsyncClient(timeout=0.5) as client:
        yield client


HttpClientDependency: TypeAlias = Annotated[AsyncHttpClient, Depends(get_http_client)]


async def get_inventory_client(
    http: HttpClientDependency,
) -> InventoryClient:
    return InventoryHttpClient(http=http)


async def get_pricing_client(
    http: HttpClientDependency,
) -> PricingClient:
    return PricingHttpClient(http=http)


async def get_reviews_client(
    http: HttpClientDependency,
) -> ReviewsClient:
    return ReviewsHttpClient(http=http)


@app.get("/products/{product_id}", response_model=ProductResponse)
async def get_product(
    product_id: str,
    inventory: Annotated[InventoryClient, Depends(get_inventory_client)],
    pricing: Annotated[PricingClient, Depends(get_pricing_client)],
    reviews: Annotated[ReviewsClient, Depends(get_reviews_client)],
) -> ProductResponse:
    try:
        product = await fetch_product(
            product_id,
            inventory=inventory,
            pricing=pricing,
            reviews=reviews,
            timeout_seconds=0.2,
        )
    except InvalidProduct as exc:
        raise HTTPException(status_code=422, detail=str(exc)) from exc
    except UpstreamTimeout as exc:
        raise HTTPException(status_code=504, detail=str(exc)) from exc
    except UpstreamFailure as exc:
        raise HTTPException(status_code=502, detail=str(exc)) from exc

    return ProductResponse(
        id=product.id,
        inventory=product.inventory.available,
        price=product.price.amount,
        currency=product.price.currency,
        reviews=list(product.reviews),
    )
