package controller

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"patent-api/api/common"
)

// BaseController 基础控制器
type BaseController struct{}

// 分页参数结构
type PageParams struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

// ParsePageParams 解析分页参数
func (bc *BaseController) ParsePageParams(r *http.Request) PageParams {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20 // 增加默认分页大小从10到20
	}
	if pageSize > 1000 {
		pageSize = 1000 // 增加最大页大小从100到1000
	}

	return PageParams{
		Page:     page,
		PageSize: pageSize,
	}
}

// ParseJSON 解析JSON请求体
func (bc *BaseController) ParseJSON(r *http.Request, v interface{}) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("读取请求体失败: %v", err)
	}
	defer r.Body.Close()

	if len(body) == 0 {
		return fmt.Errorf("请求体不能为空")
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("JSON解析失败: %v", err)
	}

	return nil
}

// GetParam 获取URL参数
func (bc *BaseController) GetParam(r *http.Request, key string) string {
	return r.URL.Query().Get(key)
}

// GetRequiredParam 获取必需的URL参数
func (bc *BaseController) GetRequiredParam(r *http.Request, key string) (string, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return "", fmt.Errorf("参数 %s 不能为空", key)
	}
	return value, nil
}

// GetIntParam 获取整数参数
func (bc *BaseController) GetIntParam(r *http.Request, key string, defaultValue int) int {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultValue
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}

	return intValue
}

// ValidateRequired 校验必需字段
func (bc *BaseController) ValidateRequired(fields map[string]interface{}) error {
	var missingFields []string

	for fieldName, fieldValue := range fields {
		if fieldValue == nil {
			missingFields = append(missingFields, fieldName)
			continue
		}

		switch v := fieldValue.(type) {
		case string:
			if strings.TrimSpace(v) == "" {
				missingFields = append(missingFields, fieldName)
			}
		case int, int64:
			if v == 0 {
				missingFields = append(missingFields, fieldName)
			}
		}
	}

	if len(missingFields) > 0 {
		return fmt.Errorf("以下字段不能为空: %s", strings.Join(missingFields, ", "))
	}

	return nil
}

// HandleError 统一错误处理
func (bc *BaseController) HandleError(w http.ResponseWriter, err error, message string) {
	if err != nil {
		common.WriteError(w, common.CodeBusinessError, fmt.Sprintf("%s: %v", message, err))
		return
	}
}

// HandleValidationError 参数校验错误处理
func (bc *BaseController) HandleValidationError(w http.ResponseWriter, err error) {
	common.WriteError(w, common.CodeValidationError, err.Error())
}

// HandleSuccess 成功响应处理
func (bc *BaseController) HandleSuccess(w http.ResponseWriter, data interface{}) {
	common.WriteJSON(w, common.Success(data))
}

// HandleSuccessWithMessage 成功响应处理（自定义消息）
func (bc *BaseController) HandleSuccessWithMessage(w http.ResponseWriter, message string, data interface{}) {
	common.WriteJSON(w, common.SuccessWithMessage(message, data))
}

// HandlePageSuccess 分页成功响应处理
func (bc *BaseController) HandlePageSuccess(w http.ResponseWriter, data interface{}, total int64, page, pageSize int) {
	common.WriteJSON(w, common.PageSuccess(data, total, page, pageSize))
}

// EnableCORS 启用跨域
func (bc *BaseController) EnableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

// CheckMethod 检查HTTP方法
func (bc *BaseController) CheckMethod(w http.ResponseWriter, r *http.Request, allowedMethods []string) bool {
	// 处理OPTIONS预检请求
	if r.Method == "OPTIONS" {
		bc.EnableCORS(w)
		w.WriteHeader(http.StatusOK)
		return false
	}

	bc.EnableCORS(w)

	for _, method := range allowedMethods {
		if r.Method == method {
			return true
		}
	}

	common.WriteError(w, common.CodeBadRequest, fmt.Sprintf("不支持的HTTP方法: %s", r.Method))
	return false
}
