package protocol

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// STATUS_BY_CODE maps RPC error codes to HTTP statuses: the generated table.
var STATUS_BY_CODE = orchd.StatusByCode

// method_error_codes maps the error codes only some methods answer to those methods. Any method may answer every
// other code. It is the generated table.
var method_error_codes = orchd.MethodsByCode

// CallerHeader is the header a REST call carries its caller credential in, as JSON.
var CallerHeader = orchd.HTTPCallerHeader

// ContentTypes contains content types of REST request bodies.
var ContentTypes = map[string]string{"lines": orchd.ContentTypesLines, "json": orchd.ContentTypesJSON}
