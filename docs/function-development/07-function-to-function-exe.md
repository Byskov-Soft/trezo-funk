# Function-to-Function Execution

This page describes function-to-function execution flow.

**Functions and processes can call functions** via HTTP POST to `/api/funk/{function-name}`.

- **Authentication:** Use `INTERNAL_KEY` header with value from `SRV_INTERNAL_KEY` env var.
- **Request format:** JSON body with `{"data": {...}}` wrapper
- **URL construction:** Use `SRV_PROTOCOL` and `SRV_PORT` to build server URL (host is always localhost).
- **Call patterns:** How the calling function handles the `HTTP` response
  - **Invoke-and-forget:** Fire request, don't wait for response
  - **Call-and-wait:** Wait for response when you need the return value
- **Recommendations:**
  - To have less issues, design the the target function to work with a call-pattern and use it accordingly in the calling function
  - If possible only use [internal functions](03-function-internal.md) as targets in function-to-function scenarios. It is more secure and prevents confusing (two execution models for the same function). Internal functions require an `INTERNAL_KEY` header and block JWT authentication.

![Function-to-Function Execution Flow](diagrams/function-to-function-exe.svg)

