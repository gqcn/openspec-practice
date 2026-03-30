package middleware

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/grpool"

	"practice-core/internal/service/operlog"
)

const maxParamLen = 2000 // Max length for parameters and results

// OperLog records operation logs for write operations and specially tagged GET operations.
func (s *Service) OperLog(r *ghttp.Request) {
	startTime := time.Now()
	r.Middleware.Next()

	// Collect all data synchronously (r.Response buffer is only available now)
	var (
		method     = r.Method
		handler    = r.GetServeHandler()
		operLogTag = ""
	)
	if handler != nil {
		operLogTag = handler.GetMetaTag("operLog")
	}

	// Only log write operations (POST/PUT/DELETE) or GET with operLog tag
	shouldLog := false
	switch method {
	case "POST", "PUT", "DELETE":
		shouldLog = true
	case "GET":
		shouldLog = operLogTag != ""
	}
	if !shouldLog {
		return
	}

	title := ""
	if handler != nil {
		title = handler.GetMetaTag("tags")
	}

	operSummary := ""
	if handler != nil {
		operSummary = handler.GetMetaTag("summary")
	}

	operType := inferOperType(method, r.URL.Path, operLogTag)
	operName := ""
	if bizCtx := s.bizCtxSvc.Get(r.Context()); bizCtx != nil {
		operName = bizCtx.Username
	}

	// Get request parameters (skip binary content like file uploads)
	operParam := ""
	reqContentType := r.GetHeader("Content-Type")
	if isBinaryContentType(reqContentType) {
		operParam = "[二进制内容]"
	} else {
		operParam = truncate(maskPassword(getRequestParam(r)), maxParamLen)
	}

	// Get response result (skip binary content like xlsx exports)
	jsonResult := ""
	resContentType := r.Response.Header().Get("Content-Type")
	if isBinaryContentType(resContentType) {
		jsonResult = "[二进制内容]"
	} else {
		jsonResult = truncate(r.Response.BufferString(), maxParamLen)
	}

	status := operlog.OperStatusSuccess
	errorMsg := ""
	if r.Response.Status >= 400 || r.GetError() != nil {
		status = operlog.OperStatusFail
		if r.GetError() != nil {
			errorMsg = r.GetError().Error()
		}
	}

	costTime := int(time.Since(startTime).Milliseconds())
	urlPath := r.URL.Path
	urlString := r.URL.String()
	clientIp := r.GetClientIp()

	// Async write using grpool (goroutine pool) with NeverDoneCtx
	ctx := r.GetNeverDoneCtx()
	_ = grpool.AddWithRecover(ctx, func(ctx context.Context) {
		_ = s.operLogSvc.Create(ctx, operlog.CreateInput{
			Title:         title,
			OperSummary:   operSummary,
			OperType:      operType,
			Method:        urlPath,
			RequestMethod: method,
			OperName:      operName,
			OperUrl:       urlString,
			OperIp:        clientIp,
			OperParam:     operParam,
			JsonResult:    jsonResult,
			Status:        status,
			ErrorMsg:      errorMsg,
			CostTime:      costTime,
		})
	}, func(ctx context.Context, err error) {
		g.Log().Errorf(ctx, "operlog middleware panic: %v", err)
	})
}

// inferOperType determines operation type from HTTP method and path.
func inferOperType(method, path, operLogTag string) int {
	if operLogTag != "" {
		switch operLogTag {
		case "1":
			return operlog.OperTypeCreate
		case "2":
			return operlog.OperTypeUpdate
		case "3":
			return operlog.OperTypeDelete
		case "4":
			return operlog.OperTypeExport
		case "5":
			return operlog.OperTypeImport
		default:
			return operlog.OperTypeOther
		}
	}

	switch method {
	case "POST":
		if strings.Contains(strings.ToLower(path), "import") {
			return operlog.OperTypeImport
		}
		return operlog.OperTypeCreate
	case "PUT":
		return operlog.OperTypeUpdate
	case "DELETE":
		return operlog.OperTypeDelete
	default:
		return operlog.OperTypeOther
	}
}

// getRequestParam extracts request parameters as JSON string.
func getRequestParam(r *ghttp.Request) string {
	body := r.GetBodyString()
	if body != "" {
		return body
	}
	params := r.GetQueryMap()
	if len(params) > 0 {
		b, _ := json.Marshal(params)
		return string(b)
	}
	return ""
}

// maskPassword replaces password field values with ***.
func maskPassword(param string) string {
	if param == "" {
		return param
	}
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(param), &data); err != nil {
		return param
	}
	masked := false
	for k := range data {
		lower := strings.ToLower(k)
		if lower == "password" || lower == "newpassword" || lower == "oldpassword" {
			data[k] = "***"
			masked = true
		}
	}
	if !masked {
		return param
	}
	b, _ := json.Marshal(data)
	return string(b)
}

// isBinaryContentType checks if the content type represents binary data.
func isBinaryContentType(contentType string) bool {
	if contentType == "" {
		return false
	}
	ct := strings.ToLower(contentType)
	return strings.Contains(ct, "multipart/form-data") ||
		strings.Contains(ct, "application/octet-stream") ||
		strings.Contains(ct, "spreadsheetml") ||
		strings.Contains(ct, "image/") ||
		strings.Contains(ct, "audio/") ||
		strings.Contains(ct, "video/")
}

// truncate truncates a string to maxLen and appends suffix if truncated.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "...(truncated)"
}
