import logging
from typing import NoReturn

import grpc
from pydantic import ValidationError

import user_bridge_pb2
import user_bridge_pb2_grpc
from src.domain.errors import UserAlreadyExists
from src.entrypoints.deps import get_uow
from src.service_layer import handlers

logger = logging.getLogger(__name__)


class UserService(user_bridge_pb2_grpc.UserServiceServicer):
    async def RegisterUser(
        self,
        request: user_bridge_pb2.RegisterUserRequest,
        context: grpc.aio.ServicerContext[
            user_bridge_pb2.RegisterUserRequest,
            user_bridge_pb2.RegisterUserResponse,
        ],
    ) -> user_bridge_pb2.RegisterUserResponse:
        logger.info("Registering user via gRPC")
        uow = get_uow()
        try:
            user = await handlers.register_user_service(
                username=request.username,
                email=request.email,
                uow=uow,
            )
            return user_bridge_pb2.RegisterUserResponse(
                id=str(user.id),
                email=user.email,
                username=user.username,
                status="active" if user.is_active else "inactive",
            )
        except UserAlreadyExists:
            await context.abort(grpc.StatusCode.ALREADY_EXISTS, "user already exists")
            raise AssertionError("context.abort must stop RPC execution")
        except ValidationError:
            await context.abort(
                grpc.StatusCode.INVALID_ARGUMENT, "invalid user details"
            )
            raise AssertionError("context.abort must stop RPC execution")
        except Exception:
            logger.exception("Register user failed")
            await context.abort(grpc.StatusCode.INTERNAL, "internal server error")
            raise AssertionError("context.abort must stop RPC execution")

    async def GetUser(
        self,
        request: user_bridge_pb2.GetUserRequest,
        context: grpc.aio.ServicerContext[
            user_bridge_pb2.GetUserRequest,
            user_bridge_pb2.GetUserResponse,
        ],
    ) -> user_bridge_pb2.GetUserResponse:
        uow = get_uow()
        async with uow:
            found = await uow.users.get_by_email(request.email)

        if not found:
            await context.abort(grpc.StatusCode.NOT_FOUND, "user not found")
            raise AssertionError("context.abort must stop RPC execution")

        return user_bridge_pb2.GetUserResponse(
            user=user_bridge_pb2.User(
                id=str(found.id),
                email=found.email,
                username=found.username,
                is_active=found.is_active,
                created_at=found.created_at.isoformat(),
            )
        )

    async def StreamUserEvents(
        self,
        request: user_bridge_pb2.UserEventsRequest,
        context: grpc.aio.ServicerContext[
            user_bridge_pb2.UserEventsRequest,
            user_bridge_pb2.UserEvent,
        ],
    ) -> NoReturn:
        # No event store/outbox is configured in this reference slice. Failing
        # explicitly is safer than emitting fabricated events.
        await context.abort(
            grpc.StatusCode.UNIMPLEMENTED,
            "user event streaming requires an event-store adapter",
        )
        raise AssertionError("context.abort must stop RPC execution")


async def serve() -> None:
    server = grpc.aio.server()
    user_bridge_pb2_grpc.add_UserServiceServicer_to_server(UserService(), server)
    listen_addr = "[::]:50051"
    if server.add_insecure_port(listen_addr) == 0:
        raise RuntimeError(f"could not bind gRPC server to {listen_addr}")
    logger.info("gRPC server starting on %s", listen_addr)
    await server.start()
    await server.wait_for_termination()


if __name__ == "__main__":
    import asyncio

    logging.basicConfig(level=logging.INFO)
    asyncio.run(serve())
