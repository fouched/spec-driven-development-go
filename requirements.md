# Users API - Requirements (Design-First)

This document is derived from users-api.yaml (OpenAPI 3.0.3) and follows a Design-First workflow. It defines functional, non-functional, and data requirements for a Users API implemented on AWS Lambda (Go runtime) with Amazon Cognito as the system of record.

## Architecture & Constraints
- Runtime: AWS Lambda (provided.al2023)
- Language: Go (idiomatic, minimal architecture, explicit error handling)
- Build: Go modules (go mod)
- Packaging: single static Go binary per Lambda function
- IaC: AWS SAM (Serverless Application Model)
- API Layer: Amazon API Gateway (HTTP API)
- Authentication: Amazon Cognito User Pool; API Gateway JWT (Bearer) authorizer
- Data store: Amazon Cognito only. No additional databases or external identity providers.
- AWS SDK: AWS SDK for Go v2
- Code style: small focused packages, minimal layers, clear separation of handler vs. service logic

## High-level Design (Design-First)
- API contract is authoritative (users-api.yaml). Implementation must conform exactly to request/response schemas, status codes, and error formats.
- Handlers validate input strictly according to schema before calling Cognito.
- All user data (create, read, update, delete) is stored and retrieved via Amazon Cognito Admin APIs (AdminCreateUser, AdminGetUser, AdminUpdateUserAttributes, AdminDeleteUser or appropriate Cognito SDK calls), or the appropriate user-pool APIs when allowed.

## Endpoints (summary extracted from OpenAPI)
1) POST /users
- Description: Create a new user
- Authentication: Public (no JWT required)
- Request body: CreateUserRequest
  - required: firstName, lastName, email, password
  - fields:
    - firstName: string, minLength 1, maxLength 100
    - lastName: string, minLength 1, maxLength 100
    - email: string, format email
    - password: string, minLength 8, maxLength 16
- Responses:
  - 201 Created: body -> User (id, firstName, lastName, email, createdAt). Location header pointing to /users/{id}
  - 400 Bad Request: ValidationError ({ errors: [{field, message}] })
  - 409 Conflict: ConflictError ({ error, message }) when email already exists
- Business rules:
  - Email must be unique in Cognito user pool. If Cognito reports a duplicate, map to 409.
  - Password constraint enforced locally prior to Cognito call; Cognito password policy must be compatible.

2) GET /users/{userId}
- Description: Retrieve user details
- Authentication: Protected (requires valid Cognito JWT)
- Path parameter: userId (uuid)
- Responses:
  - 200 OK: User
  - 401 Unauthorized: UnauthorizedError ({ error, message }) when JWT missing/invalid
  - 404 Not Found: NotFoundError ({ error, message }) when user absent in Cognito
- Business rules:
  - Validate JWT via API Gateway authorizer; handler should still verify token claims if necessary (e.g., sub matches userId) depending on authorization rules.

3) PATCH /users/{userId}
- Description: Update user fields
- Authentication: Protected (requires valid Cognito JWT)
- Path parameter: userId (uuid)
- Request body: UpdateUserRequest (any of firstName, lastName, email)
  - firstName: string, minLength 1, maxLength 100
  - lastName: string, minLength 1, maxLength 100
  - email: string, format email
- Responses:
  - 200 OK: User
  - 400 Bad Request: ValidationError
  - 401 Unauthorized: UnauthorizedError
  - 404 Not Found: NotFoundError
  - 409 Conflict: ConflictError when email already in use
- Business rules:
  - Partial updates allowed; only provided fields are changed in Cognito user attributes.
  - Email changes must be checked for uniqueness; if conflict, return 409.

4) DELETE /users/{userId}
- Description: Delete user
- Authentication: Protected (requires valid Cognito JWT)
- Path parameter: userId (uuid)
- Responses:
  - 204 No Content: success
  - 401 Unauthorized: UnauthorizedError
  - 404 Not Found: NotFoundError
- Business rules:
  - Deletion uses Cognito admin delete or user delete API; no account soft-delete unless explicitly required by product (not in scope here).

## Schemas & Validation Rules (derived from OpenAPI)
- User
  - id: uuid (server-generated)
  - firstName: string, required, 1..100 chars
  - lastName: string, required, 1..100 chars
  - email: string, required, format: email (RFC 5322-ish); stored in Cognito email attribute
  - createdAt: string, date-time (ISO 8601 with timezone)

- CreateUserRequest
  - required: firstName, lastName, email, password
  - password: string, minLength 8, maxLength 16
  - email: must pass a strict email regex (use net/mail.ParseAddress for validation in Go)

- UpdateUserRequest
  - any of firstName, lastName, email
  - if provided, firstName/lastName must be 1..100 chars; email must validate as email

- Validation implementation notes:
  - Use explicit checks in handlers/services (avoid relying solely on auto-generated validation).
  - Return 400 with ValidationError listing all failed fields and messages.
  - Trim leading/trailing whitespace from string inputs before validation.

## Authentication & Authorization Rules
- Public endpoints:
  - POST /users (user registration)
- Protected endpoints (require valid Cognito JWT via API Gateway authorizer):
  - GET /users/{userId}
  - PATCH /users/{userId}
  - DELETE /users/{userId}
- Authorization considerations (implementation choice to document):
  - Require a valid JWT. Protected endpoints accept admin tokens that may manage any user. Implementations SHOULD allow tokens with admin claims/scopes to operate on arbitrary user IDs. If a stricter self-access policy is later required, it can be added to enforce that the token "sub" equals the requested userId and return 403 Forbidden when there is a mismatch.

## Error Handling (mapping and format)
- Validation errors -> 400 Bad Request
  - Response: ValidationError
  - Business rule: If any request field fails validation, respond 400 with errors array containing {field, message} entries for each failure.

- Conflict errors -> 409 Conflict
  - Response: ConflictError
  - Business rule: When attempting to create or update an email that already exists in the Cognito user pool, return 409 with a clear message.

- Unauthorized -> 401 Unauthorized
  - Response: UnauthorizedError
  - Business rule: Missing or invalid JWT token results in 401. API Gateway authorizer should normally block; handlers must also surface 401 for missing/invalid tokens if they reach the function.

- Not Found -> 404 Not Found
  - Response: NotFoundError
  - Business rule: When a userId is not present in Cognito, return 404.

- Delete success -> 204 No Content
  - Response body: none

- Implementation error handling guidelines:
  - Map upstream Cognito errors to these business-level errors. For unexpected/internal errors, return 500 Internal Server Error with minimal info and log detailed error for diagnostics.
  - Always return JSON error bodies matching the schemas in OpenAPI for 4xx responses.

## Non-Functional Requirements
- Cold-start awareness:
  - Keep Lambda package small (single binary). Avoid heavy init work on cold start.
  - Lazy-load or reuse Cognito client across invocations (use global SDK client to benefit from connection reuse).
  - Set memory and timeout to balance latency and cold-start: document expected limits (e.g., 128–512MB depending on performance needs).

- IAM least-privilege:
  - Lambda execution role must only allow necessary Cognito actions on the specific user-pool ARN(s): e.g., cognito-idp:AdminCreateUser, AdminGetUser, AdminUpdateUserAttributes, AdminDeleteUser, ListUsers (if used), GetUser. Also allow logs:CreateLogStream, logs:PutLogEvents and STS:GetCallerIdentity if needed.
  - Do not grant wildcard access to unrelated services.

- Deployment artifact:
  - Single Go binary per Lambda; use go build -ldflags "-s -w" to minimize size.

- Observability & logging:
  - Structured logs (JSON) containing correlation id (from request context), request id, operation, and non-sensitive attributes. Never log passwords or full JWTs.
  - Instrumentation hooks for metrics (cold start counter, latency histogram, error counts) to CloudWatch.

- Security & secrets:
  - No secrets in repo. Use SAM parameter store or Secrets Manager for any sensitive config not provided by environment.
  - Ensure TLS enforced by API Gateway (HTTPS only).

## Data Management Requirements
- Amazon Cognito is the only system of record for user data.
- Implementation must use Cognito APIs to create, read, update, and delete user records and attributes.
- No separate database or persistence allowed.
- No external identity provider integrations are in scope or allowed for this implementation.
- For uniqueness checks, rely on Cognito behavior (sign-up failure or ListUsers search) and map results to 409 per spec.

## Out of Scope
- Email verification flows
- Password reset flows
- Social login / external identity providers
- Multifactor authentication (MFA)

## Acceptance Criteria (EARS notation)
WHEN a client POSTs a valid CreateUserRequest THE SYSTEM SHALL create a user in Cognito, return 201, set Location header to /users/{id}, and return the created User JSON.

WHEN a client POSTs an invalid CreateUserRequest (missing or invalid fields) THE SYSTEM SHALL return 400 with a ValidationError listing each invalid field and message.

WHEN a client POSTs CreateUserRequest with an email already present in Cognito THE SYSTEM SHALL return 409 with a ConflictError describing the email conflict.

WHEN a client calls GET /users/{userId} with a valid JWT THE SYSTEM SHALL return 200 with the User JSON if the user exists.

WHEN a client calls GET /users/{userId} without a valid JWT THE SYSTEM SHALL return 401 with UnauthorizedError.

WHEN a client calls GET/PATCH/DELETE /users/{userId} for a non-existent user THE SYSTEM SHALL return 404 with NotFoundError.

WHEN a client PATCHes /users/{userId} with invalid update data THE SYSTEM SHALL return 400 with ValidationError.

WHEN a client PATCHes /users/{userId} attempting to set an email that already exists THE SYSTEM SHALL return 409 with ConflictError.

WHEN a client DELETEs /users/{userId} with a valid JWT and the user exists THE SYSTEM SHALL delete the user from Cognito and return 204 No Content.

WHEN any unexpected internal error occurs THE SYSTEM SHALL return 500 Internal Server Error and ensure the internal error detail is logged securely (no sensitive data in logs).

## Implementation Notes / Questions
- Authorization scope: Protected endpoints require a valid JWT. Admin tokens are allowed and MAY manage any user record (no automatic enforcement that token "sub" equals userId). If organization policy requires self-access-only behavior, add a configurable enforcement to compare token "sub" to userId and return 403 when they differ.
- Cognito password policy alignment: The Cognito user pool password policy MUST be configured to allow passwords between 8 and 16 characters to match the OpenAPI contract. The implementation MUST validate password length locally and reject requests that don't meet 8–16 characters before calling Cognito.

---
Generated from users-api.yaml (OpenAPI 3.0.3). If any schema or status-code mismatch is discovered during implementation, the OpenAPI file is the source of truth and requirements must be updated accordingly.
