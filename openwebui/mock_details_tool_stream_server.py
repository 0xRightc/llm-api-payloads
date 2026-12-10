from typing import AsyncGenerator
from fastapi import APIRouter, Depends, BackgroundTasks,Request
from starlette.responses import StreamingResponse
from config import ProviderName
from .general_deps import SettingsDep, ClientDep, DBDep, ToolsRegistryDep, CacheDep
from .openai_chat_deps import build_openai_body
from schemas import PostRequest
from services import ChatFlow

openai_chat_router = APIRouter()

import asyncio
import html
import json
import time
import uuid


async def mock_responses_stream():
    response_id = f"resp_{uuid.uuid4().hex}"
    call_id = f"call_{uuid.uuid4().hex}"
    message_id = f"msg_{uuid.uuid4().hex}"

    sequence = 0

    def sse(event_type, **kwargs):
        nonlocal sequence

        event = {
            "type": event_type,
            "sequence_number": sequence,
            **kwargs
        }

        sequence += 1

        return (
            f"event: {event_type}\n"
            f"data: {json.dumps(event, ensure_ascii=False)}\n\n"
        )

    # 模拟已经执行完成的工具
    arguments = {
        "start_time": "2026-09-30 00:00:00",
        "end_time": "2026-09-30 23:59:59"
    }

    result = {
        "input_tokens": 4541,
        "output_tokens": 359,
        "total_tokens": 4900
    }

    details = (
        f'<details type="tool_calls" done="true" '
        f'id="{call_id}" '
        f'name="get_tokens" '
        f'arguments="{html.escape(json.dumps(arguments, ensure_ascii=False))}">\n'
        f'<summary>Tool Executed</summary>\n'
        f'{html.escape(json.dumps(result, ensure_ascii=False))}\n'
        f'</details>\n\n'
    )

    answer = "昨天共消耗4900 tokens，其中输入4541，输出359。"

    text = details + answer

    message = {
        "type": "message",
        "id": message_id,
        "role": "assistant",
        "status": "completed",
        "content": [
            {
                "type": "output_text",
                "text": text,
                "annotations": [],
                "logprobs": []
            }
        ]
    }

    response = {
        "id": response_id,
        "object": "response",
        "created_at": int(time.time()),
        "model": "mock-model",
        "status": "in_progress",
        "output": [],
        "error": None,
        "incomplete_details": None
    }

    yield sse(
        "response.created",
        response=response
    )

    yield sse(
        "response.in_progress",
        response=response
    )

    yield sse(
        "response.output_item.added",
        output_index=0,
        item={
            **message,
            "status": "in_progress",
            "content": []
        }
    )

    yield sse(
        "response.content_part.added",
        output_index=0,
        item_id=message_id,
        content_index=0,
        part={
            "type": "output_text",
            "text": "",
            "annotations": [],
            "logprobs": []
        }
    )

    # 完整投放已完成的工具展示结构
    yield sse(
        "response.output_text.delta",
        output_index=0,
        item_id=message_id,
        content_index=0,
        delta=details,
        logprobs=[]
    )

    await asyncio.sleep(0.5)

    # 模拟正常文本流式输出
    for char in answer:
        yield sse(
            "response.output_text.delta",
            output_index=0,
            item_id=message_id,
            content_index=0,
            delta=char,
            logprobs=[]
        )

        await asyncio.sleep(0.02)

    yield sse(
        "response.output_text.done",
        output_index=0,
        item_id=message_id,
        content_index=0,
        text=text,
        logprobs=[]
    )

    yield sse(
        "response.content_part.done",
        output_index=0,
        item_id=message_id,
        content_index=0,
        part=message["content"][0]
    )

    yield sse(
        "response.output_item.done",
        output_index=0,
        item=message
    )

    yield sse(
        "response.completed",
        response={
            **response,
            "status": "completed",
            "output": [message],
            "usage": {
                "input_tokens": 100,
                "input_tokens_details": {
                    "cached_tokens": 0
                },
                "output_tokens": 50,
                "output_tokens_details": {
                    "reasoning_tokens": 0
                },
                "total_tokens": 150
            }
        }
    )

@openai_chat_router.post("/responses")
async def openai_chat(request: Request):

    body = await request.json()

    print(json.dumps(body, indent=4, ensure_ascii=False))

    return StreamingResponse(
        mock_responses_stream(),
        media_type="text/event-stream"
    )

# @openai_chat_router.post("/responses")
# async def openai_chat(
#         bg_tasks: BackgroundTasks,
#         client: ClientDep,
#         settings: SettingsDep,
#         db: DBDep,
#         tools_register: ToolsRegistryDep,
#         api_cache: CacheDep,
#         chat_dto: PostRequest = Depends(build_openai_body(ProviderName.openai)),
# ):
#
#     # chat_flow = ChatFlow(
#     #     bg_tasks,
#     #     db,
#     #     settings,
#     #     client,
#     #     chat_dto,
#     #     chat_dto.provider,
#     #     tools_register,
#     #     api_cache
#     # )
#     #
#     # result = await chat_flow.run()
#     #
#     # if isinstance(result, AsyncGenerator):
#     #     return StreamingResponse(
#     #         result,
#     #         media_type="text/event-stream",
#     #     )
#     #
#     # return result
