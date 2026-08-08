# Users API Technical Design

## 0. Overview

The Users API is a REST API for user lifecycle management backed exclusively by Amazon Cognito User Pool data. It exposes create, read, update, and delete operations for users while enforcing JWT protection on read/update/delete operations.

### Endpoints, methods, and status codes

| Endpoint | Method | Auth | Success | Error responses |
|---|---|---|---|---|
| `/users` | `POST` | Public | `201 Created` (+ `Location` header) | `400 ValidationError`, `409 ConflictError` |
| `/users/{userId}` | `GET` | JWT required | `200 OK` | `401 UnauthorizedError`, `404 NotFoundError` |
| `/users/{userId}` | `PATCH` | JWT required | `200 OK` | `400 ValidationError`, `401 UnauthorizedError`, `404 NotFoundError`, `409 ConflictError` |
| `/users/{userId}` | `DELETE` | JWT required | `204 No Content` | `401 UnauthorizedError`, `404 NotFoundError` |

### High-level interaction

1. API Gateway HTTP API receives requests on `/users` and `/users/{userId}`.
2. JWT authorizer (Cognito User Pool issuer/audience) is applied to GET/PATCH/DELETE routes.
3. All routes invoke a single Go Lambda (provided.al2023).
4. Lambda performs internal method+path dispatch via a tiny in-process dispatcher and calls the corresponding vertical slice.
5. Each slice executes validation, Cognito Admin API calls, and response/error mapping per OpenAPI schemas.

---

## 1. Project structure

Single Go module with one Lambda entrypoint and strict slice ownership.

```text
.
├── cmd/
│   └── users/
│       └── main.go
├── internal/
│   ├── dispatcher/
│   │   ├── dispatcher.go
│   │   ├── event_adapter.go
│   │   └── route_context.go
│   ├── shared/
│   │   ├── aws/
│   │   │   └── cognito_client.go
│   │   ├── httpx/
│   │   │   ├── response.go
│   │   │   └── json.go
│   │   └── logx/
│   │       └── logger.go
│   └── users/
│       ├── create/
│       │   ├── handler.go
│       │   ├── dto.go
│       │   ├── validate.go
│       │   ├── cognito.go
│       │   ├── errors.go
│       │   └── handler_test.go
│       ├── get/
│       │   ├── handler.go
│       │   ├── dto.go
│       │   ├── validate.go
│       │   ├── cognito.go
│       │   ├── errors.go
│       │   └── handler_test.go
│       ├── update/
│       │   ├── handler.go
│       │   ├── dto.go
│       │   ├── validate.go
│       │   ├── cognito.go
│       │   ├── errors.go
│       │   └── handler_test.go
│       └── delete/
│           ├── handler.go
│           ├── dto.go
│           ├── validate.go
│           ├── cognito.go
│           ├── errors.go
│           └── handler_test.go
├── template.yaml
├── go.mod
└── go.sum
```

### Package responsibilities

- `cmd/users`: Lambda bootstrap and dependency wiring.
- `internal/dispatcher`: minimal method+path dispatch and API Gateway event adaptation.
- `internal/shared/aws`: Cognito client initialization only.
- `internal/shared/httpx`: JSON serialization and response helpers.
- `internal/shared/logx`: structured logging helpers.
- `internal/users/create|get|update|delete`: self-contained vertical slices with handler, DTOs, validation, Cognito access, business rules, errors, tests.

---

## 2. SAM template design

`template.yaml` defines:

1. `AWS::Serverless::HttpApi` for Users API routes.
2. A single `AWS::Serverless::Function` (`UsersFunction`) running Go (`provided.al2023`) with one binary artifact.
3. Cognito User Pool support via:
   - either imported existing pool/client IDs as parameters, or
   - managed pool resources if stack is responsible.
4. HTTP API JWT authorizer referencing Cognito issuer and audience.
5. Least-privilege IAM role for Cognito admin operations.
6. Stage configuration (`dev`/`prod`) and log settings.

### Route wiring

- `POST /users` -> `UsersFunction` (no JWT authorizer).
- `GET /users/{userId}` -> `UsersFunction` + JWT authorizer.
- `PATCH /users/{userId}` -> `UsersFunction` + JWT authorizer.
- `DELETE /users/{userId}` -> `UsersFunction` + JWT authorizer.

JWT authorizer config:
- `identitySource`: `$request.header.Authorization`
- `issuer`: `https://cognito-idp.${AWS::Region}.amazonaws.com/${UserPoolId}`
- `audience`: Cognito app client ID(s)

---

## 3. Dispatcher and handler design

The Lambda receives `APIGatewayV2HTTPRequest`, extracts method and raw path, and routes internally using a tiny dispatcher (no external routing library).

### Dispatch model

1. Convert API Gateway event to internal request context (method, path params, headers, body, request ID).
2. Dispatcher route match:
   - `POST /users` -> `create.Handler`
   - `GET /users/{userId}` -> `get.Handler`
   - `PATCH /users/{userId}` -> `update.Handler`
   - `DELETE /users/{userId}` -> `delete.Handler`
3. Slice returns structured result/error.
4. Dispatcher writes API Gateway response (status, headers, JSON body).

Dispatcher constraint: do not use `chi`, `gorilla/mux`, `echo`, `fiber`, or any other external router.

### Slice I/O and response mapping

- **Create slice**
  - Input: JSON body (`firstName`, `lastName`, `email`, `password`)
  - Output: `201`, `Location: /users/{id}`, body `User`
  - Errors: `400 ValidationError`, `409 ConflictError`

- **Get slice**
  - Input: path `userId`
  - Output: `200`, body `User`
  - Errors: `404 NotFoundError` (`401` primarily blocked by API Gateway authorizer)

- **Update slice**
  - Input: path `userId`, JSON body optional fields (`firstName`, `lastName`, `email`)
  - Output: `200`, body updated `User`
  - Errors: `400 ValidationError`, `404 NotFoundError`, `409 ConflictError`

- **Delete slice**
  - Input: path `userId`
  - Output: `204`, empty body
  - Errors: `404 NotFoundError`

---

## 4. Business rule design (per slice)

### createUser
- Purpose: create a new user account.
- Rules:
  - Validate required fields and formats.
  - Enforce password length 8-16.
  - Enforce unique email (conflict handling).
  - Never return password.
- Cognito calls are performed in slice-local functions.

### getUserById
- Purpose: return a user by immutable ID.
- Rules:
  - Validate `userId` UUID v4 format.
  - Return 404 if user does not exist.

### updateUser
- Purpose: apply partial updates to user profile fields.
- Rules:
  - Validate `userId` UUID v4 format.
  - Validate only provided fields.
  - Reject invalid/empty updates as validation error.
  - Enforce email uniqueness on email change.
  - Return 404 when target user is missing.

### deleteUser
- Purpose: delete user account by ID.
- Rules:
  - Validate `userId` UUID v4 format.
  - Return 404 when target user is missing.

---

## 5. Cognito integration design

### Operation mapping

| API operation | Cognito Admin API |
|---|---|
| `createUser` | `AdminCreateUser` + `AdminSetUserPassword` |
| `getUser` | `AdminGetUser` |
| `updateUser` | `AdminUpdateUserAttributes` |
| `deleteUser` | `AdminDeleteUser` |

### Attribute mapping

| API field | Cognito source |
|---|---|
| `id` | Cognito `Username` (server-generated UUID v4) |
| `firstName` | `given_name` attribute |
| `lastName` | `family_name` attribute |
| `email` | `email` attribute |
| `createdAt` | `UserCreateDate` (ISO 8601 UTC) |

### Error translation (slice-local)

- `UsernameExistsException` / duplicate-email detection -> `ConflictError` (409)
- `UserNotFoundException` -> `NotFoundError` (404)
- input shape/validation failures before Cognito call -> `ValidationError` (400)
- auth errors at API edge are handled by API Gateway JWT authorizer (401)

---

## 6. Error handling strategy

Each slice defines its own small error types and maps them to OpenAPI response schemas.

| Slice-local error type | HTTP | OpenAPI schema |
|---|---|---|
| `ValidationError` | 400 | `ValidationError` (`errors[]` with `field`, `message`) |
| `ConflictError` | 409 | `ConflictError` (`error`, `message`) |
| `UnauthorizedError` | 401 | `UnauthorizedError` (`error`, `message`) |
| `NotFoundError` | 404 | `NotFoundError` (`error`, `message`) |

Unhandled/internal errors should be logged with request ID and returned as 500 (outside explicitly modeled OpenAPI responses, but required for runtime safety).

---

## 7. Input validation strategy

Validation is slice-local and performed before Cognito calls.

- `firstName`: required on create, optional on update, length 1-100.
- `lastName`: required on create, optional on update, length 1-100.
- `email`: required on create, optional on update, RFC-like email format.
- `password`: required on create only, length 8-16, never in response/log.
- `userId`: required on path for get/update/delete, UUID v4.
- `Content-Type`: must be `application/json` for request bodies, otherwise 400.

Validation failures are accumulated into the OpenAPI `ValidationError.errors` array.

---

## 8. Security and authorization

- **Public endpoint**: `POST /users`.
- **Protected endpoints**: `GET`, `PATCH`, `DELETE` on `/users/{userId}`.
- API Gateway JWT authorizer validates bearer token from `Authorization` header.
- Issuer and audience are configured from Cognito User Pool and app client.

401 behavior:
- Missing/invalid JWT is rejected by API Gateway before Lambda invocation.
- If any in-Lambda auth checks are needed later, they must return `UnauthorizedError` schema.

---

## 9. IAM roles

Lambda execution role uses least privilege with actions scoped to the target user pool ARN:

- `cognito-idp:AdminCreateUser`
- `cognito-idp:AdminSetUserPassword`
- `cognito-idp:AdminGetUser`
- `cognito-idp:AdminUpdateUserAttributes`
- `cognito-idp:AdminDeleteUser`
- `cognito-idp:ListUsers` (only if required for deterministic email uniqueness check on update/create)

No wildcard resources or unrelated actions.

---

## 10. Non-functional aspects

- **Logging**: structured logs with request ID/correlation ID, method, route, status, latency; never log password or raw JWT.
- **Metrics**: request count, p50/p95 latency, 4xx/5xx rates, per-operation error rates, cold starts.
- **Configuration** (SAM params/env vars): `USER_POOL_ID`, `USER_POOL_CLIENT_ID`, `AWS_REGION`, `STAGE`, optional log level.
- **Cold-start optimization**: single binary, minimal dependencies, Cognito client initialized once per execution environment.

---

## 11. Testing strategy

1. **Unit tests per slice**
   - request parsing/validation
   - happy-path response mapping
   - Cognito exception -> domain error -> HTTP mapping
2. **Integration tests**
   - run against dedicated test Cognito User Pool
   - cover create/get/update/delete and conflict/not-found flows
3. **Contract tests**
   - verify status codes, payload schemas, and headers (`Location`) against `users-api.yaml`
   - verify password never appears in any response

---

## 12. Assumptions and open questions

### Assumptions

1. `userId` is implemented as Cognito `Username`, generated as UUID v4 by Lambda at creation time.
2. `createdAt` is derived from Cognito `UserCreateDate`.
3. `firstName`/`lastName` map to Cognito `given_name`/`family_name`.
4. A Cognito app client exists for JWT audience configuration.

### Open questions

1. Should the stack create Cognito resources or always reference pre-existing `UserPoolId` and `UserPoolClientId`?
2. For strict OpenAPI 401 body shape, is API Gateway default JWT 401 payload acceptable, or is custom gateway response behavior required?
3. Should email uniqueness rely solely on Cognito pool configuration (aliases/attributes), or should Lambda explicitly check with `ListUsers` for deterministic 409 behavior?

---

## 13. Implementation task list for an AI coding agent

1. Create `cmd/users/main.go` to initialize config, logger, Cognito client, dispatcher, and Lambda handler.
2. Create `internal/shared/aws/cognito_client.go` for AWS SDK v2 config loading and Cognito client construction.
3. Create `internal/shared/httpx/response.go` and `internal/shared/httpx/json.go` for API Gateway response helpers.
4. Create `internal/shared/logx/logger.go` for structured logging with request IDs.
5. Create `internal/dispatcher/dispatcher.go` with minimal method+path matching for POST/GET/PATCH/DELETE mappings.
6. Create `internal/dispatcher/event_adapter.go` and `internal/dispatcher/route_context.go` to adapt API Gateway events to dispatcher inputs.
7. Implement create slice files in `internal/users/create/` (`dto.go`, `validate.go`, `cognito.go`, `errors.go`, `handler.go`) including `AdminCreateUser` + `AdminSetUserPassword`, 201 response, and `Location` header.
8. Implement get slice files in `internal/users/get/` for UUID validation, `AdminGetUser`, and 200/404 mapping.
9. Implement update slice files in `internal/users/update/` for partial validation, `AdminUpdateUserAttributes`, email conflict handling, and 200/400/404/409 mapping.
10. Implement delete slice files in `internal/users/delete/` for UUID validation, `AdminDeleteUser`, and 204/404 mapping.
11. Add unit tests per slice (`handler_test.go`) covering success, validation failures, and Cognito error translation.
12. Add integration tests against test Cognito pool for full CRUD and edge cases.
13. Define `template.yaml` with one `AWS::Serverless::Function`, HTTP API routes, JWT authorizer on protected routes, IAM least-privilege permissions, and required parameters/env vars.
14. Add OpenAPI contract tests to validate status codes, payloads, and headers against `users-api.yaml`.
