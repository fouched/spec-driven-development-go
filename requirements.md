# Users API - Requirements Document

## Overview
The Users API is a RESTful microservice for managing user accounts. It provides endpoints to create, retrieve, update, and delete users with JWT authentication and input validation.

---

## Functional Requirements

### FR-1: User Resource Schema
The User resource must contain the following fields:
- **id**: Server-generated UUID v4 string (immutable)
- **firstName**: String, 1–100 characters (required)
- **lastName**: String, 1–100 characters (required)
- **email**: Valid email address, unique per system (required)
- **createdAt**: ISO 8601 date-time string with timezone (server-generated, immutable)

The password field must NEVER be returned in any API response.

### FR-2: Create User Endpoint (POST /users)
**Description**: Create a new user account.

**HTTP Method**: POST  
**Path**: /users  
**Authentication**: Public (no authentication required)  

**Request Body**:
```json
{
  "firstName": "string (1-100 chars)",
  "lastName": "string (1-100 chars)",
  "email": "string (valid email)",
  "password": "string (8-16 chars)"
}
```

**Success Response**:
- **HTTP Status**: 201 Created
- **Headers**: Location header containing the URI of the newly created user (`/users/{id}`)
- **Response Body**: Complete User object (id, firstName, lastName, email, createdAt)

**Error Responses**:
- **HTTP Status 400 - Validation Error**: Returned when request data fails validation
  - Response body: ValidationError schema with array of field-level errors
  - Reasons: invalid firstName/lastName length, invalid email format, invalid password length
  
- **HTTP Status 409 - Conflict Error**: Returned when email already exists
  - Response body: ConflictError schema with "Conflict" error type and descriptive message

### FR-3: Get User Endpoint (GET /users/{userId})
**Description**: Retrieve user details by ID.

**HTTP Method**: GET  
**Path**: /users/{userId}  
**Authentication**: Required (JWT bearer token)  
**Path Parameter**: userId (UUID v4 format)

**Success Response**:
- **HTTP Status**: 200 OK
- **Response Body**: Complete User object (id, firstName, lastName, email, createdAt)

**Error Responses**:
- **HTTP Status 401 - Unauthorized Error**: Returned when JWT is invalid or missing
  - Response body: UnauthorizedError schema with "Unauthorized" error type and descriptive message

- **HTTP Status 404 - Not Found Error**: Returned when user does not exist
  - Response body: NotFoundError schema with "Not Found" error type and descriptive message

### FR-4: Update User Endpoint (PATCH /users/{userId})
**Description**: Update user information (firstName, lastName, email).

**HTTP Method**: PATCH  
**Path**: /users/{userId}  
**Authentication**: Required (JWT bearer token)  
**Path Parameter**: userId (UUID v4 format)  

**Request Body** (all fields optional):
```json
{
  "firstName": "string (1-100 chars, optional)",
  "lastName": "string (1-100 chars, optional)",
  "email": "string (valid email, optional)"
}
```

**Success Response**:
- **HTTP Status**: 200 OK
- **Response Body**: Updated User object with current state (id, firstName, lastName, email, createdAt)

**Error Responses**:
- **HTTP Status 400 - Validation Error**: Returned when updated data fails validation
  - Response body: ValidationError schema with array of field-level errors
  - Reasons: invalid firstName/lastName length, invalid email format

- **HTTP Status 401 - Unauthorized Error**: Returned when JWT is invalid or missing
  - Response body: UnauthorizedError schema with "Unauthorized" error type and descriptive message

- **HTTP Status 404 - Not Found Error**: Returned when user does not exist
  - Response body: NotFoundError schema with "Not Found" error type and descriptive message

- **HTTP Status 409 - Conflict Error**: Returned when updated email already exists
  - Response body: ConflictError schema with "Conflict" error type and descriptive message

### FR-5: Delete User Endpoint (DELETE /users/{userId})
**Description**: Delete a user account.

**HTTP Method**: DELETE  
**Path**: /users/{userId}  
**Authentication**: Required (JWT bearer token)  
**Path Parameter**: userId (UUID v4 format)  

**Success Response**:
- **HTTP Status**: 204 No Content
- **Response Body**: None

**Error Responses**:
- **HTTP Status 401 - Unauthorized Error**: Returned when JWT is invalid or missing
  - Response body: UnauthorizedError schema with "Unauthorized" error type and descriptive message

- **HTTP Status 404 - Not Found Error**: Returned when user does not exist
  - Response body: NotFoundError schema with "Not Found" error type and descriptive message

---

## Authentication & Authorization Requirements

### AR-1: Public Endpoint
- POST /users is publicly accessible and does not require authentication

### AR-2: Protected Endpoints
- GET /users/{userId} requires valid JWT authentication
- PATCH /users/{userId} requires valid JWT authentication
- DELETE /users/{userId} requires valid JWT authentication

### AR-3: JWT Bearer Token
- Authentication must use HTTP Bearer scheme with JWT tokens
- Invalid or missing tokens must return 401 Unauthorized response

---

## Input Validation Requirements

### VR-1: firstName Field
- Required for POST /users
- Optional for PATCH /users/{userId}
- Must be 1–100 characters
- Must not be null or empty

### VR-2: lastName Field
- Required for POST /users
- Optional for PATCH /users/{userId}
- Must be 1–100 characters
- Must not be null or empty

### VR-3: email Field
- Required for POST /users
- Optional for PATCH /users/{userId}
- Must be a valid email address format
- Must be unique across all users in the system
- Must not be null or empty

### VR-4: password Field
- Required for POST /users only (not sent in PATCH requests)
- Must be 8–16 characters in length
- Must not be null or empty
- Must NEVER be returned in any response

### VR-5: userId Path Parameter
- Must be a valid UUID v4 format
- Must reference an existing user (404 if not found)

---

## Error Handling Requirements

### ER-1: Validation Error (400)
When request validation fails, return HTTP 400 with ValidationError response containing:
- Array of error objects, each with:
  - **field**: Name of the field that failed validation
  - **message**: Human-readable validation error message

### ER-2: Conflict Error (409)
When a resource conflict occurs (email already exists), return HTTP 409 with ConflictError response containing:
- **error**: "Conflict" (fixed string)
- **message**: Human-readable description of the conflict

### ER-3: Unauthorized Error (401)
When authentication fails or token is invalid/missing, return HTTP 401 with UnauthorizedError response containing:
- **error**: "Unauthorized" (fixed string)
- **message**: Human-readable description of the authentication issue

### ER-4: Not Found Error (404)
When a requested resource does not exist, return HTTP 404 with NotFoundError response containing:
- **error**: "Not Found" (fixed string)
- **message**: Human-readable description indicating which resource was not found

### ER-5: Content Type
- All requests must use `application/json` content type
- All responses must use `application/json` content type
- Requests with non-JSON content type should be rejected with 400 Bad Request

---

## Non-Functional Requirements

### NFR-1: Lambda Cold-Start Performance
The system must be designed to minimize Lambda cold-start latency. All components must be optimized for rapid initialization.

### NFR-2: IAM Least-Privilege
- Lambda execution role must follow the principle of least privilege
- IAM permissions must be restricted to only the operations required by the Users API
- No wildcard (*) permissions should be used

### NFR-3: Deployment Artifact Size
- Deployment artifact must be a single, self-contained binary
- Binary size must be minimal to reduce cold-start time and deployment overhead

### NFR-4: Logging and Observability
- All requests and responses must be logged
- Error conditions must be logged with appropriate severity levels
- Logs must include correlation IDs or request IDs for tracing

### NFR-5: Response Time
- API endpoints must respond within acceptable latency bounds
- Cold-start must not degrade user experience significantly

---

## Data Management Requirements

### DR-1: User Data Storage
- User data must be stored only in Cognito user pools
- No relational database storage is allowed
- No file-based persistence is allowed

### DR-2: CRUD Operations via Cognito
- All user creation must use Cognito APIs
- All user retrieval must use Cognito APIs
- All user updates must use Cognito APIs
- All user deletion must use Cognito APIs

### DR-3: Identity Provider Integration
- Cognito is the ONLY identity provider
- No external identity provider integrations are supported
- No third-party authentication services are allowed

### DR-4: Password Management
- Passwords are handled by Cognito's secure password management
- API should never directly access or store passwords
- Cognito handles password hashing and security

---

## Out-of-Scope Items

The following features are explicitly out of scope and must NOT be implemented:

- **Email Verification**: Email ownership verification workflows are not required
- **Password Reset**: Password reset functionality is not included
- **Social Login**: Social authentication providers (Google, Facebook, etc.) are not supported
- **Multi-Factor Authentication (MFA)**: MFA setup and enforcement are not included

---

## Acceptance Criteria (EARS Notation)

### AC-1: User Creation
WHEN a POST request is made to /users with valid firstName, lastName, email, and password  
THE SYSTEM SHALL create a new user in Cognito and return HTTP 201 with the User object and Location header

WHEN a POST request is made to /users with invalid field values  
THE SYSTEM SHALL return HTTP 400 with ValidationError containing field-level error details

WHEN a POST request is made to /users with an email that already exists  
THE SYSTEM SHALL return HTTP 409 with ConflictError

### AC-2: User Retrieval
WHEN a GET request is made to /users/{userId} with a valid JWT token and valid userId  
THE SYSTEM SHALL return HTTP 200 with the User object

WHEN a GET request is made to /users/{userId} without a valid JWT token  
THE SYSTEM SHALL return HTTP 401 with UnauthorizedError

WHEN a GET request is made to /users/{userId} with a userId that does not exist  
THE SYSTEM SHALL return HTTP 404 with NotFoundError

### AC-3: User Update
WHEN a PATCH request is made to /users/{userId} with a valid JWT token and valid update data  
THE SYSTEM SHALL update the user in Cognito and return HTTP 200 with the updated User object

WHEN a PATCH request is made to /users/{userId} with invalid field values  
THE SYSTEM SHALL return HTTP 400 with ValidationError containing field-level error details

WHEN a PATCH request is made to /users/{userId} with an email that already exists  
THE SYSTEM SHALL return HTTP 409 with ConflictError

WHEN a PATCH request is made to /users/{userId} without a valid JWT token  
THE SYSTEM SHALL return HTTP 401 with UnauthorizedError

WHEN a PATCH request is made to /users/{userId} with a userId that does not exist  
THE SYSTEM SHALL return HTTP 404 with NotFoundError

### AC-4: User Deletion
WHEN a DELETE request is made to /users/{userId} with a valid JWT token and valid userId  
THE SYSTEM SHALL delete the user from Cognito and return HTTP 204 with no response body

WHEN a DELETE request is made to /users/{userId} without a valid JWT token  
THE SYSTEM SHALL return HTTP 401 with UnauthorizedError

WHEN a DELETE request is made to /users/{userId} with a userId that does not exist  
THE SYSTEM SHALL return HTTP 404 with NotFoundError

### AC-5: Password Handling
WHEN a POST request is made to /users with a password field  
THE SYSTEM SHALL accept the password for user creation

WHEN any user object is returned in any response  
THE SYSTEM SHALL NOT include the password field in the response

### AC-6: Email Uniqueness
WHEN a user is created or updated with an email address  
THE SYSTEM SHALL ensure the email is unique across all users

WHEN a duplicate email is detected  
THE SYSTEM SHALL return HTTP 409 with ConflictError

---

## Notes

- This document mirrors the OpenAPI specification exactly (users-api.yaml is the source of truth)
- Implementation details, architectural decisions, and technology choices are documented separately in design.md
- All responses must use consistent JSON formatting with the schemas defined in users-api.yaml
