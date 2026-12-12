package apperror

// Every error code used by the application is declared here (one list for the whole app).
const (
	CodeValidation       = "VALIDATION_FAILED"
	CodeBadRequest       = "BAD_REQUEST"
	CodeNotFound         = "NOT_FOUND"
	CodeForbidden        = "FORBIDDEN"
	CodeUnauthorized     = "UNAUTHORIZED"
	CodeInternal         = "INTERNAL"
	CodeDuplicate        = "DUPLICATE"
	CodeInvalidReference = "INVALID_REFERENCE"
	CodeRateLimited      = "RATE_LIMITED"
	CodePayloadTooLarge  = "PAYLOAD_TOO_LARGE"
	CodeVersionConflict  = "VERSION_CONFLICT"
	CodeCSRF             = "CSRF_CHECK_FAILED"
	CodeCompanySuspended = "COMPANY_SUSPENDED"
	CodeRule             = "BUSINESS_RULE"

	CodeInvalidCredentials = "AUTH_INVALID_CREDENTIALS"
	CodeAccountLocked      = "AUTH_ACCOUNT_LOCKED"
)
