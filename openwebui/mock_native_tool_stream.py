import asyncio
import json
import time
import uuid


async def mock_responses_stream():
    response_id = f"resp_{uuid.uuid4().hex}"
    fc_id = f"fc_{uuid.uuid4().hex}"
    call_id = f"call_{uuid.uuid4().hex}"
    output_id = f"fco_{uuid.uuid4().hex}"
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

    function_call = {
        "type": "function_call",
        "id": fc_id,
        "call_id": call_id,
        "name": "get_tokens",
        "arguments": '{"start_time":"2026-09-30 00:00:00","end_time":"2026-09-30 23:59:59"}',
        "status": "completed"
    }

    function_output = {
        "type": "function_call_output",
        "id": output_id,
        "call_id": call_id,
        "output": '{"input_tokens":4541,"output_tokens":359,"total_tokens":4900}',
        "status": "completed"
    }

    text = "昨天共消耗4900 tokens，其中输入4541，输出359。"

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

    # Function Call
    yield sse(
        "response.output_item.added",
        output_index=0,
        item={
            **function_call,
            "arguments": "",
            "status": "in_progress"
        }
    )

    yield sse(
        "response.function_call_arguments.delta",
        output_index=0,
        item_id=fc_id,
        delta=function_call["arguments"]
    )

    yield sse(
        "response.function_call_arguments.done",
        output_index=0,
        item_id=fc_id,
        arguments=function_call["arguments"],
        name=function_call["name"]
    )

    yield sse(
        "response.output_item.done",
        output_index=0,
        item=function_call
    )

    await asyncio.sleep(0.5)

    # Function Call Output
    yield sse(
        "response.output_item.added",
        output_index=1,
        item={
            **function_output,
            "status": "in_progress"
        }
    )

    yield sse(
        "response.output_item.done",
        output_index=1,
        item=function_output
    )

    await asyncio.sleep(0.5)

    # Assistant Message
    yield sse(
        "response.output_item.added",
        output_index=2,
        item={
            **message,
            "status": "in_progress",
            "content": []
        }
    )

    yield sse(
        "response.content_part.added",
        output_index=2,
        item_id=message_id,
        content_index=0,
        part={
            "type": "output_text",
            "text": "",
            "annotations": [],
            "logprobs": []
        }
    )

    for char in text:
        yield sse(
            "response.output_text.delta",
            output_index=2,
            item_id=message_id,
            content_index=0,
            delta=char,
            logprobs=[]
        )

        await asyncio.sleep(0.02)

    yield sse(
        "response.output_text.done",
        output_index=2,
        item_id=message_id,
        content_index=0,
        text=text,
        logprobs=[]
    )

    yield sse(
        "response.content_part.done",
        output_index=2,
        item_id=message_id,
        content_index=0,
        part=message["content"][0]
    )

    yield sse(
        "response.output_item.done",
        output_index=2,
        item=message
    )

    # Final Response
    yield sse(
        "response.completed",
        response={
            **response,
            "status": "completed",
            "output": [
                function_call,
                function_output,
                message
            ],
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
