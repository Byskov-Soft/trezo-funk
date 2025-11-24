#!/bin/bash

# How to deploy: bin/test-deploy.sh test-function "DEBUG:true,API_KEY:123" docs/example-function.sh

echo "{\"status\":\"ok\", \"message\":\"Hello from deployed function! Environment: API_KEY=$API_KEY DEBUG=$DEBUG\"}"
