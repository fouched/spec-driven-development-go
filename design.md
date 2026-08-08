Using the attached OpenAPI specification (users-api.yaml) and requirements document (requirements.md),
generate a technical design document named design.md for the Users API.

The implementation MUST follow a strict Vertical Slice Architecture (VSA).  
Do NOT generate a layered architecture.  
Do NOT create shared service layers, repositories, or global DTOs.

Each slice MUST contain:
- its own handler
- its own DTOs
- its own validation rules
- its own Cognito integration logic
- its own business rules
- its own slice-local error types
- its own tests

Shared code is allowed ONLY for:
- AWS SDK client creation
- HTTP response helpers
- logging helpers

The tech stack is:

- Runtime: AWS Lambda using the Go runtime (provided.al2023)
- Language: Go (idiomatic, minimal architecture)
- Infrastructure as code: AWS SAM (Serverless Application Model)
- API layer: Amazon API Gateway (HTTP API)
- Authentication: Amazon Cognito User Pool with a JWT authorizer
- Data storage: Cognito is the ONLY system of record
- Build tool: Go modules
- AWS SDK: AWS SDK for Go v2

Additional constraints:

- One AWS Lambda function per API operation (POST, GET, PATCH, DELETE).
- Each Lambda must have its own main.go under cmd/<operation>/main.go.
- No database other than Cognito.
- All CRUD operations must use Cognito Admin APIs.
- All responses MUST match the OpenAPI spec exactly.

The design document MUST include:

0. Overview
1. Project structure (strict VSA)
2. SAM template design
3. Handler design per slice
4. Business rule design per slice
5. Cognito integration design per slice
6. Error handling strategy
7. Validation strategy
8. Security and authorization
9. IAM roles
10. Non-functional requirements
11. Testing strategy
12. Assumptions and open questions
13. Implementation task list for an AI coding agent

Important rules:

- DO NOT introduce a service layer.
- DO NOT introduce a repository interface.
- DO NOT introduce global DTOs or validators.
- DO NOT invent endpoints or fields not in the OpenAPI spec.
- If something is unclear, ask a question.

Generate the complete design.md file.
