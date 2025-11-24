# Testing the Deploy Endpoint

This guide explains how to test the POST `/api/deploy` endpoint using Postman or curl.

## Endpoint Details

- **URL**: `POST http://localhost:8080/api/deploy`
- **Content-Type**: `multipart/form-data`
- **Request Size Limit**: 100 MB

## Using Postman

### Step 1: Create a New Request
1. Open Postman
2. Create a new POST request
3. Set the URL to: `http://localhost:8080/api/deploy`

### Step 2: Configure the Request Body
1. Go to the **Body** tab
2. Select **form-data** (not raw or x-www-form-urlencoded)
3. Add the following fields:

#### Required Fields:

**1. `name` (Text)**
- Key: `name`
- Type: Text (not File)
- Value: `my-function` (or any function name, 1-255 characters)

**2. `file` (File)**
- Key: `file`
- Type: **File** (important: change from Text to File)
- Value: Click "Select Files" and choose any binary file
  - You can use any file: a compiled binary, a text file, an image, etc.
  - For testing, you can create a simple test file:
    ```bash
    echo "test binary data" > /tmp/test-function.bin
    ```

#### Optional Fields:

**3. `description` (Text)**
- Key: `description`
- Type: Text
- Value: `My test function description`

**4. `env` (Text)**
- Key: `env`
- Type: Text
- Value: JSON object as a string, e.g.:
  ```json
  {"API_KEY":"secret123","DEBUG":"true"}
  ```

### Step 3: Send the Request
1. Click **Send**
2. You should receive a response with status `201 Created` (new function) or `200 OK` (updated function)

### Example Response (201 Created)
```json
{
  "id": 1,
  "name": "my-function",
  "description": "My test function description",
  "created_at": "2025-01-23T10:30:00Z",
  "updated_at": "2025-01-23T10:30:00Z",
  "is_update": false
}
```

### Example Response (200 OK - Update)
```json
{
  "id": 1,
  "name": "my-function",
  "description": "Updated description",
  "created_at": "2025-01-23T10:30:00Z",
  "updated_at": "2025-01-23T10:35:00Z",
  "is_update": true
}
```

## Using curl

### Basic Request
```bash
curl -X POST http://localhost:8080/api/deploy \
  -F "name=my-function" \
  -F "description=My test function" \
  -F "file=@/path/to/your/file.bin" \
  -F "env={\"API_KEY\":\"secret123\",\"DEBUG\":\"true\"}"
```

### Minimal Request (only required fields)
```bash
curl -X POST http://localhost:8080/api/deploy \
  -F "name=my-function" \
  -F "file=@/path/to/your/file.bin"
```

### Create a Test Binary File
```bash
# Create a simple test file
echo "test binary data" > /tmp/test-function.bin

# Or create a larger test file (1 MB)
dd if=/dev/zero of=/tmp/test-function.bin bs=1M count=1

# Deploy it
curl -X POST http://localhost:8080/api/deploy \
  -F "name=test-function" \
  -F "file=@/tmp/test-function.bin" \
  -F "description=Test deployment"
```

## Testing Different Scenarios

### 1. New Function Deployment
- Send a request with a new function name
- Expected: `201 Created`

### 2. Update Existing Function
- Send a request with the same function name but different binary/description
- Expected: `200 OK` with `"is_update": true`

### 3. Missing Required Field
- Omit the `name` field
- Expected: `400 Bad Request` with error message

### 4. Missing File
- Omit the `file` field
- Expected: `400 Bad Request` with error message

### 5. Empty File
- Send a request with an empty file
- Expected: `400 Bad Request` with "file cannot be empty"

### 6. Invalid JSON in env field
- Send malformed JSON in the `env` field
- Expected: `400 Bad Request` with JSON parsing error

### 7. Request Too Large
- Send a file larger than 100 MB
- Expected: `413 Request Entity Too Large` or `400 Bad Request`

### 8. Invalid Function Name
- Send a function name that's too long (>255 chars) or empty
- Expected: `400 Bad Request` with validation error

## Quick Test Script

Save this as `test-deploy.sh`:

```bash
#!/bin/bash

# Create a test binary
echo "Hello, World! This is a test function binary." > /tmp/test-func.bin

# Deploy the function
echo "Deploying function..."
curl -X POST http://localhost:8080/api/deploy \
  -F "name=hello-world" \
  -F "description=Test hello world function" \
  -F "file=@/tmp/test-func.bin" \
  -F 'env={"GREETING":"Hello","TARGET":"World"}' \
  -w "\nHTTP Status: %{http_code}\n"

# Update the same function
echo -e "\nUpdating function..."
curl -X POST http://localhost:8080/api/deploy \
  -F "name=hello-world" \
  -F "description=Updated hello world function" \
  -F "file=@/tmp/test-func.bin" \
  -F 'env={"GREETING":"Hi","TARGET":"Universe"}' \
  -w "\nHTTP Status: %{http_code}\n"
```

Make it executable and run:
```bash
chmod +x test-deploy.sh
./test-deploy.sh
```

## Troubleshooting

### "request must be multipart/form-data"
- Make sure you're using `form-data` in Postman (not `raw` or `x-www-form-urlencoded`)
- In curl, use `-F` flag (not `-d`)

### "file field is required"
- Make sure the `file` field type is set to **File** in Postman (not Text)
- In curl, use `-F "file=@/path/to/file"` with the `@` symbol

### Connection Refused
- Make sure your server is running: `go run cmd/server/main.go`
- Check the server is listening on the correct port (default: 8080)

### Database Errors
- Ensure PostgreSQL is running and accessible
- Check your database connection settings in environment variables

