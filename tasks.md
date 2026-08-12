# Users API Implementation Tasks

Source of truth for all tasks in this file:
- `users-api.yaml`
- `requirements.md`
- `design.md`

## Phase 1 - Setup and Project Skeleton

- [X] T001 Create Lambda entrypoint scaffold and dependency wiring in `cmd/users/main.go`.
- [X] T002 Create dispatcher package skeleton (`dispatcher.go`, `event_adapter.go`, `route_context.go`) in `internal/dispatcher/`.
- [X] T003 Create shared package skeletons in `internal/shared/aws/cognito_client.go`, `internal/shared/httpx/response.go`, `internal/shared/httpx/json.go`, and `internal/shared/logx/logger.go`.
- [X] T004 Create vertical slice package skeletons and file stubs for create/get/update/delete under `internal/users/create/`, `internal/users/get/`, `internal/users/update/`, and `internal/users/delete/`.
- [X] T005 Initialize SAM template skeleton with `AWS::Serverless::HttpApi` and one `AWS::Serverless::Function` (`UsersFunction`) in `template.yaml`.

## Phase 2 - Foundational Infrastructure (Blocking)

- [X] T006 Implement API Gateway v2 event adaptation (method, raw path, path params, headers, body, request ID) in `internal/dispatcher/event_adapter.go` and `internal/dispatcher/route_context.go`.
- [X] T007 Implement minimal in-process method+path dispatcher (no external router) for `POST /users`, `GET /users/{userId}`, `PATCH /users/{userId}`, and `DELETE /users/{userId}` in `internal/dispatcher/dispatcher.go`.
- [X] T008 Implement shared JSON/HTTP response helpers for status, headers, and JSON body serialization that always set `Content-Type: application/json` for all responses in `internal/shared/httpx/response.go` and `internal/shared/httpx/json.go`.
- [X] T009 Implement structured logging helper with request ID/correlation context and safe-field policy (never log password or JWT) in `internal/shared/logx/logger.go`.
- [X] T010 Implement Cognito client initialization using AWS SDK v2 and environment-driven config in `internal/shared/aws/cognito_client.go`.
- [X] T011 Wire bootstrap config/env loading (`USER_POOL_ID`, `USER_POOL_CLIENT_ID`, `AWS_REGION`, `STAGE`, optional log level) and dispatcher invocation in `cmd/users/main.go`.
- [X] T012 Define common 500 fallback behavior for unhandled errors with request ID logging and JSON response shaping in `internal/dispatcher/dispatcher.go` and `internal/shared/httpx/response.go`.

## Phase 3 - User Story US1: Create User (POST /users)

Goal: implement `createUser` per OpenAPI and requirements with Cognito-backed creation and `201 + Location`.

- [X] T013 [US1] Define create request/response DTO mapping for `CreateUserRequest` and `User` schemas in `internal/users/create/dto.go`.
- [X] T014 [US1] Implement create validation/parsing rules for `firstName`, `lastName`, `email`, `password`, and `Content-Type: application/json`, including malformed JSON decode handling as `400 ValidationError` in `internal/users/create/validate.go` and `internal/users/create/handler.go`.
- [X] T015 [US1] Implement accumulated field-level validation error construction (`ValidationError.errors[]` with `field` and `message`) in `internal/users/create/errors.go`.
- [X] T016 [US1] Implement Cognito create flow (`AdminCreateUser` + `AdminSetUserPassword`) and attribute mapping (`given_name`, `family_name`, `email`) in `internal/users/create/cognito.go`.
- [X] T017 [US1] Implement UUID v4 server generation for Cognito `Username` and map response `id` from Cognito username in `internal/users/create/cognito.go` and `internal/users/create/handler.go`.
- [X] T018 [US1] Implement conflict translation for duplicate-email/username cases to `409 ConflictError` schema (`error: Conflict`, `message`) in `internal/users/create/errors.go` and `internal/users/create/cognito.go`.
- [X] T019 [US1] Implement create handler response mapping to `201 Created`, `Location: /users/{id}`, and `User` body with `createdAt` from Cognito `UserCreateDate` (ISO 8601 UTC) in `internal/users/create/handler.go`.
- [X] T020 [US1] Enforce password omission from all logs and all API responses in create flow in `internal/users/create/handler.go`, `internal/users/create/dto.go`, and `internal/shared/logx/logger.go`.

## Phase 4 - User Story US2: Get User (GET /users/{userId})

Goal: implement `getUser` per OpenAPI and requirements with JWT-protected route and Cognito retrieval.

- [X] T021 [US2] Define get response DTO mapping for `User` and `NotFoundError` schemas in `internal/users/get/dto.go`.
- [X] T022 [US2] Implement `userId` path validation as UUID v4 in `internal/users/get/validate.go`.
- [X] T023 [US2] Implement Cognito retrieval using `AdminGetUser` and field mapping to API `User` schema in `internal/users/get/cognito.go`.
- [X] T024 [US2] Implement get error translation for `UserNotFoundException` -> `404 NotFoundError` schema in `internal/users/get/errors.go` and `internal/users/get/cognito.go`.
- [X] T025 [US2] Implement get handler success mapping to `200 OK` with full `User` schema (id, firstName, lastName, email, createdAt) in `internal/users/get/handler.go`.
- [X] T026 [US2] Ensure JWT auth behavior is API Gateway-managed for this route and in-Lambda unauthorized shape is available only if explicitly needed in `template.yaml` and `internal/users/get/errors.go`.

## Phase 5 - User Story US3: Update User (PATCH /users/{userId})

Goal: implement `updateUser` per OpenAPI and requirements with partial validation and conflict/not-found handling.

- [X] T027 [US3] Define update request/response DTO mapping for `UpdateUserRequest`, `User`, and error schemas in `internal/users/update/dto.go`.
- [X] T028 [US3] Implement update validation/parsing for UUID v4 `userId`, `Content-Type: application/json`, and optional fields (`firstName`, `lastName`, `email`) with schema constraints, including malformed JSON decode handling as `400 ValidationError` in `internal/users/update/validate.go` and `internal/users/update/handler.go`.
- [X] T029 [US3] Implement rejection of empty or invalid patch payloads as `400 ValidationError` with field-level entries in `internal/users/update/validate.go` and `internal/users/update/errors.go`.
- [X] T030 [US3] Implement Cognito update flow using `AdminUpdateUserAttributes` with correct attribute mapping and changed-field-only updates in `internal/users/update/cognito.go`.
- [X] T031 [US3] Implement conflict translation for duplicate email to `409 ConflictError` schema in `internal/users/update/errors.go` and `internal/users/update/cognito.go`.
- [X] T032 [US3] Implement not-found translation for missing target user to `404 NotFoundError` schema in `internal/users/update/errors.go` and `internal/users/update/cognito.go`.
- [X] T033 [US3] Implement post-update response mapping to `200 OK` with current `User` state matching schema in `internal/users/update/handler.go`.
- [X] T034 [US3] Ensure password is never accepted in update DTO and never emitted in update responses/logs in `internal/users/update/dto.go`, `internal/users/update/handler.go`, and `internal/shared/logx/logger.go`.

## Phase 6 - User Story US4: Delete User (DELETE /users/{userId})

Goal: implement `deleteUser` per OpenAPI and requirements with JWT-protected deletion and `204` semantics.

- [X] T035 [US4] Define delete input/error DTO expectations for `userId` validation and `NotFoundError` schema in `internal/users/delete/dto.go`.
- [X] T036 [US4] Implement delete validation for UUID v4 `userId` in `internal/users/delete/validate.go`.
- [X] T037 [US4] Implement Cognito deletion flow using `AdminDeleteUser` in `internal/users/delete/cognito.go`.
- [X] T038 [US4] Implement not-found translation for missing user to `404 NotFoundError` schema in `internal/users/delete/errors.go` and `internal/users/delete/cognito.go`.
- [X] T039 [US4] Implement delete handler response mapping to `204 No Content` with empty body in `internal/users/delete/handler.go`.

## Phase 7 - SAM Wiring, IAM, Auth, and Cross-Cutting Compliance

- [X] T040 Configure HTTP API routes in `template.yaml` so each operation maps to `UsersFunction` with exact method/path pairs from OpenAPI.
- [X] T041 Configure HTTP API JWT authorizer in `template.yaml` with `identitySource: $request.header.Authorization`, Cognito issuer, and app-client audience.
- [X] T042 Attach JWT authorizer to `GET/PATCH/DELETE /users/{userId}` and keep `POST /users` public in `template.yaml`.
- [X] T043 Define least-privilege IAM policy in `template.yaml` scoped to target user pool ARN with required Cognito admin actions only (`AdminCreateUser`, `AdminSetUserPassword`, `AdminGetUser`, `AdminUpdateUserAttributes`, `AdminDeleteUser`; plus `ListUsers` only if used for uniqueness strategy).
- [X] T044 Configure stage, logging settings, and required parameters/environment variables for deployment in `template.yaml`.

## Phase 8 - Testing and Specification Conformance

- [X] T045 [P] Add create slice unit tests for validation failures, happy path, conflict mapping, `Location` header, and password omission in `internal/users/create/handler_test.go`.
- [X] T046 [P] Add get slice unit tests for UUID validation, happy path, not-found mapping, and response schema fields in `internal/users/get/handler_test.go`.
- [X] T047 [P] Add update slice unit tests for optional-field validation, empty patch rejection, conflict/not-found mapping, and success response mapping in `internal/users/update/handler_test.go`.
- [X] T048 [P] Add delete slice unit tests for UUID validation, not-found mapping, and `204` empty-body behavior in `internal/users/delete/handler_test.go`.
- [X] T049 Add dispatcher tests for exact method/path routing to create/get/update/delete slice handlers in `internal/dispatcher/dispatcher_test.go`.
- [X] T050 Add integration tests against dedicated test Cognito pool for end-to-end create/get/update/delete plus conflict and not-found paths in `internal/users/integration/users_integration_test.go`.
- [X] T051 Add contract tests to verify status codes, headers, and payload schemas against `users-api.yaml` (including `ValidationError`, `ConflictError`, `UnauthorizedError`, `NotFoundError`) in `internal/users/contract/users_contract_test.go`.
- [X] T052 Add explicit tests asserting malformed JSON and non-JSON request content type return `400 ValidationError`, and that all endpoint responses set `Content-Type: application/json` in `internal/users/contract/users_contract_test.go`.
- [X] T053 Add explicit tests asserting password is never present in any response payload across create/get/update flows in `internal/users/contract/users_contract_test.go`.
- [X] T054 Add deployment validation checks for `template.yaml` route wiring, JWT authorizer attachment, and IAM action scope in `template.yaml`.

## Dependencies and Execution Order

1. Complete Phase 1 before all others.
2. Complete Phase 2 before any user-story phase.
3. US1-US4 can proceed after Phase 2; each story is independently testable.
4. Phase 7 depends on Phase 2 and should be completed before final integration/contract validation.
5. Phase 8 runs after feature implementation, with unit tests parallelizable per slice.

## Parallel Work Opportunities

- Unit test tasks T045-T048 can run in parallel.
- Slice implementation can be split by story after foundational tasks are complete:
  - US1: T013-T020
  - US2: T021-T026
  - US3: T027-T034
  - US4: T035-T039
- SAM/IAM wiring tasks T040-T044 can be handled in parallel with late-stage application test authoring, then integrated before final verification.
