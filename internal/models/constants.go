package models

// ==================== 用户状态常量 ====================
const (
	UserStatusActive    = "active"    // 活跃
	UserStatusSuspended = "suspended" // 暂停
	UserStatusBanned    = "banned"    // 封禁
)

// 用户状态描述映射
var UserStatusDescriptions = map[string]string{
	UserStatusActive:    "活跃",
	UserStatusSuspended: "暂停",
	UserStatusBanned:    "封禁",
}

// 用户状态颜色映射
var UserStatusColors = map[string]string{
	UserStatusActive:    "bg-green-100 text-green-800",
	UserStatusSuspended: "bg-yellow-100 text-yellow-800",
	UserStatusBanned:    "bg-red-100 text-red-800",
}

// ==================== 评论状态常量 ====================
const (
	CommentStatusPending  = "pending"  // 待审核
	CommentStatusApproved = "approved" // 已通过
	CommentStatusRejected = "rejected" // 已拒绝
	CommentStatusReported = "reported" // 已举报
)

// 评论状态描述映射
var CommentStatusDescriptions = map[string]string{
	CommentStatusPending:  "待审核",
	CommentStatusApproved: "已通过",
	CommentStatusRejected: "已拒绝",
	CommentStatusReported: "已举报",
}

// 评论状态颜色映射
var CommentStatusColors = map[string]string{
	CommentStatusPending:  "bg-yellow-100 text-yellow-800",
	CommentStatusApproved: "bg-green-100 text-green-800",
	CommentStatusRejected: "bg-red-100 text-red-800",
	CommentStatusReported: "bg-orange-100 text-orange-800",
}

// ==================== 作品状态常量 ====================
const (
	ArtworkStatusDraft     = "draft"     // 草稿
	ArtworkStatusPublished = "published" // 已发布
	ArtworkStatusPrivate   = "private"   // 私有
)

// 作品状态描述映射
var ArtworkStatusDescriptions = map[string]string{
	ArtworkStatusDraft:     "草稿",
	ArtworkStatusPublished: "已发布",
	ArtworkStatusPrivate:   "私有",
}

// 作品状态颜色映射
var ArtworkStatusColors = map[string]string{
	ArtworkStatusDraft:     "bg-gray-100 text-gray-800",
	ArtworkStatusPublished: "bg-green-100 text-green-800",
	ArtworkStatusPrivate:   "bg-blue-100 text-blue-800",
}

// ==================== 字典导入任务状态常量 ====================
const (
	DictionaryStatusPending   = "pending"   // 待处理
	DictionaryStatusRunning   = "running"   // 处理中
	DictionaryStatusCompleted = "completed" // 已完成
	DictionaryStatusFailed    = "failed"    // 失败
)

// 字典导入任务状态描述映射
var DictionaryStatusDescriptions = map[string]string{
	DictionaryStatusPending:   "待处理",
	DictionaryStatusRunning:   "处理中",
	DictionaryStatusCompleted: "已完成",
	DictionaryStatusFailed:    "失败",
}

// 字典导入任务状态颜色映射
var DictionaryStatusColors = map[string]string{
	DictionaryStatusPending:   "bg-yellow-100 text-yellow-800",
	DictionaryStatusRunning:   "bg-blue-100 text-blue-800",
	DictionaryStatusCompleted: "bg-green-100 text-green-800",
	DictionaryStatusFailed:    "bg-red-100 text-red-800",
}

// ==================== 通用状态检查函数 ====================

// IsValidVideoStatus 检查视频状态是否有效
func IsValidVideoStatus(status string) bool {
	_, exists := VideoStatusDescriptions[status]
	return exists
}

// IsValidUserStatus 检查用户状态是否有效
func IsValidUserStatus(status string) bool {
	_, exists := UserStatusDescriptions[status]
	return exists
}

// IsValidCommentStatus 检查评论状态是否有效
func IsValidCommentStatus(status string) bool {
	_, exists := CommentStatusDescriptions[status]
	return exists
}

// IsValidArtworkStatus 检查作品状态是否有效
func IsValidArtworkStatus(status string) bool {
	_, exists := ArtworkStatusDescriptions[status]
	return exists
}

// IsValidDictionaryStatus 检查字典导入任务状态是否有效
func IsValidDictionaryStatus(status string) bool {
	_, exists := DictionaryStatusDescriptions[status]
	return exists
}

// ==================== 通用状态描述函数 ====================

// GetVideoStatusDescription 获取视频状态描述
func GetVideoStatusDescription(status string) string {
	if desc, exists := VideoStatusDescriptions[status]; exists {
		return desc
	}
	return "未知状态"
}

// GetUserStatusDescription 获取用户状态描述
func GetUserStatusDescription(status string) string {
	if desc, exists := UserStatusDescriptions[status]; exists {
		return desc
	}
	return "未知状态"
}

// GetCommentStatusDescription 获取评论状态描述
func GetCommentStatusDescription(status string) string {
	if desc, exists := CommentStatusDescriptions[status]; exists {
		return desc
	}
	return "未知状态"
}

// GetArtworkStatusDescription 获取作品状态描述
func GetArtworkStatusDescription(status string) string {
	if desc, exists := ArtworkStatusDescriptions[status]; exists {
		return desc
	}
	return "未知状态"
}

// GetDictionaryStatusDescription 获取字典导入任务状态描述
func GetDictionaryStatusDescription(status string) string {
	if desc, exists := DictionaryStatusDescriptions[status]; exists {
		return desc
	}
	return "未知状态"
}

// ==================== 通用状态颜色函数 ====================

// GetVideoStatusColor 获取视频状态颜色类
func GetVideoStatusColor(status string) string {
	if color, exists := VideoStatusColors[status]; exists {
		return color
	}
	return "bg-gray-100 text-gray-800"
}

// GetUserStatusColor 获取用户状态颜色类
func GetUserStatusColor(status string) string {
	if color, exists := UserStatusColors[status]; exists {
		return color
	}
	return "bg-gray-100 text-gray-800"
}

// GetCommentStatusColor 获取评论状态颜色类
func GetCommentStatusColor(status string) string {
	if color, exists := CommentStatusColors[status]; exists {
		return color
	}
	return "bg-gray-100 text-gray-800"
}

// GetArtworkStatusColor 获取作品状态颜色类
func GetArtworkStatusColor(status string) string {
	if color, exists := ArtworkStatusColors[status]; exists {
		return color
	}
	return "bg-gray-100 text-gray-800"
}

// GetDictionaryStatusColor 获取字典导入任务状态颜色类
func GetDictionaryStatusColor(status string) string {
	if color, exists := DictionaryStatusColors[status]; exists {
		return color
	}
	return "bg-gray-100 text-gray-800"
}

// ==================== 状态枚举类型 ====================

// VideoStatus 视频状态枚举类型
type VideoStatus string

const (
	VideoStatusEnumNotStarted VideoStatus = VideoStatusNotStarted
	VideoStatusEnumRunning    VideoStatus = VideoStatusRunning
	VideoStatusEnumSucceeded  VideoStatus = VideoStatusSucceeded

	VideoStatusEnumFailed  VideoStatus = VideoStatusFailed
	VideoStatusEnumArchive VideoStatus = VideoStatusArchive
)

// UserStatus 用户状态枚举类型
type UserStatus string

const (
	UserStatusEnumActive    UserStatus = UserStatusActive
	UserStatusEnumSuspended UserStatus = UserStatusSuspended
	UserStatusEnumBanned    UserStatus = UserStatusBanned
)

// CommentStatus 评论状态枚举类型
type CommentStatus string

const (
	CommentStatusEnumPending  CommentStatus = CommentStatusPending
	CommentStatusEnumApproved CommentStatus = CommentStatusApproved
	CommentStatusEnumRejected CommentStatus = CommentStatusRejected
	CommentStatusEnumReported CommentStatus = CommentStatusReported
)

// ArtworkStatus 作品状态枚举类型
type ArtworkStatus string

const (
	ArtworkStatusEnumDraft     ArtworkStatus = ArtworkStatusDraft
	ArtworkStatusEnumPublished ArtworkStatus = ArtworkStatusPublished
	ArtworkStatusEnumPrivate   ArtworkStatus = ArtworkStatusPrivate
)

// DictionaryStatus 字典导入任务状态枚举类型
type DictionaryStatus string

const (
	DictionaryStatusEnumPending   DictionaryStatus = DictionaryStatusPending
	DictionaryStatusEnumRunning   DictionaryStatus = DictionaryStatusRunning
	DictionaryStatusEnumCompleted DictionaryStatus = DictionaryStatusCompleted
	DictionaryStatusEnumFailed    DictionaryStatus = DictionaryStatusFailed
)

// ==================== 状态转换函数 ====================

// String 将VideoStatus转换为字符串
func (vs VideoStatus) String() string {
	return string(vs)
}

// IsValid 检查VideoStatus是否有效
func (vs VideoStatus) IsValid() bool {
	return IsValidVideoStatus(string(vs))
}

// Description 获取VideoStatus的描述
func (vs VideoStatus) Description() string {
	return GetVideoStatusDescription(string(vs))
}

// Color 获取VideoStatus的颜色类
func (vs VideoStatus) Color() string {
	return GetVideoStatusColor(string(vs))
}

// String 将UserStatus转换为字符串
func (us UserStatus) String() string {
	return string(us)
}

// IsValid 检查UserStatus是否有效
func (us UserStatus) IsValid() bool {
	return IsValidUserStatus(string(us))
}

// Description 获取UserStatus的描述
func (us UserStatus) Description() string {
	return GetUserStatusDescription(string(us))
}

// Color 获取UserStatus的颜色类
func (us UserStatus) Color() string {
	return GetUserStatusColor(string(us))
}

// String 将CommentStatus转换为字符串
func (cs CommentStatus) String() string {
	return string(cs)
}

// IsValid 检查CommentStatus是否有效
func (cs CommentStatus) IsValid() bool {
	return IsValidCommentStatus(string(cs))
}

// Description 获取CommentStatus的描述
func (cs CommentStatus) Description() string {
	return GetCommentStatusDescription(string(cs))
}

// Color 获取CommentStatus的颜色类
func (cs CommentStatus) Color() string {
	return GetCommentStatusColor(string(cs))
}

// String 将ArtworkStatus转换为字符串
func (as ArtworkStatus) String() string {
	return string(as)
}

// IsValid 检查ArtworkStatus是否有效
func (as ArtworkStatus) IsValid() bool {
	return IsValidArtworkStatus(string(as))
}

// Description 获取ArtworkStatus的描述
func (as ArtworkStatus) Description() string {
	return GetArtworkStatusDescription(string(as))
}

// Color 获取ArtworkStatus的颜色类
func (as ArtworkStatus) Color() string {
	return GetArtworkStatusColor(string(as))
}

// String 将DictionaryStatus转换为字符串
func (ds DictionaryStatus) String() string {
	return string(ds)
}

// IsValid 检查DictionaryStatus是否有效
func (ds DictionaryStatus) IsValid() bool {
	return IsValidDictionaryStatus(string(ds))
}

// Description 获取DictionaryStatus的描述
func (ds DictionaryStatus) Description() string {
	return GetDictionaryStatusDescription(string(ds))
}

// Color 获取DictionaryStatus的颜色类
func (ds DictionaryStatus) Color() string {
	return GetDictionaryStatusColor(string(ds))
}
