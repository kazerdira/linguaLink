package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// LanguageCategory represents whether a language is being learned or taught
type LanguageCategory string

const (
	LanguageCategoryLearning LanguageCategory = "learning"
	LanguageCategoryTeaching LanguageCategory = "teaching"
)

// Proficiency represents language proficiency level
type Proficiency string

const (
	ProficiencyBeginner     Proficiency = "beginner"
	ProficiencyIntermediate Proficiency = "intermediate"
	ProficiencyAdvanced     Proficiency = "advanced"
	ProficiencyFluent       Proficiency = "fluent"
	ProficiencyNative       Proficiency = "native"
)

// LanguageProfile represents a user's language learning or teaching profile
type LanguageProfile struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID         primitive.ObjectID `bson:"user_id" json:"user_id"`
	LanguageCode   string             `bson:"language_code" json:"language_code"` // ISO 639-1
	LanguageName   string             `bson:"language_name" json:"language_name"` // Display name
	Category       LanguageCategory   `bson:"category" json:"category"`
	Proficiency    Proficiency        `bson:"proficiency" json:"proficiency"`
	Since          time.Time          `bson:"since" json:"since"`
	Certifications []string           `bson:"certifications" json:"certifications"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at" json:"updated_at"`
}

// NewLanguageProfile creates a new language profile
func NewLanguageProfile(userID primitive.ObjectID, langCode, langName string, category LanguageCategory, proficiency Proficiency) *LanguageProfile {
	now := time.Now()
	return &LanguageProfile{
		ID:             primitive.NewObjectID(),
		UserID:         userID,
		LanguageCode:   langCode,
		LanguageName:   langName,
		Category:       category,
		Proficiency:    proficiency,
		Since:          now,
		Certifications: []string{},
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

// UserInterests represents a user's interests and learning preferences
type UserInterests struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID             primitive.ObjectID `bson:"user_id" json:"user_id"`
	Interests          []string           `bson:"interests" json:"interests"`           // Max 5
	LearningGoals      []string           `bson:"learning_goals" json:"learning_goals"` // e.g., "Travel", "Career"
	PreferredChatStyle ChatStyle          `bson:"preferred_chat_style" json:"preferred_chat_style"`
	CreatedAt          time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt          time.Time          `bson:"updated_at" json:"updated_at"`
}

// ChatStyle represents preferred chat style
type ChatStyle string

const (
	ChatStyleCasual     ChatStyle = "casual"
	ChatStyleStructured ChatStyle = "structured"
	ChatStyleMixed      ChatStyle = "mixed"
)

// Availability represents a user's availability schedule
type Availability struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID           primitive.ObjectID `bson:"user_id" json:"user_id"`
	WeeklySchedule   []TimeSlot         `bson:"weekly_schedule" json:"weekly_schedule"`
	InstantAvailable bool               `bson:"instant_available" json:"instant_available"`
	NextAvailable    *time.Time         `bson:"next_available,omitempty" json:"next_available,omitempty"`
	UpdatedAt        time.Time          `bson:"updated_at" json:"updated_at"`
}

// TimeSlot represents a time slot in a weekly schedule
type TimeSlot struct {
	Day      int    `bson:"day" json:"day"`           // 0=Sunday, 1=Monday, etc.
	Start    string `bson:"start" json:"start"`       // "09:00"
	End      string `bson:"end" json:"end"`           // "12:00"
	Timezone string `bson:"timezone" json:"timezone"` // "UTC", "America/New_York"
}

// UserStreak represents user engagement streaks
type UserStreak struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID        primitive.ObjectID `bson:"user_id" json:"user_id"`
	Type          StreakType         `bson:"type" json:"type"`
	CurrentStreak int                `bson:"current_streak" json:"current_streak"`
	LongestStreak int                `bson:"longest_streak" json:"longest_streak"`
	LastActive    time.Time          `bson:"last_active" json:"last_active"`
	FreezeUsed    bool               `bson:"freeze_used" json:"freeze_used"` // Monthly freeze
}

// StreakType represents the type of streak
type StreakType string

const (
	StreakTypeDailyPractice        StreakType = "daily_practice"
	StreakTypeWeeklyGoal           StreakType = "weekly_goal"
	StreakTypeConnectionEngagement StreakType = "connection_engagement"
)

// Achievement represents a user achievement
type Achievement struct {
	ID          string          `bson:"id" json:"id"`
	Name        string          `bson:"name" json:"name"`
	Description string          `bson:"description" json:"description"`
	IconURL     string          `bson:"icon_url" json:"icon_url"`
	Rarity      AchievementRare `bson:"rarity" json:"rarity"`
	Criteria    map[string]any  `bson:"criteria" json:"criteria"`
}

// AchievementRare represents achievement rarity
type AchievementRare string

const (
	RarityCommon    AchievementRare = "common"
	RarityRare      AchievementRare = "rare"
	RarityEpic      AchievementRare = "epic"
	RarityLegendary AchievementRare = "legendary"
)

// UserAchievement represents an unlocked achievement for a user
type UserAchievement struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID        primitive.ObjectID `bson:"user_id" json:"user_id"`
	AchievementID string             `bson:"achievement_id" json:"achievement_id"`
	UnlockedAt    time.Time          `bson:"unlocked_at" json:"unlocked_at"`
}
