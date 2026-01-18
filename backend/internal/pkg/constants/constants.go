package constants

// API version
const (
	APIVersion = "v1"
	APIPrefix  = "/api/" + APIVersion
)

// Pagination defaults
const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Rate limiting
const (
	MaxLoginAttemptsPerHour      = 5
	MaxRegistrationsPerIPPerHour = 5
	MaxConnectionRequestsPerDay  = 50
	MaxMessagesPerHourPerChat    = 100
	MaxPendingConnectionRequests = 20
)

// Time constants
const (
	ConnectionRequestExpiryDays   = 7
	ConnectionRequestCooldownDays = 0 // Set to 0 for testing, change to 7 or 30 for production
	EmailVerificationExpiryMins   = 10
	MaxEmailVerificationAttempts  = 3
	PasswordResetExpiryHours      = 1
	MessageEditWindowMins         = 15
	MessageDeleteWindowHours      = 24
	MaxMessageEdits               = 5
)

// Content limits
const (
	MaxBioLength               = 200
	MaxUsernameLength          = 30
	MinUsernameLength          = 3
	MaxDisplayNameLength       = 50
	MaxConnectionMessageLength = 500
	MinConnectionMessageLength = 30
	MaxMessageContentLength    = 5000
	MaxGroupNameLength         = 100
	MinGroupNameLength         = 3
	MaxGroupDescriptionLength  = 500
	MaxInterests               = 5
	MaxTeachingLanguages       = 3
	MaxGroupsPerUser           = 10
	MaxFollowing               = 500
	MaxPinnedMessagesPerGroup  = 5
	MaxDevicesPerUser          = 5
)

// Group limits
const (
	DefaultMaxGroupMembers = 100
	MaxGroupMaxMembers     = 500
	MaxGroupAdmins         = 10
	MaxGroupModerators     = 20
	MinGroupMembers        = 3
)

// Streak and gamification
const (
	StreakDecayDays                = 7
	ConnectionStrengthMax          = 100
	MessageStrengthIncrement       = 1
	VoiceNoteStrengthIncrement     = 3
	ScheduledChatStrengthIncrement = 10
	InactivityStrengthDecrement    = 5
)

// File upload limits (in bytes)
const (
	MaxImageSize     = 10 * 1024 * 1024 // 10MB
	MaxVideoSize     = 50 * 1024 * 1024 // 50MB
	MaxVoiceSize     = 10 * 1024 * 1024 // 10MB
	MaxFileSize      = 25 * 1024 * 1024 // 25MB
	MaxVoiceDuration = 5 * 60           // 5 minutes in seconds
	MaxVideoDuration = 30               // 30 seconds
)

// WebSocket
const (
	WSWriteWait       = 10         // seconds
	WSPongWait        = 60         // seconds
	WSPingPeriod      = 54         // seconds (must be less than pongWait)
	WSMaxMessageSize  = 512 * 1024 // 512KB
	HeartbeatInterval = 30         // seconds
)

// Notification channels
const (
	NotificationChannelChat       = "chat_channel"
	NotificationChannelConnection = "connection_channel"
	NotificationChannelGroup      = "group_channel"
	NotificationChannelSystem     = "system_channel"
)

// Cache keys prefixes
const (
	CacheKeyPresence    = "presence:"
	CacheKeySession     = "session:"
	CacheKeyRateLimit   = "rate_limit:"
	CacheKeyMessages    = "chat:messages:"
	CacheKeyUserProfile = "user:profile:"
	CacheKeyTyping      = "typing:"
)

// Cache TTLs (in seconds)
const (
	CacheTTLPresence    = 120   // 2 minutes
	CacheTTLSession     = 86400 // 24 hours
	CacheTTLUserProfile = 300   // 5 minutes
	CacheTTLTyping      = 5     // 5 seconds
)

// Supported languages (ISO 639-1 codes)
var SupportedLanguages = map[string]string{
	"en": "English",
	"es": "Spanish",
	"fr": "French",
	"de": "German",
	"it": "Italian",
	"pt": "Portuguese",
	"ru": "Russian",
	"zh": "Chinese",
	"ja": "Japanese",
	"ko": "Korean",
	"ar": "Arabic",
	"hi": "Hindi",
	"tr": "Turkish",
	"pl": "Polish",
	"nl": "Dutch",
	"sv": "Swedish",
	"no": "Norwegian",
	"da": "Danish",
	"fi": "Finnish",
	"el": "Greek",
	"he": "Hebrew",
	"th": "Thai",
	"vi": "Vietnamese",
	"id": "Indonesian",
	"ms": "Malay",
	"tl": "Tagalog",
	"cs": "Czech",
	"hu": "Hungarian",
	"ro": "Romanian",
	"uk": "Ukrainian",
}

// Proficiency levels
var ProficiencyLevels = []string{
	"beginner",
	"intermediate",
	"advanced",
	"fluent",
	"native",
}

// Allowed file extensions
var AllowedImageExtensions = []string{".jpg", ".jpeg", ".png", ".webp", ".gif"}
var AllowedVideoExtensions = []string{".mp4", ".webm", ".mov"}
var AllowedFileExtensions = []string{".pdf", ".docx", ".txt", ".epub", ".pptx"}
var AllowedVoiceExtensions = []string{".aac", ".m4a", ".mp3", ".ogg"}
