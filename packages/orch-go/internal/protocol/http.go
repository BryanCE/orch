package protocol

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// STATUS_BY_CODE maps RPC error codes to HTTP statuses.
var STATUS_BY_CODE = map[string]int{"INVALID_REQUEST": 400, "INVALID_PARAMS": 400, "METHOD_NOT_FOUND": 404, "UNKNOWN_AGENT": 404, "IDENTITY_REQUIRED": 403, "MONITOR_ARMED": 409, "IDENTITY_UNAVAILABLE": 503, "HANDLER_ERROR": 500, "RPC_ERROR": 500}

// METHOD_ERROR_CODES maps the error codes only some methods answer to those methods. Any method may answer every other code.
var METHOD_ERROR_CODES = map[string][]string{"MONITOR_ARMED": {"subscribe-events"}}

// CallerHeader is the header a REST call carries its caller credential in, as JSON.
var CallerHeader = orchd.HTTPCallerHeader

// ContentTypes contains content types of REST request bodies.
var ContentTypes = map[string]string{"lines": orchd.ContentTypesLines, "json": orchd.ContentTypesJSON}
