curl https://api.openai.com/v1/responses \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $OPENAI_API_KEY" \
  -d '{
    "model": "gpt-5.6",
    "input": [
      {
        "role": "user",
        "content": "查询订单 ORDER-8831 的当前状态"
      },
      {
        "type": "function_call",
        "id": "fc_abc123",
        "call_id": "call_abc123",
        "name": "get_order_status",
        "arguments": "{\"order_id\":\"ORDER-8831\"}"
      },
      {
        "type": "function_call_output",
        "call_id": "call_abc123",
        "output": "{\"order_id\":\"ORDER-8831\",\"status\":\"delayed\",\"carrier\":\"Example Express\",\"last_update\":\"2026-05-18T10:30:00Z\",\"estimated_delivery\":\"2026-05-20\"}"
      }
    ],
    "tools": [
      {
        "type": "function",
        "name": "get_order_status",
        "description": "查询指定订单的当前物流和订单状态。",
        "parameters": {
          "type": "object",
          "properties": {
            "order_id": {
              "type": "string",
              "description": "订单编号，例如 ORDER-8831"
            }
          },
          "required": ["order_id"],
          "additionalProperties": false
        },
        "strict": true
      }
    ]
  }'
