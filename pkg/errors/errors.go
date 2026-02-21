package errors

// Error messages - Single source of truth for all error messages
const (
	// Common errors
	ErrInternalServer     = "Internal server error"
	ErrInvalidRequest     = "Invalid request format"
	ErrUnauthorized       = "Unauthorized access"
	ErrForbidden          = "Access forbidden"
	ErrNotFound           = "Resource not found"
	ErrInvalidEndpoint    = "Invalid endpoint or method"

	// Authentication errors
	ErrInvalidCredentials = "Invalid email or password"
	ErrMissingAuthHeader  = "Missing authorization header"
	ErrInvalidAuthFormat  = "Invalid authorization header format"
	ErrInvalidToken       = "Invalid or expired token"
	ErrInvalidTokenClaims = "Invalid token claims"
	ErrUserIDNotInToken   = "User ID not found in token"
	ErrInvalidUserIDFormat = "Invalid user ID format"
	ErrInvalidSigningMethod = "Invalid token signing method"

	// User errors
	ErrHashPassword       = "Failed to hash password"
	ErrCreateUser         = "Failed to create user"
	ErrFindUser           = "Failed to find user"
	ErrDeleteUser         = "Failed to delete user"
	ErrInvalidUserID      = "Invalid user ID"
	ErrUnauthorizedDelete = "You can only delete your own account"

	// Attendance errors
	ErrCreateAttendance   = "Failed to create attendance"
	ErrUpdateCheckout     = "Failed to update checkout"
	ErrDeleteAttendance   = "Failed to delete attendance"
	ErrInvalidAttendanceID = "Invalid attendance ID"

	// JWT errors
	ErrGenerateToken      = "Failed to generate token"
)

// Success messages
const (
	MsgUserRegistered        = "User registered successfully"
	MsgUserDeleted          = "User deleted successfully"
	MsgLoginSuccess         = "Login successful"
	MsgAttendanceCreated    = "Attendance created successfully"
	MsgCheckoutSuccess      = "Checkout successful"
	MsgAttendanceDeleted    = "Attendance deleted successfully"
)
