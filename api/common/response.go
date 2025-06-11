package common

import (
	"encoding/json"
	"net/http"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`    // 响应码
	Message string      `json:"message"` // 响应消息
	Data    interface{} `json:"data"`    // 响应数据
	Success bool        `json:"success"` // 是否成功
}

// PageResponse 分页响应结构
type PageResponse struct {
	Code     int         `json:"code"`
	Message  string      `json:"message"`
	Data     interface{} `json:"data"`
	Success  bool        `json:"success"`
	Total    int64       `json:"total"`    // 总数
	Page     int         `json:"page"`     // 当前页
	PageSize int         `json:"pageSize"` // 页大小
}

// 响应码常量
const (
	CodeSuccess         = 200  // 成功
	CodeBadRequest      = 400  // 请求错误
	CodeUnauthorized    = 401  // 未授权
	CodeForbidden       = 403  // 禁止访问
	CodeNotFound        = 404  // 未找到
	CodeInternalError   = 500  // 内部错误
	CodeBusinessError   = 1001 // 业务错误
	CodeValidationError = 1002 // 参数校验错误
)

// Success 成功响应
func Success(data interface{}) *Response {
	return &Response{
		Code:    CodeSuccess,
		Message: "操作成功",
		Data:    data,
		Success: true,
	}
}

// SuccessWithMessage 成功响应（自定义消息）
func SuccessWithMessage(message string, data interface{}) *Response {
	return &Response{
		Code:    CodeSuccess,
		Message: message,
		Data:    data,
		Success: true,
	}
}

// Error 错误响应
func Error(code int, message string) *Response {
	return &Response{
		Code:    code,
		Message: message,
		Data:    nil,
		Success: false,
	}
}

// BusinessError 业务错误响应
func BusinessError(message string) *Response {
	return &Response{
		Code:    CodeBusinessError,
		Message: message,
		Data:    nil,
		Success: false,
	}
}

// ValidationError 参数校验错误响应
func ValidationError(message string) *Response {
	return &Response{
		Code:    CodeValidationError,
		Message: message,
		Data:    nil,
		Success: false,
	}
}

// PageSuccess 分页成功响应
func PageSuccess(data interface{}, total int64, page, pageSize int) *PageResponse {
	return &PageResponse{
		Code:     CodeSuccess,
		Message:  "查询成功",
		Data:     data,
		Success:  true,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
}

// WriteJSON 写入JSON响应
func WriteJSON(w http.ResponseWriter, response interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// WriteError 写入错误响应
func WriteError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Error(code, message))
}
