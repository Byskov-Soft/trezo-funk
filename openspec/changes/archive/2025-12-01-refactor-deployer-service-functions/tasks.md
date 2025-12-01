## 1. Extract Request Parsing Logic

- [x] 1.1 Create `parseMultipartForm()` function to handle form parsing and size limits
- [x] 1.2 Create `extractFormFields()` function to extract name and description fields
- [x] 1.3 Create `extractBinaryFile()` function to extract and validate binary file
- [x] 1.4 Create `extractEnvironmentVariables()` function to parse env vars JSON
- [x] 1.5 Refactor `parseRequest()` to use new helper functions
- [x] 1.6 Verify tests still pass

## 2. Extract Validation Logic

- [x] 2.1 Extract struct validation into `validateDeploymentRequest()` helper (if not already separate)
- [x] 2.2 Extract binary validation into `validateBinaryData()` helper
- [x] 2.3 Extract environment variable validation into `validateEnvironmentVariables()` helper
- [x] 2.4 Update validation flow to use extracted functions
- [x] 2.5 Verify tests still pass

## 3. Extract Process Management Logic

- [x] 3.1 Create `checkExistingFunction()` function to check if function exists and get metadata
- [x] 3.2 Create `stopExistingProcess()` function to handle stopping existing running processes
- [x] 3.3 Create `startLongRunningProcess()` function to handle starting new processes
- [x] 3.4 Extract `filterProcessEnvVar()` function to remove PROCESS=true from env vars before DB storage
- [x] 3.5 Update `Deploy()` to use new process management functions
- [x] 3.6 Verify tests still pass

## 4. Extract Long-Running Process Detection

- [x] 4.1 Ensure `isLongRunningProcess()` is already a separate function (verify it exists)
- [x] 4.2 Extract process detection logic if needed into focused helper
- [x] 4.3 Verify tests still pass

## 5. Refactor Deploy() Method

- [x] 5.1 Refactor `Deploy()` to use all extracted helper functions
- [x] 5.2 Ensure `Deploy()` focuses on orchestration rather than implementation details
- [x] 5.3 Verify all tests still pass
- [x] 5.4 Verify function line counts are reduced (target <50 lines per function)

## 6. Refactor parseRequest() Method

- [x] 6.1 Refactor `parseRequest()` to use extracted parsing helper functions
- [x] 6.2 Ensure `parseRequest()` focuses on coordination rather than implementation
- [x] 6.3 Verify all tests still pass
- [x] 6.4 Verify function line counts are reduced (target <50 lines per function)

## 7. Validation and Testing

- [x] 7.1 Run all existing tests to ensure no regressions
- [x] 7.2 Verify code coverage is maintained or improved
- [x] 7.3 Review code for clarity and single responsibility adherence
- [x] 7.4 Verify all functions are <100 lines (ideally <50 lines)

