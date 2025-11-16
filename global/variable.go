package global

const (
	ApiMethodGet     = "GET"
	ApiMethodPost    = "POST"
	ApiMethodPut     = "PUT"
	ApiMethodDelete  = "DELETE"
	ApiMethodPatch   = "PATCH"
	ApiMethodOptions = "OPTIONS"
	ApiMethodHead    = "HEAD"
	ApiMethodTrace   = "TRACE"
	ApiMethodConnect = "CONNECT"
)

var AllApiMethods = map[string]bool{
	ApiMethodGet:     true,
	ApiMethodPost:    true,
	ApiMethodPut:     true,
	ApiMethodDelete:  true,
	ApiMethodPatch:   true,
	ApiMethodOptions: true,
	ApiMethodHead:    true,
	// ApiMethodTrace:   false,
	// ApiMethodConnect: false,
}
