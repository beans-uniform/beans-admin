package errcode

func ConvertToErrorCode(err any) ErrorCode {
	if err != nil {
		rvErr, ok := err.(ErrorCode)
		if ok {
			return rvErr
		}
		return InternalServerErr.WithError(err.(error))
	}
	return OK
}
