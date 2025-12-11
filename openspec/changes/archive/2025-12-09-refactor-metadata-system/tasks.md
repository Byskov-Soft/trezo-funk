## 1. Deployment Service Updates

- [x] 1.1 Replace `isLongRunningProcess()` to check `META_TYPE=process` instead of `PROCESS=true`
- [x] 1.2 Add `validateMetaType()` function to validate `META_TYPE` value (only allow `default`, `process`, `upload-handler`)
- [x] 1.3 Add validation in `validateDeploymentRequest()` to check `META_TYPE` and fail on unknown values
- [x] 1.4 Remove `filterProcessEnvVar()` function (no longer filter out `PROCESS=true`)
- [x] 1.5 Update `Deploy()` method to use new metadata validation
- [x] 1.6 Update process detection logic to use `META_TYPE=process` instead of `PROCESS=true`
- [x] 1.7 Update validation for "login" and "sign-up" functions to check `META_TYPE=process` instead of `PROCESS=true`

## 2. Upload Handler Validation

- [x] 2.1 Update `Upload()` handler to validate handler function has `META_TYPE=upload-handler`
- [x] 2.2 Return 400 Bad Request if handler function doesn't have `META_TYPE=upload-handler`
- [x] 2.3 Read `META_RUN_METHOD` from function metadata instead of form field `RUN_METHOD`
- [x] 2.4 Default `META_RUN_METHOD` to "sync" if not provided in metadata
- [x] 2.5 Validate `META_RUN_METHOD` value (only allow "sync" or "async")

## 3. Process Detection Updates

- [x] 3.1 Update `GetAllProcessFunctions()` to check `META_TYPE=process` in environment variables
- [x] 3.2 Update `GetAllFunctions()` to check `META_TYPE=process` for process status
- [x] 3.3 Update process start/stop endpoints to check `META_TYPE=process`
- [x] 3.4 Update scheduler to check `META_TYPE=process` when identifying processes

## 4. Execution Environment Updates

- [x] 4.1 Update `FunctionRunner.getFunctionEnvironment()` to pass all metadata variables (no filtering)
- [x] 4.2 Update `ProcessRunner.StartProcess()` to pass all metadata variables (no filtering)
- [x] 4.3 Ensure `META_LOG_LEVEL` and `META_LOG_PREFIX` are passed to functions/processes
- [x] 4.4 Remove any special handling of `PROCESS=true` in execution code

## 5. Metadata Variable Support

- [ ] 5.1 Document supported metadata variables: `META_TYPE`, `META_RUN_METHOD`, `META_LOG_LEVEL`, `META_LOG_PREFIX`
- [x] 5.2 Ensure all metadata variables are stored in database (no filtering)
- [x] 5.3 Ensure all metadata variables are passed to functions/processes during execution

## 6. Testing

- [x] 6.1 Update deployment tests to use `META_TYPE` instead of `PROCESS=true`
- [x] 6.2 Add unit test for `META_TYPE` validation with unknown values (should fail with 400 Bad Request)
- [ ] 6.3 Add tests for upload handler validation (`META_TYPE=upload-handler` required)
- [ ] 6.4 Add tests for `META_RUN_METHOD` usage in upload handlers
- [ ] 6.5 Update process detection tests to use `META_TYPE=process`
- [ ] 6.6 Add tests for metadata variables being passed to functions/processes
- [ ] 6.7 Update e2e tests to use new metadata format

## 7. Documentation Updates

- [ ] 7.1 Update deployment documentation to explain `META_TYPE` system
- [ ] 7.2 Update process documentation to use `META_TYPE=process` instead of `PROCESS=true`
- [ ] 7.3 Update upload handler documentation to explain `META_TYPE=upload-handler` requirement
- [ ] 7.4 Document all supported metadata variables and their purposes
- [ ] 7.5 Add migration guide for existing deployments
