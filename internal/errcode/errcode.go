package errcode

import "errors"

type ErrorCode struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	err     error  // Underlying error
}

func (e ErrorCode) Error() string {
	if e.err != nil {
		return e.Message + ": " + e.err.Error()
	}
	return e.Message
}

func (e ErrorCode) Is(target error) bool {
	// Check if target is also an ErrorCode
	if targetErr, ok := target.(ErrorCode); ok {
		return e.Code == targetErr.Code
	}

	// Check if target is a pointer to ErrorCode
	if targetErr, ok := target.(*ErrorCode); ok {
		return e.Code == targetErr.Code
	}

	// Fall back to checking underlying error
	return errors.Is(e.err, target)
}

// WithError returns a new ErrorCode with the given error
func (e ErrorCode) WithError(err error) ErrorCode {
	return ErrorCode{
		Code:    e.Code,
		Message: e.Message,
		err:     err,
	}
}

// Common errors
var (
	OK                = ErrorCode{0, "Success", nil}
	InvalidParam      = ErrorCode{1001, "Invalid parameter", nil}
	InternalServerErr = ErrorCode{1002, "Internal server error", nil}
	NotFound          = ErrorCode{1003, "Not found", nil}
	Unauthorized      = ErrorCode{1004, "Unauthorized", nil}
	Forbidden         = ErrorCode{1005, "Forbidden", nil}
	Limiter           = ErrorCode{1006, "Limiter", nil}
	DataConvertErr    = ErrorCode{1007, "Data convert error", nil}
	InvalidPassword   = ErrorCode{1008, "Invalid password", nil}
	UserInactive      = ErrorCode{1009, "User inactive", nil}
	TokenInvalid      = ErrorCode{1010, "Token invalid", nil}
)

// File related errors
var (
	FileNotFound           = ErrorCode{2001, "File not found", nil}
	FileConflict           = ErrorCode{2002, "File already exists", nil}
	FileMetaErr            = ErrorCode{2003, "File metadata error", nil}
	FileDataIntegrityErr   = ErrorCode{2004, "File data integrity error", nil}
	FileNotUploaded        = ErrorCode{2005, "File not uploaded", nil}
	FilePartNotAllUploaded = ErrorCode{2006, "File part not all uploaded", nil}
	FilePartBlobNotFound   = ErrorCode{2007, "File part blob not found", nil}
)

// Chunk upload errors
var (
	ChunkMissing     = ErrorCode{3001, "Chunk is missing", nil}
	ChunkPrepareErr  = ErrorCode{3002, "Chunk prepare error", nil}
	ChunkUploadFail  = ErrorCode{3003, "Chunk upload failed", nil}
	ChunkInvalid     = ErrorCode{3004, "Invalid chunk number", nil}
	PartHashMismatch = ErrorCode{3005, "Part hash mismatch", nil}
	PartSizeMismatch = ErrorCode{3006, "Part size mismatch", nil}
	FileBlobExists   = ErrorCode{3007, "File blob exists", nil}
)

// S3 errors
var (
	S3ClientNotFound  = ErrorCode{4000, "S3 client not found", nil}
	S3BucketNotFound  = ErrorCode{4001, "S3 bucket not found", nil}
	S3BucketCreateErr = ErrorCode{4002, "S3 bucket create error", nil}
	S3UploadError     = ErrorCode{4003, "S3 upload failed", nil}
	S3ReadError       = ErrorCode{4004, "S3 read failed", nil}
	S3ObjectExists    = ErrorCode{4005, "S3 object exists", nil}
	S3ObjectDeleteErr = ErrorCode{4006, "S3 object delete error", nil}
)

// Database errors
var (
	DBError = ErrorCode{5001, "Database error", nil}
)

// Fast upload errors
var (
	FastUploadWorkerNotFound  = ErrorCode{6001, "Fast upload worker not found", nil}
	FastUploadWorkerAddErr    = ErrorCode{6002, "Fast upload worker add error", nil}
	FastUploadWorkerHandleErr = ErrorCode{6003, "Fast upload worker handle error", nil}
)

// Role errors
var (
	RoleNameAlreadyExists = ErrorCode{7001, "Role name already exists", nil}
	RoleParentNotFound    = ErrorCode{7002, "Role parent not found", nil}
	RoleNotFound          = ErrorCode{7003, "Role not found", nil}
	RoleHasChildren       = ErrorCode{7004, "Role has children", nil}
	RoleAssignedToUsers   = ErrorCode{7005, "Role assigned to users", nil}
	RoleIsSystem          = ErrorCode{7006, "Role is system", nil}
)

// Menu errors
var (
	MenuNotFound                = ErrorCode{8001, "Menu not found", nil}
	MenuNameOrPathAlreadyExists = ErrorCode{8002, "Menu name or path already exists", nil}
	MenuHasChildren             = ErrorCode{8003, "Menu has children", nil}
	MenuParentNotFound          = ErrorCode{8004, "Menu parent not found", nil}
)

// Api errors
var (
	ApiNotFound                = ErrorCode{9000, "Api not found", nil}
	ApiNameOrPathAlreadyExists = ErrorCode{9001, "Api name or path already exists", nil}
)

// User errors
var (
	UserNotFound            = ErrorCode{10001, "User not found", nil}
	UsernameAlreadyExists   = ErrorCode{10002, "Username already exists", nil}
	UserHasSystemOrRootRole = ErrorCode{10003, "User has system or root role", nil}
)
