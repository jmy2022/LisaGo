package app

import (
	"LisaGo/internal/models"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/template/html/v2"
)

// TemplateFunctions 模板函数管理器
type TemplateFunctions struct {
	functions map[string]interface{}
}

// NewTemplateFunctions 创建新的模板函数管理器
func NewTemplateFunctions() *TemplateFunctions {
	return &TemplateFunctions{
		functions: make(map[string]interface{}),
	}
}

// Register 注册单个模板函数
func (tf *TemplateFunctions) Register(name string, fn interface{}) {
	tf.functions[name] = fn
}

// RegisterAll 注册所有模板函数
func (tf *TemplateFunctions) RegisterAll() {
	// 安全函数
	tf.Register("safe", func(s string) string {
		return s
	})

	// 数学运算函数
	tf.Register("add", func(a, b int) int {
		return a + b
	})
	tf.Register("sub", func(a, b int) int {
		return a - b
	})
	tf.Register("mul", func(a, b interface{}) interface{} {
		switch a := a.(type) {
		case int:
			if b, ok := b.(int); ok {
				return a * b
			}
		case float32:
			switch b := b.(type) {
			case int:
				return a * float32(b)
			case float32:
				return a * b
			case float64:
				return float64(a) * b
			}
		case float64:
			switch b := b.(type) {
			case int:
				return a * float64(b)
			case float32:
				return a * float64(b)
			case float64:
				return a * b
			}
		}
		return 0
	})
	tf.Register("min", func(a, b int64) int64 {
		if a < b {
			return a
		}
		return b
	})
	tf.Register("or", func(a, b bool) bool {
		return a || b
	})

	// JSON 序列化函数
	tf.Register("json", func(v interface{}) string {
		jsonBytes, err := json.Marshal(v)
		if err != nil {
			return "[]"
		}
		return string(jsonBytes)
	})

	// toJSON 函数，用于在模板中将数据转换为JSON字符串
	tf.Register("toJSON", func(v interface{}) string {
		jsonBytes, err := json.Marshal(v)
		if err != nil {
			log.Printf("toJSON序列化失败: %v", err)
			return "[]"
		}
		return string(jsonBytes)
	})

	// 字符串处理函数
	tf.Register("slice", func(s string, start, end int) string {
		if start < 0 {
			start = 0
		}
		if end > len(s) {
			end = len(s)
		}
		if start >= end {
			return ""
		}
		return s[start:end]
	})

	// split 函数 - 分割字符串
	tf.Register("split", func(s, sep string) []string {
		return strings.Split(s, sep)
	})

	// 序列生成函数
	tf.Register("seq", func(start, end int) []int {
		var result []int
		for i := start; i <= end; i++ {
			result = append(result, i)
		}
		return result
	})

	// 文件大小格式化函数（支持多种类型）
	tf.Register("formatFileSize", func(bytes interface{}) string {
		var size uint
		switch v := bytes.(type) {
		case uint:
			size = v
		case int:
			size = uint(v)
		case int64:
			size = uint(v)
		case float64:
			size = uint(v)
		default:
			return "0 B"
		}

		if size == 0 {
			return "0 B"
		}

		const k = 1024
		sizes := []string{"B", "KB", "MB", "GB", "TB"}
		i := 0
		sizeFloat := float64(size)

		for sizeFloat >= k && i < len(sizes)-1 {
			sizeFloat /= k
			i++
		}

		// 根据大小选择合适的精度
		var precision int
		if i == 0 {
			precision = 0 // 字节不显示小数
		} else if i == 1 {
			precision = 1 // KB显示1位小数
		} else if i == 2 {
			precision = 1 // MB显示1位小数
		} else {
			precision = 2 // GB及以上显示2位小数
		}

		return fmt.Sprintf("%.*f %s", precision, sizeFloat, sizes[i])
	})

	// intToFloat 函数 - 将整数转换为浮点数
	tf.Register("intToFloat", func(value interface{}) float64 {
		switch v := value.(type) {
		case int:
			return float64(v)
		case int32:
			return float64(v)
		case int64:
			return float64(v)
		case uint:
			return float64(v)
		case uint32:
			return float64(v)
		case uint64:
			return float64(v)
		case float32:
			return float64(v)
		case float64:
			return v
		default:
			return 0.0
		}
	})

	// 浮点数运算函数
	tf.Register("div", func(a, b float64) float64 {
		if b == 0 {
			return 0
		}
		return a / b
	})

	tf.Register("divUint", func(a uint, b float64) float64 {
		if b == 0 {
			return 0
		}
		return float64(a) / b
	})

	// 比较函数
	tf.Register("gt", func(a, b interface{}) bool {
		switch a := a.(type) {
		case int:
			if b, ok := b.(int); ok {
				return a > b
			}
		case float32:
			switch b := b.(type) {
			case float32:
				return a > b
			case float64:
				return float64(a) > b
			}
		case float64:
			switch b := b.(type) {
			case float32:
				return a > float64(b)
			case float64:
				return a > b
			}
		}
		return false
	})

	tf.Register("ge", func(a, b interface{}) bool {
		switch a := a.(type) {
		case int:
			if b, ok := b.(int); ok {
				return a >= b
			}
		case float32:
			switch b := b.(type) {
			case float32:
				return a >= b
			case float64:
				return float64(a) >= b
			}
		case float64:
			switch b := b.(type) {
			case float32:
				return a >= float64(b)
			case float64:
				return a >= b
			}
		}
		return false
	})

	tf.Register("le", func(a, b interface{}) bool {
		switch a := a.(type) {
		case int:
			if b, ok := b.(int); ok {
				return a <= b
			}
		case float32:
			switch b := b.(type) {
			case float32:
				return a <= b
			case float64:
				return float64(a) <= b
			}
		case float64:
			switch b := b.(type) {
			case float32:
				return a <= float64(b)
			case float64:
				return a <= b
			}
		}
		return false
	})

	// 类型转换函数
	tf.Register("uintToFloat", func(a uint) float64 {
		return float64(a)
	})

	// int 类型转换函数
	tf.Register("int", func(a interface{}) int {
		switch v := a.(type) {
		case int:
			return v
		case int32:
			return int(v)
		case int64:
			return int(v)
		case uint:
			return int(v)
		case uint32:
			return int(v)
		case uint64:
			return int(v)
		case float32:
			return int(v)
		case float64:
			return int(v)
		default:
			return 0
		}
	})

	// Azure 转录相关函数
	tf.Register("ticksToSeconds", func(a uint) float64 {
		// Azure 转录数据中的时间是以 ticks（100纳秒）为单位
		// 需要除以 10,000,000 来转换为秒
		return float64(a) / 10000000.0
	})

	tf.Register("debugTicks", func(a uint) string {
		// 调试函数：显示原始 ticks 值
		return fmt.Sprintf("原始值: %d ticks", a)
	})

	// 时间格式化函数
	tf.Register("secondsToISO8601", func(seconds float64) string {
		// 将秒数转换为 ISO 8601 持续时间格式
		if seconds < 1 {
			// 小于1秒显示为毫秒
			ms := int(seconds * 1000)
			return fmt.Sprintf("PT%dms", ms)
		}

		// 处理小时、分钟和秒
		totalSeconds := int(seconds)
		hours := totalSeconds / 3600
		minutes := (totalSeconds % 3600) / 60
		secs := totalSeconds % 60

		if hours > 0 {
			return fmt.Sprintf("PT%dH%dM%dS", hours, minutes, secs)
		} else if minutes > 0 {
			return fmt.Sprintf("PT%dM%dS", minutes, secs)
		} else {
			return fmt.Sprintf("PT%dS", secs)
		}
	})

	// 毫秒格式化函数
	tf.Register("formatMilliseconds", func(ms uint) string {
		if ms < 1000 {
			return fmt.Sprintf("%d毫秒", ms)
		}

		seconds := ms / 1000
		remainingMs := ms % 1000

		if seconds < 60 {
			if remainingMs > 0 {
				return fmt.Sprintf("%d.%03d秒", seconds, remainingMs)
			}
			return fmt.Sprintf("%d秒", seconds)
		}

		minutes := seconds / 60
		remainingSeconds := seconds % 60

		if minutes < 60 {
			if remainingMs > 0 {
				return fmt.Sprintf("%d分%d.%03d秒", minutes, remainingSeconds, remainingMs)
			}
			return fmt.Sprintf("%d分%d秒", minutes, remainingSeconds)
		}

		hours := minutes / 60
		remainingMinutes := minutes % 60

		if remainingMs > 0 {
			return fmt.Sprintf("%d小时%d分%d.%03d秒", hours, remainingMinutes, remainingSeconds, remainingMs)
		}
		return fmt.Sprintf("%d小时%d分%d秒", hours, remainingMinutes, remainingSeconds)
	})

	// 秒数格式化函数（用于显示时间）
	tf.Register("formatTime", func(seconds float64) string {
		if seconds < 60 {
			return fmt.Sprintf("%.1f秒", seconds)
		}

		minutes := int(seconds / 60)
		remainingSeconds := seconds - float64(minutes*60)

		if minutes < 60 {
			return fmt.Sprintf("%d分%.1f秒", minutes, remainingSeconds)
		}

		hours := minutes / 60
		remainingMinutes := minutes % 60

		return fmt.Sprintf("%d小时%d分%.1f秒", hours, remainingMinutes, remainingSeconds)
	})

	tf.Register("nl2br", func(text string) template.HTML {
		// 首先处理转义的换行符 \\n
		processed := strings.ReplaceAll(text, "\\n", "\n")
		// 然后处理真正的换行符 \n
		processed = strings.ReplaceAll(processed, "\n", "<br>")
		return template.HTML(processed)
	})

	// 移除换行符函数
	tf.Register("removeNewlines", func(text string) string {
		// 首先处理转义的换行符 \\n
		processed := strings.ReplaceAll(text, "\\n", "")
		// 然后处理真正的换行符 \n
		processed = strings.ReplaceAll(processed, "\n", "")
		// 处理回车符 \r
		processed = strings.ReplaceAll(processed, "\r", "")
		return processed
	})
	// 时间格式化函数（处理time.Time类型）
	tf.Register("formatDateTime", func(t time.Time) string {
		return t.Format("2006-01-02 15:04:05")
	})

	// parseISO8601Duration 函数 - 解析 ISO 8601 持续时间（参数为string类型版）
	tf.Register("parseISO8601Duration", func(durationStr string) string {
		// 辅助函数：格式化持续时间
		formatDuration := func(seconds float64) string {
			if seconds < 60 {
				return fmt.Sprintf("%.1f秒", seconds)
			} else if seconds < 3600 {
				minutes := int(seconds / 60)
				remainingSeconds := seconds - float64(minutes*60)
				return fmt.Sprintf("%d分%.1f秒", minutes, remainingSeconds)
			} else {
				hours := int(seconds / 3600)
				remainingSeconds := seconds - float64(hours*3600)
				minutes := int(remainingSeconds / 60)
				remainingSeconds = remainingSeconds - float64(minutes*60)
				return fmt.Sprintf("%d小时%d分%.1f秒", hours, minutes, remainingSeconds)
			}
		}

		// 处理空字符串
		if durationStr == "" {
			return "0秒"
		}

		// 尝试解析为数字（直接表示秒数的字符串）
		if sec, err := strconv.ParseFloat(durationStr, 64); err == nil {
			return formatDuration(sec)
		}

		// 解析ISO 8601格式（PT开头的字符串）
		if strings.HasPrefix(durationStr, "PT") {
			trimmed := strings.TrimPrefix(durationStr, "PT")
			re := regexp.MustCompile(`(\d+\.?\d*)([HMS])`)
			matches := re.FindAllStringSubmatch(trimmed, -1)

			var totalSeconds float64
			for _, match := range matches {
				if len(match) != 3 {
					continue
				}

				value, err := strconv.ParseFloat(match[1], 64)
				if err != nil {
					continue
				}

				switch match[2] {
				case "H":
					totalSeconds += value * 3600
				case "M":
					totalSeconds += value * 60
				case "S":
					totalSeconds += value
				}
			}

			if totalSeconds > 0 {
				return formatDuration(totalSeconds)
			}
		}
		// 无法解析的情况
		return fmt.Sprintf("%s（格式无效）", durationStr)
	})
	// 更多时间相关函数
	tf.Register("formatDuration", func(seconds float64) string {
		if seconds < 60 {
			return fmt.Sprintf("%.1f秒", seconds)
		} else if seconds < 3600 {
			minutes := int(seconds / 60)
			remainingSeconds := int(seconds) % 60
			return fmt.Sprintf("%d分%d秒", minutes, remainingSeconds)
		} else {
			hours := int(seconds / 3600)
			minutes := int(seconds) % 3600 / 60
			return fmt.Sprintf("%d小时%d分", hours, minutes)
		}
	})

	// 条件函数
	tf.Register("eq", func(a, b interface{}) bool {
		return a == b
	})

	tf.Register("ne", func(a, b interface{}) bool {
		return a != b
	})

	tf.Register("lt", func(a, b interface{}) bool {
		switch a := a.(type) {
		case int:
			if b, ok := b.(int); ok {
				return a < b
			}
		case float64:
			if b, ok := b.(float64); ok {
				return a < b
			}
		}
		return false
	})

	tf.Register("lte", func(a, b interface{}) bool {
		switch a := a.(type) {
		case int:
			if b, ok := b.(int); ok {
				return a <= b
			}
		case float64:
			if b, ok := b.(float64); ok {
				return a <= b
			}
		}
		return false
	})

	// 字符串函数
	tf.Register("contains", func(s, substr string) bool {
		return strings.Contains(s, substr)
	})

	tf.Register("hasPrefix", func(s, prefix string) bool {
		return strings.HasPrefix(s, prefix)
	})

	tf.Register("hasSuffix", func(s, suffix string) bool {
		return strings.HasSuffix(s, suffix)
	})

	tf.Register("trim", func(s string) string {
		return strings.TrimSpace(s)
	})

	tf.Register("upper", func(s string) string {
		return strings.ToUpper(s)
	})

	tf.Register("lower", func(s string) string {
		return strings.ToLower(s)
	})

	// 数组函数
	tf.Register("len", func(slice interface{}) int {
		switch v := slice.(type) {
		case []interface{}:
			return len(v)
		case []string:
			return len(v)
		case []int:
			return len(v)
		case []float64:
			return len(v)
		case []models.ChannelText:
			return len(v)
		case []models.MySentence:
			return len(v)
		case []models.MyWord:
			return len(v)
		case []models.InnerWord:
			return len(v)
		default:
			// 使用反射获取长度
			val := reflect.ValueOf(slice)
			if val.Kind() == reflect.Slice || val.Kind() == reflect.Array {
				return val.Len()
			}
			return 0
		}
	})

	tf.Register("index", func(slice interface{}, i int) interface{} {
		switch v := slice.(type) {
		case []interface{}:
			if i >= 0 && i < len(v) {
				return v[i]
			}
		case []string:
			if i >= 0 && i < len(v) {
				return v[i]
			}
		case []int:
			if i >= 0 && i < len(v) {
				return v[i]
			}
		case []float64:
			if i >= 0 && i < len(v) {
				return v[i]
			}
		}
		return nil
	})

	// 调试函数
	tf.Register("debug", func(v interface{}) string {
		return fmt.Sprintf("%+v", v)
	})

	tf.Register("typeOf", func(v interface{}) string {
		return fmt.Sprintf("%T", v)
	})

	// 默认值函数
	tf.Register("default", func(value, defaultValue interface{}) interface{} {
		if value == nil {
			return defaultValue
		}
		switch v := value.(type) {
		case string:
			if v == "" {
				return defaultValue
			}
		case int:
			if v == 0 {
				return defaultValue
			}
		case float64:
			if v == 0 {
				return defaultValue
			}
		}
		return value
	})

	// 条件渲染函数
	tf.Register("if", func(condition bool, trueVal, falseVal interface{}) interface{} {
		if condition {
			return trueVal
		}
		return falseVal
	})

	// 数字格式化函数
	tf.Register("formatNumber", func(num float64) string {
		return fmt.Sprintf("%.2f", num)
	})

	tf.Register("formatPercent", func(num float64) string {
		return fmt.Sprintf("%.1f%%", num*100)
	})

	// 日期时间函数
	tf.Register("formatDate", func(t interface{}) string {
		switch v := t.(type) {
		case string:
			return v
		default:
			return fmt.Sprintf("%v", v)
		}
	})

	// 视频状态颜色函数
	tf.Register("videoStatusColor", func(status string) string {
		switch status {
		case "NotStarted":
			return "bg-gray-100 text-gray-800"
		case "Running":
			return "bg-yellow-100 text-yellow-800"
		case "Succeeded":
			return "bg-blue-100 text-blue-800"
		case "ProcessingData":
			return "bg-orange-100 text-orange-800"
		case "Completed":
			return "bg-green-100 text-green-800"
		case "Failed":
			return "bg-red-100 text-red-800"
		case "Archive":
			return "bg-purple-100 text-purple-800"
		default:
			return "bg-gray-100 text-gray-800"
		}
	})

	// 视频状态文本函数
	tf.Register("videoStatusText", func(status string) string {
		switch status {
		case "NotStarted":
			return "未开始"
		case "Running":
			return "转录中"
		case "Succeeded":
			return "转录完成"
		case "ProcessingData":
			return "处理数据中"
		case "Completed":
			return "已完成"
		case "Failed":
			return "失败"
		case "Archive":
			return "已归档"
		default:
			return "未知状态"
		}
	})

	// 用户状态颜色函数
	tf.Register("userStatusColor", func(status string) string {
		switch status {
		case "active":
			return "bg-green-100 text-green-800"
		case "suspended":
			return "bg-yellow-100 text-yellow-800"
		case "banned":
			return "bg-red-100 text-red-800"
		default:
			return "bg-gray-100 text-gray-800"
		}
	})

	// 用户状态文本函数
	tf.Register("userStatusText", func(status string) string {
		switch status {
		case "active":
			return "活跃"
		case "suspended":
			return "暂停"
		case "banned":
			return "封禁"
		default:
			return "未知状态"
		}
	})

	// 评论状态颜色函数
	tf.Register("commentStatusColor", func(status string) string {
		switch status {
		case "pending":
			return "bg-yellow-100 text-yellow-800"
		case "approved":
			return "bg-green-100 text-green-800"
		case "rejected":
			return "bg-red-100 text-red-800"
		case "reported":
			return "bg-orange-100 text-orange-800"
		default:
			return "bg-gray-100 text-gray-800"
		}
	})

	// 评论状态文本函数
	tf.Register("commentStatusText", func(status string) string {
		switch status {
		case "pending":
			return "待审核"
		case "approved":
			return "已通过"
		case "rejected":
			return "已拒绝"
		case "reported":
			return "已举报"
		default:
			return "未知状态"
		}
	})

	// 作品状态颜色函数
	tf.Register("artworkStatusColor", func(status string) string {
		switch status {
		case "draft":
			return "bg-gray-100 text-gray-800"
		case "published":
			return "bg-green-100 text-green-800"
		case "private":
			return "bg-blue-100 text-blue-800"
		default:
			return "bg-gray-100 text-gray-800"
		}
	})

	// 作品状态文本函数
	tf.Register("artworkStatusText", func(status string) string {
		switch status {
		case "draft":
			return "草稿"
		case "published":
			return "已发布"
		case "private":
			return "私有"
		default:
			return "未知状态"
		}
	})

	// 字典导入任务状态颜色函数
	tf.Register("dictionaryStatusColor", func(status string) string {
		switch status {
		case "pending":
			return "bg-yellow-100 text-yellow-800"
		case "running":
			return "bg-blue-100 text-blue-800"
		case "completed":
			return "bg-green-100 text-green-800"
		case "failed":
			return "bg-red-100 text-red-800"
		default:
			return "bg-gray-100 text-gray-800"
		}
	})

	// 字典导入任务状态文本函数
	tf.Register("dictionaryStatusText", func(status string) string {
		switch status {
		case "pending":
			return "待处理"
		case "running":
			return "处理中"
		case "completed":
			return "已完成"
		case "failed":
			return "失败"
		default:
			return "未知状态"
		}
	})

	// 兼容性函数（保持向后兼容）
	tf.Register("colorClass", func(status string) string {
		return tf.functions["videoStatusColor"].(func(string) string)(status)
	})

	tf.Register("statusText", func(status string) string {
		return tf.functions["videoStatusText"].(func(string) string)(status)
	})

	// 添加缺失的模板函数
	tf.Register("getStatusBadgeClass", func(status string) string {
		switch status {
		case "NotStarted":
			return "badge badge-neutral"
		case "Running":
			return "badge badge-warning"
		case "Succeeded":
			return "badge badge-info"
		case "ProcessingData":
			return "badge badge-warning"
		case "Completed":
			return "badge badge-success"
		case "Failed":
			return "badge badge-error"
		case "Archive":
			return "badge badge-ghost"
		default:
			return "badge badge-neutral"
		}
	})

	tf.Register("getStatusDescription", func(status string) string {
		switch status {
		case "NotStarted":
			return "未开始"
		case "Running":
			return "处理中"
		case "Succeeded":
			return "转录完成"
		case "ProcessingData":
			return "处理数据中"
		case "Completed":
			return "已完成"
		case "Failed":
			return "失败"
		case "Archive":
			return "已归档"
		default:
			return "未知状态"
		}
	})

	// 序列生成函数（用于分页）
	tf.Register("sequence", func(start, end int) []int {
		var result []int
		for i := start; i <= end; i++ {
			result = append(result, i)
		}
		return result
	})

	// 减法函数（用于分页）
	tf.Register("subtract", func(a, b int) int {
		return a - b
	})

	// 获取当前时间函数
	tf.Register("now", func() time.Time {
		return time.Now()
	})
}

// RegisterToEngine 将模板函数注册到引擎
func (tf *TemplateFunctions) RegisterToEngine(engine interface{}) error {
	log.Printf("RegisterToEngine: 开始注册模板函数到引擎，引擎类型: %T", engine)

	// 尝试类型断言到 *html.Engine
	if htmlEngine, ok := engine.(*html.Engine); ok {
		log.Printf("RegisterToEngine: 成功转换为 *html.Engine，开始注册函数")

		// 注册所有函数
		for name, fn := range tf.functions {
			htmlEngine.AddFunc(name, fn)
		}

		log.Printf("RegisterToEngine: 模板函数注册完成，共注册 %d 个函数", len(tf.functions))
		return nil
	}

	// 如果类型断言失败，尝试使用反射
	log.Printf("RegisterToEngine: 类型断言失败，尝试使用反射")

	engineValue := reflect.ValueOf(engine)
	if engineValue.Kind() == reflect.Ptr {
		engineValue = engineValue.Elem()
	}

	// 查找 AddFunc 方法
	addFuncMethod := engineValue.MethodByName("AddFunc")
	if !addFuncMethod.IsValid() {
		log.Printf("RegisterToEngine: 找不到 AddFunc 方法")
		return fmt.Errorf("找不到 AddFunc 方法")
	}

	log.Printf("RegisterToEngine: 找到 AddFunc 方法，开始注册函数")

	// 注册所有函数
	for name, fn := range tf.functions {
		addFuncMethod.Call([]reflect.Value{
			reflect.ValueOf(name),
			reflect.ValueOf(fn),
		})
	}

	log.Printf("RegisterToEngine: 模板函数注册完成，共注册 %d 个函数", len(tf.functions))
	return nil
}
