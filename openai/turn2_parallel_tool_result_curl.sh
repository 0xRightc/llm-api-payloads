curl https://api.openai.com/v1/responses \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $OPENAI_API_KEY" \
  -d '{
    "model": "gpt-5.6",
    "store": false,
    "input": [
      {
        "role": "user",
        "content": "查询订单 ORDER-8831 的当前状态，并告诉我客户信息"
      },
      {
        "type": "function_call",
        "id": "fc_1",
        "call_id": "call_1",
        "name": "get_order_status",
        "arguments": "{\"order_id\":\"ORDER-8831\"}"
      },
      {
        "type": "function_call",
        "id": "fc_2",
        "call_id": "call_2",
        "name": "get_customer_profile",
        "arguments": "{\"customer_id\":\"CUST-9\"}"
      },
      {
        "type": "function_call_output",
        "call_id": "call_1",
        "output": "{\"order_id\":\"ORDER-8831\",\"status\":\"delayed\",\"carrier\":\"Example Express\",\"estimated_delivery\":\"2026-05-20\"}"
      },
      {
        "type": "function_call_output",
        "call_id": "call_2",
        "output": "{\"customer_id\":\"CUST-9\",\"name\":\"张三\",\"tier\":\"premium\"}"
      }
    ],
    "tools": [
      {
        "type": "function",
        "name": "get_order_status",
        "description": "查询订单状态",
        "parameters": {
          "type": "object",
          "properties": {
            "order_id": {
              "type": "string"
            }
          },
          "required": ["order_id"],
          "additionalProperties": false
        }
      },
      {
        "type": "function",
        "name": "get_customer_profile",
        "description": "查询客户资料",
        "parameters": {
          "type": "object",
          "properties": {
            "customer_id": {
              "type": "string"
            }
          },
          "required": ["customer_id"],
          "additionalProperties": false
        }
      }
    ]
  }'
