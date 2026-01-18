# Language Learning Chat App - Complete Architecture & Business Logic

## Table of Contents
1. [Enhanced Business Logic](#enhanced-business-logic)
2. [Flutter Frontend Architecture](#flutter-frontend-architecture)
3. [Go Backend Architecture](#go-backend-architecture)
4. [Real-Time Communication Architecture](#real-time-communication-architecture)
5. [Database Schema Design](#database-schema-design)
6. [API Endpoints Structure](#api-endpoints-structure)

---

## Enhanced Business Logic

### 1. User Registration & Authentication

#### Registration Flow
**Phase 1: Account Creation**
- Email and password (minimum 8 characters, 1 uppercase, 1 number, 1 special character)
- Username validation: Check uniqueness in real-time (debounced API call every 500ms)
- Rate limiting: Max 5 registration attempts per IP per hour
- Email verification: 6-digit OTP sent via email, expires in 10 minutes, max 3 attempts
- Unverified accounts: Deleted automatically after 24 hours if email not verified

**Phase 2: Profile Setup (Multi-Step Wizard)**
- Step 1: Basic Info (Display name, bio, date of birth for age verification - stored as hash for privacy)
- Step 2: Languages to Learn (multi-select with search, proficiency levels)
- Step 3: Languages to Teach (max 3, proficiency validation)
- Step 4: Profile Picture (optional, can skip and add later)
- Step 5: Interests & Availability (optional but recommended)

**Improvements Over Original:**
- Add OAuth options (Google, Apple) for faster onboarding
- Add "Skip for now" option in profile setup, but enforce 70% completion before accessing chat features
- Implement progressive profiling: Ask for more details gradually as user engages with app
- Add profile strength indicator (e.g., "Your profile is 60% complete")

#### Authentication System
**Token Management:**
- Access Token: JWT, expires in 15 minutes, contains user_id, role, language_ids
- Refresh Token: Stored in MongoDB with device_id, expires in 30 days
- Device tracking: Max 5 active devices per account, oldest device auto-logged out when exceeded
- Refresh token rotation: New refresh token issued on each refresh, old one invalidated

**Session Management:**
- Online status: Updated via WebSocket heartbeat every 30 seconds
- Last seen: Stored with precision to minute (not second for privacy)
- "Last seen" privacy options: Everyone, Connections Only, Nobody
- Auto-logout: After 30 minutes of inactivity (configurable in settings)

### 2. User Profile Management

#### Profile Structure (Enhanced)
**Core Profile Fields:**
```
User {
  id: UUID
  username: string (unique, indexed)
  display_name: string
  email: string (unique, indexed, hashed)
  bio: string (200 chars)
  profile_picture_url: string
  location: {
    country: string
    timezone: string (IANA format)
  }
  age_verified: boolean
  created_at: timestamp
  updated_at: timestamp
  last_active: timestamp
  profile_completion: int (0-100)
  account_status: enum (active, suspended, deactivated)
  privacy_settings: object
}

LanguageProfile {
  user_id: UUID (foreign key)
  language_code: string (ISO 639-1)
  category: enum (learning, teaching)
  proficiency: enum (beginner, intermediate, advanced, fluent, native)
  since: timestamp (when started learning/teaching)
  certifications: array (optional, e.g., "TOEFL 110", "JLPT N2")
}

UserInterests {
  user_id: UUID
  interests: array (max 5 from predefined list)
  learning_goals: array (e.g., "Travel", "Career", "Cultural Interest")
  preferred_chat_style: enum (casual, structured, mixed)
}

Availability {
  user_id: UUID
  weekly_schedule: array of timeslots
  // Format: [{day: 1, start: "09:00", end: "12:00", timezone: "UTC"}, ...]
  instant_available: boolean (for spontaneous chats)
  next_available: timestamp (when user will be free next)
}
```

**Profile Editing Business Rules:**
- Real-time validation on each field
- Unsaved changes warning when navigating away
- Language changes: Immediate for "learning", requires confirmation for "teaching" with impact warning
- Bio offensive content check: Client-side basic filter + server-side ML model check
- Profile picture: Moderation queue for new uploads (auto-approve after first 3 approved photos)
- Update cooldown: Languages (24 hours), Bio (1 hour), Picture (no limit but moderated)

**Profile Visibility & Privacy:**
- Three levels: Public, Connections Only, Private
- Public: Discoverable in search, visible to all
- Connections Only: Discoverable in search but limited info until connected
- Private: Not in search, only direct link works if user shares
- Granular privacy: Separate controls for profile picture, last seen, online status, availability

**Profile Verification Badges:**
- Email Verified (automatic)
- Phone Verified (optional, SMS)
- Language Teacher Badge: Earned after 50 hours of teaching + positive feedback rate >4.5/5
- Active Learner Badge: Given after 30 days consecutive app usage
- Community Helper: Given after 100 helpful messages (based on reactions)

### 3. User Discovery & Matching System

#### Smart Matching Algorithm
**Matching Score Calculation:**
```
Match Score = (Language Complementarity × 40%) + 
              (Timezone Overlap × 20%) + 
              (Availability Match × 15%) + 
              (Interest Alignment × 15%) + 
              (Activity Level Match × 10%)
```

**Language Complementarity:**
- Perfect match: A teaches what B learns AND B teaches what A learns (score: 100)
- One-way match: A teaches what B learns (score: 60)
- Same learning language: Both learning same language (score: 40, for study partners)

**Timezone Overlap:**
- Calculate shared waking hours (assuming 8am-11pm in each timezone)
- Score = (shared hours / 15) × 100

**Activity Level Match:**
- Categorize users: Casual (1-5 chats/week), Regular (6-15), Active (16-30), Power User (30+)
- Match similar activity levels to set expectations

**Discovery Features:**

**1. Smart Recommendations (Home Feed)**
- Refreshes every 6 hours or on manual pull-to-refresh
- 20 users per refresh, ordered by match score
- Filtering options:
  - Language (multi-select)
  - Proficiency level range
  - Timezone (±2 hours, ±4 hours, ±6 hours, any)
  - Online now / Active today / Active this week
  - Has availability marked for current time
- Card UI shows: Picture, name, age, top 3 languages, match score badge, "Last active X ago"

**2. Advanced Search**
- Text search: Username, display name, bio keywords
- Filter combinations: Language + Proficiency + Location + Interest + Availability
- Sort by: Match score, Recent activity, Newest members, Most connections
- Search history: Last 10 searches saved locally
- Saved searches: Up to 5 saved filter combinations with notifications when new matches appear

**3. "Available Now" Feature**
- Real-time list of users currently marked as available for instant chat
- Users can set themselves as "Available now for 30 mins / 1 hour / 2 hours"
- Prominent banner on home screen
- Quick connect: Send instant connection request with predefined message templates

**4. Language Circles**
- Public groups discoverable by language (like communities)
- Not the same as group chats (more like forums meets chat rooms)
- Users can join up to 10 circles
- Each circle has feed of announcements, questions, resource sharing
- Can find potential chat partners within circles

### 4. Connection System

#### Connection Request Flow

**Sending Request:**
- From profile page: "Connect" button
- Modal appears: Select language focus for this connection (which language to practice)
- Message field: 30-500 characters (increased minimum to ensure meaningful requests)
- Optional: Suggest first meeting time from your availability
- Rate limit: Max 20 pending requests at once, max 50 requests per day
- AI suggestion: App suggests personalized message template based on profiles

**Request States:**
```
ConnectionRequest {
  id: UUID
  sender_id: UUID
  receiver_id: UUID
  message: string
  language_focus: string (ISO code)
  suggested_time: timestamp (optional)
  status: enum (pending, accepted, declined, expired, cancelled)
  created_at: timestamp
  responded_at: timestamp
  expires_at: timestamp (created_at + 7 days)
}
```

**Receiving Request:**
- Push notification: "[User] wants to practice [Language] with you"
- In-app: Notification badge + dedicated "Requests" tab in Connections section
- Request card shows: Sender profile preview, their message, language focus, mutual connections count
- Actions: Accept, Decline, Ignore, Block & Report
- Quick actions: "Accept & Message" (opens chat immediately), "Accept & Schedule" (proposes meeting time)

**Request Management:**
- Pending expiry: After 7 days, auto-declines and notifies sender
- Resend restriction: 30 days cooldown to same user after decline/expire
- Cancel request: Sender can cancel anytime before response
- Bulk actions: Accept/decline multiple requests at once

**Connection Lifecycle:**
```
Connection {
  id: UUID
  user_1_id: UUID
  user_2_id: UUID
  language_focus: string (can be updated by either user)
  connected_at: timestamp
  total_messages: int (incremented on each message)
  last_message_at: timestamp
  connection_strength: int (0-100, based on interaction frequency)
  is_favorite: boolean (can be set by either user)
  notes: string (private notes about this connection, only visible to note taker)
}
```

**Connection Strength Algorithm:**
- Increases: Each message (+1), Voice notes (+3), Scheduled chats completed (+10)
- Decreases: No interaction for 7 days (-5), declining scheduled chat (-10)
- Used for: Sorting connections list, recommending to reconnect with inactive connections

#### Follow System (Enhanced)

**Following vs Connections:**
- Following: One-way, public updates, no direct messaging
- Connections: Two-way, direct messaging, private interactions
- Can follow without connecting, can connect without following

**Following Mechanics:**
- Max follows: 500 (to prevent spam accounts)
- Follow back: Auto-suggest when someone follows you
- Unfollow: Silent, no notification to unfollowed user
- Mutual follow: Special badge shown on profile

**Follower Notifications:**
- Configurable: Off, Connections Only, Everyone
- Batched: "You have 5 new followers" instead of 5 separate notifications
- Weekly digest: Email with follower summary (optional)

**Content from Followed Users:**
- Status Updates: Short posts (280 chars) about learning progress, availability, questions
- Study Logs: Share what they learned today (optional)
- Resource Shares: Links, articles, tips
- Feed: Chronological feed of updates from followed users on Home screen

### 5. Messaging System - One-on-One Chats

#### Chat Infrastructure

**Message Types & Formats:**
```
Message {
  id: UUID
  chat_id: UUID
  sender_id: UUID
  type: enum (text, image, voice, video, file, system)
  content: string (or URL for media)
  metadata: object {
    // For text
    mentions: array of user_ids
    language_detected: string (auto-detect for language practice feedback)
    
    // For media
    mime_type: string
    file_size: int
    duration: int (for voice/video)
    thumbnail_url: string (for video)
    dimensions: {width: int, height: int} (for images)
    
    // For files
    filename: string
    
    // For system messages
    system_type: enum (user_joined, user_left, chat_created, etc.)
  }
  reply_to: UUID (message_id if replying)
  reactions: array [{user_id: UUID, emoji: string, created_at: timestamp}]
  status: enum (sending, sent, delivered, seen)
  delivered_at: timestamp
  seen_at: timestamp
  edited_at: timestamp (if edited)
  deleted_at: timestamp (soft delete)
  created_at: timestamp
}
```

**Message Limits & Rules:**
- Text: 1-5000 characters (increased from 1000 for detailed explanations)
- Images: Max 10MB, auto-compressed to 2MB, formats: JPEG, PNG, WebP, GIF
- Voice notes: Max 5 minutes (increased for detailed practice), format: AAC, compressed
- Video messages: Max 30 seconds, max 50MB, auto-compressed
- Files: Max 25MB, formats: PDF, DOCX, TXT, EPUB, PPT (language learning resources)
- Rate limit: Max 100 messages per hour per chat (prevents spam)

#### Message Delivery & Status System

**Status Flow:**
```
1. SENDING (local only, shown to sender while uploading)
2. SENT (message reached server successfully)
   - Single checkmark icon
   - Timestamp stored
   
3. DELIVERED (message pushed to recipient's device)
   - Double checkmark icon
   - Delivered timestamp
   - May not be delivered if recipient is offline (queued on server)
   
4. SEEN (recipient opened chat and scrolled to message)
   - Double checkmark turns blue
   - "Seen at HH:MM" timestamp
   - Only marks as seen when message is in viewport for >1 second
```

**Seen Receipt Privacy:**
- Settings option: "Send seen receipts" (On/Off)
- When Off: Messages only show "Delivered" even after seeing
- Typing indicator still works even with seen receipts off
- Cannot disable for group chats (explained to user)

**Typing Indicator:**
- Shows "Typing..." with animated dots
- Triggers after 500ms of continuous typing
- Disappears after 5 seconds of no typing or when message is sent
- In groups: Shows "Alice is typing..." or "Alice and 2 others are typing..."

**Online Status Indicators:**
- Green dot: Online now (active in last 2 minutes)
- Orange dot: Away (active 2-10 minutes ago)
- Grey: Offline (show "Last seen" or "Last seen a while ago" based on privacy settings)
- "Last seen" formats: "Just now", "5 min ago", "Today at 2:45 PM", "Yesterday", "Last seen Monday", "Last seen long ago"

#### Chat Features

**Message Actions:**

1. **Reply (Threading)**
   - Long-press or swipe right on message to reply
   - Shows quoted message above your reply
   - Tap on quoted message to scroll to original
   - Max nesting: 1 level (reply to reply shows as reply to original)

2. **Reactions**
   - Quick reactions: ❤️ 👍 😂 😮 😢 🎉 + custom emoji picker
   - Max 12 different reactions per message
   - Shows count + list of reactors on tap
   - Real-time updates

3. **Edit Message**
   - Available for 15 minutes after sending (increased from 5)
   - Shows "Edited" label
   - Edit history stored (viewable by long-press on "Edited" label)
   - Max 5 edits per message

4. **Delete Message**
   - Delete for me: Removes from your view only
   - Delete for everyone: Removes for both, shows "Message deleted" placeholder
   - Time limit for "delete for everyone": 24 hours
   - Cannot delete if recipient has already quoted it in a reply (shows warning)

5. **Forward Message**
   - Select single or multiple messages
   - Forward to other chats or groups
   - Shows "Forwarded" label
   - Cannot forward deleted messages

6. **Copy, Share, Save**
   - Copy text to clipboard
   - Share outside app (system share sheet)
   - Save media to device (asks permission)

7. **Report Message**
   - Report spam, harassment, inappropriate content
   - Attaches message context (5 messages before/after for review)

**Chat Search & Organization:**
- Search within chat: Keywords, sender (in groups), date range, media type
- Starred messages: Star important messages, view all starred in separate list
- Shared media viewer: Gallery view of all images/videos/files in chat
- Export chat: Export last N messages as TXT file (privacy: requires recipient consent notification)

**Voice & Video Messages:**
- Voice notes: Record button with slide to cancel, shows waveform while recording
- Playback: Speed controls (1x, 1.5x, 2x), scrubbing, timestamp display
- Video messages: Front/back camera toggle, countdown timer
- Auto-download settings: Wi-Fi only, Always, Never (per media type)

#### Notification System

**Message Notifications (Detailed):**

**Notification Delivery:**
- Push notification via FCM (Android) / APNs (iOS)
- In-app notification banner (when app is open but not in that chat)
- Notification center entry
- Badge count on app icon

**Notification Content:**
```
{
  title: "[Display Name]"
  body: "Message preview (first 100 chars)" // or "[Photo]", "[Voice message]", etc.
  image: "profile_picture_thumbnail_url"
  data: {
    chat_id: UUID
    message_id: UUID
    sender_id: UUID
    type: "chat"
  }
}
```

**Notification Behaviors:**
- Sound: Default or custom per chat
- Vibration: On/Off per chat
- LED: Color customization (Android)
- Heads-up display: On/Off
- Lock screen: Show/Hide content

**Notification Grouping:**
- Same chat: Stacks into single expandable notification
- Shows message count: "5 new messages"
- Expanded view: Shows last 3 messages
- Inline reply: Reply directly from notification

**Mute Options:**
- Per chat: 30 min, 1 hour, 8 hours, 24 hours, 1 week, Until turned back on
- Global: Mute all notifications (Do Not Disturb mode)
- Scheduled DND: Based on sleep schedule from availability
- Muted chat indicator: Bell with slash icon

**Smart Notification Filtering:**
- Priority mode: Only notifications from starred connections
- Keyword filters: Only notify if message contains specific words
- Mentioned only: In groups, only notify when @mentioned

**Notification Management:**
- Mark as read: Clears notification without opening chat
- Notification history: Last 100 notifications (7 days retention)
- Clear all: Bulk clear notifications

### 6. Group Chats

#### Group Creation & Structure

**Creation Flow:**
```
GroupChat {
  id: UUID
  name: string (3-100 characters)
  description: string (max 500 characters)
  profile_picture_url: string (optional)
  language_focus: string (ISO code, single language)
  category: enum (conversation_practice, study_group, cultural_exchange, teaching, casual)
  created_by: UUID (creator user_id)
  created_at: timestamp
  member_count: int
  max_members: int (default 100, configurable)
  is_public: boolean (discoverable vs invite-only)
  settings: object {
    allow_member_invites: boolean
    only_admins_can_post: boolean
    message_approval_required: boolean (for large groups)
    allow_polls: boolean
    allow_file_sharing: boolean
  }
}

GroupMember {
  group_id: UUID
  user_id: UUID
  role: enum (creator, admin, moderator, member)
  joined_at: timestamp
  last_read_message_id: UUID
  notification_preference: enum (all, mentions_only, muted)
  nickname: string (optional, group-specific nickname)
}
```

**Group Roles & Permissions:**

| Action | Creator | Admin | Moderator | Member |
|--------|---------|-------|-----------|--------|
| Send messages | ✓ | ✓ | ✓ | ✓ |
| Edit group info | ✓ | ✓ | ✗ | ✗ |
| Add members | ✓ | ✓ | ✓ | Configurable |
| Remove members | ✓ | ✓ | ✓ (non-admins) | ✗ |
| Delete messages | ✓ | ✓ | ✓ | Own only |
| Pin messages | ✓ | ✓ | ✓ | ✗ |
| Create polls | ✓ | ✓ | ✓ | Configurable |
| Promote members | ✓ | ✓ | ✗ | ✗ |
| Change settings | ✓ | ✓ | ✗ | ✗ |
| Disband group | ✓ | ✗ | ✗ | ✗ |

**Group Limits:**
- Minimum members: 3 (including creator)
- Maximum members: 100 (default), up to 500 for established groups (after 30 days + high engagement)
- Maximum admins: 10
- Maximum moderators: 20

#### Group Messaging

**Message Display:**
- Shows sender profile picture thumbnail
- Sender name above message
- Long-press on sender to: View profile, Mention, Send DM, View member info
- Different color scheme from one-on-one to visually distinguish

**Mentions & Tagging:**
- @username to mention: Sends special notification to that member
- @everyone: Mentions all (only admins can use, rate limited to once per hour)
- Mention autocomplete: Shows member list as you type "@"
- Mentioned messages: Highlighted in different color for mentioned user

**Reply Threading in Groups:**
- Same as one-on-one but more crucial in groups
- Shows mini thread view: Original message + count of replies
- Tap to expand full thread
- Thread participants shown
- Can follow specific threads for notifications

**Group Message Reactions:**
- Same as one-on-one
- Shows reaction count with top reactors
- Tap to see full list of all reactors

#### Group Features

**1. Polls**
```
GroupPoll {
  id: UUID
  group_id: UUID
  created_by: UUID
  question: string (max 200 chars)
  options: array of strings (2-10 options, max 100 chars each)
  allow_multiple_answers: boolean
  anonymous: boolean (hide voter names)
  closes_at: timestamp (auto-close or manual)
  status: enum (active, closed)
}

PollVote {
  poll_id: UUID
  user_id: UUID
  option_indices: array of int
  voted_at: timestamp
}
```

- Create poll: Modal with question + options
- Vote: Tap option(s), can change vote until poll closes
- Results: Bar chart showing percentage + vote count
- Notification: All members notified when new poll created
- Auto-reminder: Notify non-voters 1 hour before closing

**2. Pinned Messages**
- Max 5 pinned messages per group
- Show at top of chat in collapsible banner
- Includes: Text, images, files (for resources)
- Notification when new message pinned
- History: View all past pinned messages

**3. Shared Media & Files**
- Dedicated tab: Photos, Videos, Files, Links
- Grid view for images/videos
- File manager style list for documents
- Download all: Batch download option
- Storage info: Shows total storage used by group

**4. Events & Scheduling**
```
GroupEvent {
  id: UUID
  group_id: UUID
  title: string
  description: string
  scheduled_time: timestamp
  duration: int (minutes)
  event_type: enum (conversation_session, lesson, study_group, social)
  max_participants: int (optional)
  created_by: UUID
}

EventRSVP {
  event_id: UUID
  user_id: UUID
  status: enum (going, maybe, not_going)
  responded_at: timestamp
}
```

- Admins create events
- Calendar integration: Add to device calendar
- Reminders: 24 hours, 1 hour, 15 minutes before
- Video call link: Integrate with Zoom/Google Meet (external)

**5. Group Announcements**
- Special message type: Prominent banner, everyone notified
- Only admins can post
- Cannot be deleted by non-admins
- Archived in separate "Announcements" section

#### Group Management

**Adding Members:**
- Invite link: Shareable link with expiry (24 hours, 7 days, 30 days, never)
- Direct invite: Select from connections list
- Approval system: For public groups, join requests require admin approval
- Invite limit: Each member can invite max 10 people per week (prevents spam)

**Removing Members:**
- Admin action: Remove with reason (stored for records)
- Removed member can see they were removed but not reason (privacy)
- Ban option: Cannot rejoin or be re-invited
- Banned list: Admins can view and unban

**Leaving Groups:**
- Any member can leave anytime
- No notification to group (privacy)
- If admin leaves: Auto-promotes next longest-serving admin
- If creator leaves: Cannot leave until transferring ownership or disbanding

**Group Discovery (for Public Groups):**
- Explore page: Browse public groups by language
- Sort by: Member count, Activity, Newest, Recommended
- Group card shows: Name, description, language, member count, activity level
- Join request: Send request with message (why you want to join)

**Group Moderation:**
- Report message: Any member can report
- Report group: External users can report for review
- Auto-moderation: Mute member after 3 warnings
- Strike system: 3 strikes = temporary ban, 5 strikes = permanent ban
- Appeal: Banned members can appeal to creator

#### Group Notifications

**Notification Modes (Per Group):**
1. **All messages**: Every message triggers notification
2. **Mentions only**: Only when @mentioned or replied to
3. **Important only**: Announcements, polls, events
4. **Muted**: No notifications

**Smart Group Notifications:**
- Batch messages: "15 new messages in [Group]" instead of 15 separate
- Highlight important: Separate notification for mentions even if batching enabled
- Active chat suppression: No notification if you're currently viewing the group

### 7. Privacy & Safety

#### Blocking System

**Block Functionality:**
```
BlockedUser {
  blocker_id: UUID
  blocked_id: UUID
  reason: enum (spam, harassment, uncomfortable, other)
  blocked_at: timestamp
  notes: string (private, only for blocker)
}
```

**Block Effects:**
- Blocked user cannot: Message, call, follow, see profile, see online status, add to groups
- Blocker sees: "This user is unavailable" if trying to interact
- Existing connections: Automatically disconnected
- Group chats: If both in same group, blocked user's messages appear as "[Blocked user]" to blocker
- Discoverability: Never appear in each other's search results or recommendations

**Block Management:**
- Blocked list: View all blocked users in settings
- Unblock: One-tap unblock, requires confirmation
- No notification: Blocked user never knows they're blocked
- Export list: Download blocked user list for records

#### Reporting System

**Report Types:**
- Spam: Unwanted messages, fake accounts
- Harassment: Bullying, threats, hate speech
- Inappropriate content: Sexual content, violence, illegal activity
- Impersonation: Pretending to be someone else
- Scam: Phishing, fraudulent activity
- Other: Free text description

**Report Flow:**
```
Report {
  id: UUID
  reporter_id: UUID
  reported_user_id: UUID (optional for group reports)
  reported_group_id: UUID (optional)
  reported_message_id: UUID (optional)
  type: enum
  description: string
  evidence_urls: array (screenshot uploads)
  context_messages: array (5 messages before/after for context)
  status: enum (pending, under_review, resolved, dismissed)
  created_at: timestamp
}
```

**Report Handling:**
- Automated triage: ML model flags high-severity reports
- Human review: Moderation team reviews within 24 hours
- Thresholds: 
  - 3 reports in 7 days: Warning to user
  - 5 reports in 30 days: 7-day suspension
  - 10 reports in 90 days: Permanent ban
- Appeal process: Users can appeal suspensions with explanation

#### Privacy Settings (Comprehensive)

**Profile Privacy:**
- Profile visibility: Public, Connections, Private
- Profile picture: Everyone, Connections, Nobody
- Bio: Everyone, Connections, Nobody (independent of profile visibility)
- Languages: Always visible (core app functionality)
- Location: Everyone, Connections, Nobody, Approximate (country only)

**Activity Privacy:**
- Online status: Everyone, Connections, Nobody
- Last seen: Everyone, Connections, Nobody
- Currently available: Everyone, Connections, Nobody
- Availability schedule: Everyone, Connections, Nobody

**Interaction Privacy:**
- Who can send connection requests: Everyone, Connections of connections, Nobody (closed for new connections)
- Who can follow me: Everyone, Approval required, Nobody
- Who can add me to groups: Everyone, Connections, Admins I trust (whitelist), Nobody
- Who can see my connections: Everyone, Connections, Nobody
- Who can see who I follow: Everyone, Connections, Nobody

**Messaging Privacy:**
- Send seen receipts: On, Off
- Send typing indicator: On, Off
- Allow message forwarding: On, Off (others can't forward your messages)
- Allow screenshots: On, Off (shows warning notification if someone screenshots)

**Data Privacy:**
- Download my data: Export all user data as JSON
- Delete specific data: Delete messages older than X, delete media, delete voice notes
- Data retention: Auto-delete inactive chat history after 1 year (configurable)

#### Safety Features

**1. Verified Accounts**
- Email verified (automatic on signup)
- Phone verified (optional, required for certain features)
- ID verified (manual review, for teachers offering paid lessons)

**2. Age Restrictions**
- 18+ only during signup
- Age verification via document upload (for suspicious accounts)
- Automated detection: ML model flags potential underage users

**3. Content Moderation**
- Offensive language filter: Automatically flag messages with profanity (user can disable)
- Image moderation: ML model scans uploaded images for inappropriate content
- Link safety: Check links against safe browsing database

**4. Suspicious Activity Detection**
- Mass messaging: Flagged and rate-limited
- Rapid connection requests: Automatic cooldown
- Profile switching: Frequent profile changes trigger review
- Location spoofing: Detect VPN/proxy usage patterns

### 8. Notifications (Comprehensive)

#### Notification Center

**Structure:**
```
Notification {
  id: UUID
  user_id: UUID
  type: enum (message, connection_request, connection_accepted, group_invite, 
              mention, reaction, follow, event_reminder, announcement, system)
  title: string
  body: string
  icon_url: string
  deeplink: string (for navigation)
  data: object (contextual data)
  priority: enum (low, normal, high, urgent)
  read: boolean
  created_at: timestamp
  expires_at: timestamp
}
```

**Notification Categories:**

**1. Message Notifications**
- One-on-one: "[Name]: [Preview]"
- Group: "[Group Name]": [Sender]: [Preview]"
- Mention: "Mentioned you in [Group Name]"
- Reply: "[Name] replied to your message"

**2. Connection Notifications**
- Request received: "[Name] wants to connect"
- Request accepted: "[Name] accepted your request"
- Request declined: Silent (no notification)
- Connection milestone: "You and [Name] have exchanged 100 messages!"

**3. Group Notifications**
- Invited: "[Name] invited you to [Group]"
- Joined: "[Name] joined [Group]" (only if <20 members)
- Role change: "You're now an admin in [Group]"
- Removed: "You've been removed from [Group]"
- Poll created: "New poll in [Group]: [Question]"
- Event reminder: "[Event] starts in 1 hour"

**4. Follow Notifications**
- New follower: "[Name] started following you"
- Follow milestone: "You have 50 followers!"

**5. System Notifications**
- Account: "Your email was changed", "New device login"
- Updates: "New feature available", "App update required"
- Moderation: "You received a warning", "Your report was resolved"

#### Notification Settings (Granular)

**Global Settings:**
- Enable/disable all notifications
- DND schedule: Set quiet hours
- Priority mode: Only high-priority notifications during DND

**Per-Type Settings:**
- Each notification type can be: On, Off, Priority only
- Sound: Default, Custom, Silent
- Vibration pattern: Short, Long, Custom, Off

**Per-Chat/Group Settings:**
- Override global settings
- Custom notification sound
- Vibration intensity

**Delivery Preferences:**
- Push notifications: On/Off
- In-app notifications: On/Off
- Email summaries: None, Daily, Weekly
- SMS: Critical only (account security)

#### Notification Delivery

**Multi-Device Synchronization:**
- Notification delivered to all active devices
- Reading on one device marks as read on all
- Smart dismissal: Dismiss on phone = dismiss on tablet

**Delivery Timing:**
- Immediate: High-priority messages
- Batched: Low-priority grouped every 15 minutes
- Scheduled: Weekly summary emails

**Notification Actions:**
- Quick reply: Reply directly from notification
- Mark as read: Dismiss without opening
- Mute chat: Quick mute from notification
- Block sender: One-tap block

**Rich Notifications:**
- Inline media: Show image preview in notification
- Action buttons: Reply, Mute, View Profile
- Expandable: Expand to see more content

### 9. Additional Features

#### User Engagement

**1. Streaks & Gamification**
```
UserStreak {
  user_id: UUID
  type: enum (daily_practice, weekly_goal, connection_engagement)
  current_streak: int
  longest_streak: int
  last_active: date
}
```

- Daily login streak: Consecutive days logging in
- Practice streak: Days with at least 1 conversation
- Learning streak: Days marking study progress
- Streak recovery: 1 "freeze" per month to preserve streak

**2. Achievements & Badges**
```
Achievement {
  id: string
  name: string
  description: string
  icon_url: string
  rarity: enum (common, rare, epic, legendary)
  criteria: object (unlock conditions)
}
```

Examples:
- "First Connection": Accept your first connection
- "Polyglot": Learning 5+ languages
- "Teacher's Pet": 50 hours teaching
- "Early Bird": Active before 6 AM for 7 consecutive days
- "Night Owl": Active after 11 PM for 7 consecutive days
- "Conversation Master": 1000 messages sent
- "Listener": 100 voice messages received

**3. Learning Progress Tracking**
```
LearningProgress {
  user_id: UUID
  language_code: string
  started_date: date
  current_level: enum (A1, A2, B1, B2, C1, C2)
  practice_hours: int
  conversation_count: int
  resources_completed: array
  notes: text (journal)
}
```

- Weekly progress report: Summary of practice time, conversations, new words
- Progress visualization: Charts, graphs, calendar heatmap
- Goal setting: Set weekly/monthly targets
- Shared progress: Option to share milestones with connections

**4. Resource Library**
```
Resource {
  id: UUID
  type: enum (article, video, podcast, exercise, flashcard_deck)
  title: string
  description: string
  language: string
  difficulty: enum (beginner, intermediate, advanced)
  url: string
  uploaded_by: UUID (user contribution)
  rating: float
  view_count: int
}
```

- User-contributed resources
- Curated collections by language
- Upvote/downvote system
- Bookmark resources
- Share directly in chats

#### Settings & Account Management

**App Settings:**
```
UserSettings {
  // Display
  theme: enum (light, dark, auto)
  language: string (app interface language)
  font_size: enum (small, medium, large, xl)
  
  // Connectivity
  auto_download_media: enum (wifi_only, always, never)
  data_saver_mode: boolean
  
  // Notifications (as detailed above)
  
  // Privacy (as detailed above)
  
  // Chat
  enter_key_behavior: enum (send, new_line)
  chat_wallpaper: string (url or local path)
  chat_font: enum (default, serif, mono)
  
  // Accessibility
  screen_reader_mode: boolean
  high_contrast: boolean
  reduce_animations: boolean
}
```

**Account Actions:**
- Change email: Verify new email via OTP
- Change password: Require current password
- Two-factor authentication: TOTP via authenticator app
- Active sessions: View and revoke device sessions
- Deactivate account: Temporary, can reactivate within 30 days
- Delete account: Permanent after 30-day grace period

**Data Management:**
- Storage usage: Breakdown by media type
- Clear cache: Local app cache
- Clear chat history: Selective or all
- Export data: GDPR compliance, full data export
- Import data: Restore from previous export

---

## Flutter Frontend Architecture

### Clean Architecture Layers

#### 1. Presentation Layer

**Structure:**
```
lib/
  presentation/
    screens/
      auth/
        login_screen.dart
        signup_screen.dart
        email_verification_screen.dart
        profile_setup/
          setup_wizard_screen.dart
          languages_selection_screen.dart
          interests_selection_screen.dart
      home/
        home_screen.dart
        discovery_screen.dart
        available_now_screen.dart
      profile/
        profile_screen.dart
        edit_profile_screen.dart
        settings/
          settings_screen.dart
          privacy_settings_screen.dart
          notification_settings_screen.dart
      connections/
        connections_list_screen.dart
        connection_requests_screen.dart
        user_profile_screen.dart
      chat/
        chat_list_screen.dart
        chat_screen.dart
        chat_info_screen.dart
        media_viewer_screen.dart
      groups/
        group_list_screen.dart
        group_chat_screen.dart
        group_info_screen.dart
        create_group_screen.dart
        manage_group_screen.dart
      notifications/
        notification_center_screen.dart
    widgets/
      common/
        custom_button.dart
        custom_text_field.dart
        loading_indicator.dart
        error_widget.dart
        empty_state_widget.dart
      auth/
        language_selector.dart
        proficiency_level_picker.dart
      profile/
        profile_picture_widget.dart
        language_badge.dart
        availability_grid.dart
      chat/
        message_bubble.dart
        typing_indicator.dart
        chat_input.dart
        voice_recorder.dart
        message_reactions.dart
      connections/
        connection_card.dart
        user_card.dart
        match_score_badge.dart
    blocs/
      auth/
        auth_bloc.dart
        auth_event.dart
        auth_state.dart
      profile/
        profile_bloc.dart
        profile_event.dart
        profile_state.dart
      chat/
        chat_bloc.dart
        chat_list_bloc.dart
        message_bloc.dart
      connections/
        connections_bloc.dart
        discovery_bloc.dart
      groups/
        group_bloc.dart
        group_list_bloc.dart
      notifications/
        notification_bloc.dart
```

**BLoC Pattern Implementation:**

Each BLoC manages a specific feature's state:

**Example: ChatBloc**
```
Events:
- LoadChat(chatId)
- SendMessage(message)
- LoadMoreMessages(chatId, offset)
- MarkMessageAsSeen(messageId)
- EditMessage(messageId, newContent)
- DeleteMessage(messageId, deleteForEveryone)
- ReactToMessage(messageId, emoji)
- StartTyping()
- StopTyping()
- SubscribeToRealtimeUpdates(chatId)
- UnsubscribeFromRealtimeUpdates()

States:
- ChatInitial()
- ChatLoading()
- ChatLoaded(chat, messages, hasMore)
- ChatLoadingMore()
- MessageSending(tempMessage)
- MessageSent(message)
- MessageFailed(error, tempMessage)
- MessageReceived(message)
- MessageStatusUpdated(messageId, status)
- TypingStatusChanged(isTyping, userId)
- ChatError(error)
```

**State Management Flow:**
1. UI dispatches event to BLoC
2. BLoC processes event, calls use cases from domain layer
3. Use cases interact with repositories
4. Repository returns data or errors
5. BLoC emits new state
6. UI rebuilds based on new state using BlocBuilder/BlocListener

#### 2. Domain Layer

**Structure:**
```
lib/
  domain/
    entities/
      user.dart
      language_profile.dart
      connection.dart
      message.dart
      chat.dart
      group.dart
      notification.dart
    repositories/
      auth_repository.dart
      user_repository.dart
      chat_repository.dart
      connection_repository.dart
      group_repository.dart
      notification_repository.dart
      media_repository.dart
    usecases/
      auth/
        login_usecase.dart
        signup_usecase.dart
        verify_email_usecase.dart
        logout_usecase.dart
        refresh_token_usecase.dart
      profile/
        get_profile_usecase.dart
        update_profile_usecase.dart
        upload_profile_picture_usecase.dart
      chat/
        get_chats_usecase.dart
        get_messages_usecase.dart
        send_message_usecase.dart
        update_message_status_usecase.dart
        delete_message_usecase.dart
      connections/
        search_users_usecase.dart
        send_connection_request_usecase.dart
        respond_to_request_usecase.dart
        get_recommendations_usecase.dart
      realtime/
        subscribe_to_messages_usecase.dart
        subscribe_to_presence_usecase.dart
    failures/
      failures.dart (base failure class and specific failures)
```

**Entity Examples:**

```dart
// Entities are pure Dart classes with business logic

class Message {
  final String id;
  final String chatId;
  final String senderId;
  final MessageType type;
  final String content;
  final MessageMetadata? metadata;
  final String? replyToId;
  final List<Reaction> reactions;
  final MessageStatus status;
  final DateTime? deliveredAt;
  final DateTime? seenAt;
  final DateTime? editedAt;
  final DateTime createdAt;
  final bool isDeleted;

  // Business logic methods
  bool canBeEdited(String currentUserId) {
    return senderId == currentUserId && 
           !isDeleted &&
           DateTime.now().difference(createdAt).inMinutes < 15;
  }

  bool canBeDeletedForEveryone(String currentUserId) {
    return senderId == currentUserId &&
           DateTime.now().difference(createdAt).inHours < 24;
  }

  bool isSeenByRecipient() => status == MessageStatus.seen;
}
```

**Use Case Pattern:**

```dart
// Each use case encapsulates a single business operation

abstract class UseCase<Type, Params> {
  Future<Either<Failure, Type>> call(Params params);
}

class SendMessageUseCase implements UseCase<Message, SendMessageParams> {
  final ChatRepository repository;
  
  SendMessageUseCase(this.repository);

  @override
  Future<Either<Failure, Message>> call(SendMessageParams params) async {
    // Validation
    if (params.content.isEmpty) {
      return Left(ValidationFailure('Message cannot be empty'));
    }
    
    if (params.content.length > 5000) {
      return Left(ValidationFailure('Message too long'));
    }

    // Business logic
    return await repository.sendMessage(
      chatId: params.chatId,
      content: params.content,
      type: params.type,
      replyToId: params.replyToId,
    );
  }
}
```

#### 3. Data Layer

**Structure:**
```
lib/
  data/
    models/
      user_model.dart
      message_model.dart
      chat_model.dart
      group_model.dart
      connection_model.dart
    repositories/
      auth_repository_impl.dart
      user_repository_impl.dart
      chat_repository_impl.dart
      connection_repository_impl.dart
    datasources/
      remote/
        auth_remote_datasource.dart
        user_remote_datasource.dart
        chat_remote_datasource.dart
        websocket_datasource.dart
      local/
        auth_local_datasource.dart
        chat_local_datasource.dart
        cache_manager.dart
    providers/
      api_provider.dart
      websocket_provider.dart
```

**Model Pattern:**

```dart
// Models extend entities and handle serialization

class MessageModel extends Message {
  MessageModel({
    required String id,
    required String chatId,
    // ... other fields
  }) : super(
    id: id,
    chatId: chatId,
    // ...
  );

  // Serialization
  factory MessageModel.fromJson(Map<String, dynamic> json) {
    return MessageModel(
      id: json['id'],
      chatId: json['chat_id'],
      senderId: json['sender_id'],
      type: MessageType.values.byName(json['type']),
      content: json['content'],
      status: MessageStatus.values.byName(json['status']),
      reactions: (json['reactions'] as List)
          .map((r) => ReactionModel.fromJson(r))
          .toList(),
      createdAt: DateTime.parse(json['created_at']),
      // ...
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'chat_id': chatId,
      'sender_id': senderId,
      'type': type.name,
      'content': content,
      // ...
    };
  }

  // Convert to entity
  Message toEntity() => this;
}
```

**Repository Implementation:**

```dart
class ChatRepositoryImpl implements ChatRepository {
  final ChatRemoteDataSource remoteDataSource;
  final ChatLocalDataSource localDataSource;
  final NetworkInfo networkInfo;

  ChatRepositoryImpl({
    required this.remoteDataSource,
    required this.localDataSource,
    required this.networkInfo,
  });

  @override
  Future<Either<Failure, List<Message>>> getMessages({
    required String chatId,
    int? limit,
    String? beforeMessageId,
  }) async {
    // Check network
    if (!await networkInfo.isConnected) {
      // Return cached data
      try {
        final cachedMessages = await localDataSource.getCachedMessages(chatId);
        return Right(cachedMessages.map((m) => m.toEntity()).toList());
      } catch (e) {
        return Left(CacheFailure());
      }
    }

    // Fetch from remote
    try {
      final messages = await remoteDataSource.getMessages(
        chatId: chatId,
        limit: limit,
        beforeMessageId: beforeMessageId,
      );
      
      // Cache the data
      await localDataSource.cacheMessages(chatId, messages);
      
      return Right(messages.map((m) => m.toEntity()).toList());
    } on ServerException {
      return Left(ServerFailure());
    } on NetworkException {
      return Left(NetworkFailure());
    }
  }

  @override
  Future<Either<Failure, Message>> sendMessage({
    required String chatId,
    required String content,
    required MessageType type,
    String? replyToId,
  }) async {
    try {
      final message = await remoteDataSource.sendMessage(
        chatId: chatId,
        content: content,
        type: type,
        replyToId: replyToId,
      );
      
      // Update local cache
      await localDataSource.addMessage(chatId, message);
      
      return Right(message.toEntity());
    } on ServerException {
      return Left(ServerFailure());
    }
  }
}
```

#### 4. Core Layer

**Structure:**
```
lib/
  core/
    constants/
      api_constants.dart
      app_constants.dart
      storage_keys.dart
    errors/
      exceptions.dart
      failures.dart
    network/
      network_info.dart
      api_client.dart
      websocket_client.dart
      interceptors/
        auth_interceptor.dart
        logging_interceptor.dart
        error_interceptor.dart
    utils/
      validators.dart
      date_formatter.dart
      file_helper.dart
      permission_handler.dart
    services/
      notification_service.dart
      local_storage_service.dart
      secure_storage_service.dart
      media_service.dart
      audio_service.dart
    theme/
      app_theme.dart
      colors.dart
      text_styles.dart
```

**Dependency Injection:**

```dart
// Using get_it for DI

final sl = GetIt.instance;

Future<void> init() async {
  // BLoCs
  sl.registerFactory(() => AuthBloc(
    loginUseCase: sl(),
    signupUseCase: sl(),
    logoutUseCase: sl(),
  ));
  
  sl.registerFactory(() => ChatBloc(
    getMessagesUseCase: sl(),
    sendMessageUseCase: sl(),
    subscribeToMessagesUseCase: sl(),
  ));

  // Use cases
  sl.registerLazySingleton(() => LoginUseCase(sl()));
  sl.registerLazySingleton(() => SendMessageUseCase(sl()));
  sl.registerLazySingleton(() => GetMessagesUseCase(sl()));

  // Repositories
  sl.registerLazySingleton<AuthRepository>(
    () => AuthRepositoryImpl(
      remoteDataSource: sl(),
      localDataSource: sl(),
      networkInfo: sl(),
    ),
  );

  // Data sources
  sl.registerLazySingleton<AuthRemoteDataSource>(
    () => AuthRemoteDataSourceImpl(apiProvider: sl()),
  );
  
  sl.registerLazySingleton<AuthLocalDataSource>(
    () => AuthLocalDataSourceImpl(secureStorage: sl()),
  );

  // Core services
  sl.registerLazySingleton<ApiProvider>(
    () => ApiProvider(dio: sl(), secureStorage: sl()),
  );
  
  sl.registerLazySingleton<WebSocketProvider>(
    () => WebSocketProvider(secureStorage: sl()),
  );

  // External dependencies
  final sharedPreferences = await SharedPreferences.getInstance();
  sl.registerLazySingleton(() => sharedPreferences);
  
  final secureStorage = FlutterSecureStorage();
  sl.registerLazySingleton(() => secureStorage);
  
  final dio = Dio(BaseOptions(
    baseUrl: ApiConstants.baseUrl,
    connectTimeout: Duration(seconds: 30),
    receiveTimeout: Duration(seconds: 30),
  ));
  sl.registerLazySingleton(() => dio);

  // Services
  sl.registerLazySingleton(() => NotificationService());
  sl.registerLazySingleton(() => MediaService());
  sl.registerLazySingleton<NetworkInfo>(() => NetworkInfoImpl());
}
```

### Real-Time Communication Strategy

**WebSocket Connection Management:**

```dart
class WebSocketProvider {
  WebSocket? _socket;
  final SecureStorage _secureStorage;
  StreamController<Map<String, dynamic>>? _messageController;
  Timer? _heartbeatTimer;
  Timer? _reconnectTimer;
  int _reconnectAttempts = 0;
  
  // Connection states
  ConnectionState _state = ConnectionState.disconnected;
  
  Stream<Map<String, dynamic>> get messageStream => 
    _messageController!.stream;

  Future<void> connect() async {
    if (_state == ConnectionState.connected) return;
    
    _state = ConnectionState.connecting;
    
    try {
      final token = await _secureStorage.getAccessToken();
      
      _socket = await WebSocket.connect(
        '${ApiConstants.wsUrl}?token=$token',
      );
      
      _state = ConnectionState.connected;
      _reconnectAttempts = 0;
      
      // Start heartbeat
      _startHeartbeat();
      
      // Listen to messages
      _socket!.listen(
        _handleMessage,
        onError: _handleError,
        onDone: _handleDisconnect,
      );
      
    } catch (e) {
      _state = ConnectionState.disconnected;
      _scheduleReconnect();
    }
  }

  void _startHeartbeat() {
    _heartbeatTimer?.cancel();
    _heartbeatTimer = Timer.periodic(Duration(seconds: 30), (timer) {
      if (_state == ConnectionState.connected) {
        send('ping', {});
      }
    });
  }

  void _handleMessage(dynamic data) {
    final message = jsonDecode(data);
    
    // Route to appropriate handler
    switch (message['type']) {
      case 'message':
        _messageController?.add(message);
        break;
      case 'typing':
        _messageController?.add(message);
        break;
      case 'message_status':
        _messageController?.add(message);
        break;
      case 'presence':
        _messageController?.add(message);
        break;
      case 'pong':
        // Heartbeat response
        break;
    }
  }

  void send(String type, Map<String, dynamic> data) {
    if (_state != ConnectionState.connected) return;
    
    final message = jsonEncode({
      'type': type,
      'data': data,
      'timestamp': DateTime.now().toIso8601String(),
    });
    
    _socket?.add(message);
  }

  void _scheduleReconnect() {
    if (_reconnectAttempts >= 5) {
      // Max attempts reached
      _state = ConnectionState.failed;
      return;
    }
    
    _reconnectAttempts++;
    final delay = Duration(seconds: min(_reconnectAttempts * 2, 30));
    
    _reconnectTimer = Timer(delay, () {
      connect();
    });
  }

  void disconnect() {
    _heartbeatTimer?.cancel();
    _reconnectTimer?.cancel();
    _socket?.close();
    _messageController?.close();
    _state = ConnectionState.disconnected;
  }
}
```

**Local Database (Drift/SQLite):**

```dart
// For offline support and caching

@DriftDatabase(tables: [Messages, Chats, Users, Connections])
class AppDatabase extends _$AppDatabase {
  AppDatabase() : super(_openConnection());

  @override
  int get schemaVersion => 1;

  // CRUD operations for offline support
  Future<List<MessageData>> getCachedMessages(String chatId) {
    return (select(messages)
      ..where((m) => m.chatId.equals(chatId))
      ..orderBy([(m) => OrderingTerm.desc(m.createdAt)])
      ..limit(50))
      .get();
  }

  Future<void> insertMessage(MessageData message) {
    return into(messages).insert(message, mode: InsertMode.replace);
  }

  Future<void> updateMessageStatus(String messageId, int status) {
    return (update(messages)..where((m) => m.id.equals(messageId)))
      .write(MessagesCompanion(status: Value(status)));
  }
}
```

**Push Notifications:**

```dart
class NotificationService {
  final FirebaseMessaging _fcm = FirebaseMessaging.instance;
  final FlutterLocalNotificationsPlugin _localNotifications =
      FlutterLocalNotificationsPlugin();

  Future<void> initialize() async {
    // Request permissions
    await _fcm.requestPermission(
      alert: true,
      badge: true,
      sound: true,
    );

    // Get FCM token
    final token = await _fcm.getToken();
    // Send token to backend

    // Handle foreground messages
    FirebaseMessaging.onMessage.listen(_handleForegroundMessage);

    // Handle background messages
    FirebaseMessaging.onBackgroundMessage(_handleBackgroundMessage);

    // Handle notification tap
    FirebaseMessaging.onMessageOpenedApp.listen(_handleNotificationTap);

    // Initialize local notifications
    const android = AndroidInitializationSettings('@mipmap/ic_launcher');
    const ios = DarwinInitializationSettings();
    await _localNotifications.initialize(
      InitializationSettings(android: android, iOS: ios),
      onDidReceiveNotificationResponse: _handleLocalNotificationTap,
    );
  }

  void _handleForegroundMessage(RemoteMessage message) {
    // Show local notification when app is in foreground
    _showNotification(
      title: message.notification?.title ?? '',
      body: message.notification?.body ?? '',
      payload: jsonEncode(message.data),
    );
  }

  Future<void> _showNotification({
    required String title,
    required String body,
    required String payload,
  }) async {
    const androidDetails = AndroidNotificationDetails(
      'chat_channel',
      'Chat Messages',
      importance: Importance.high,
      priority: Priority.high,
    );
    
    const iosDetails = DarwinNotificationDetails();
    
    await _localNotifications.show(
      DateTime.now().millisecond,
      title,
      body,
      NotificationDetails(android: androidDetails, iOS: iosDetails),
      payload: payload,
    );
  }
}
```

---

## Go Backend Architecture

### Clean Architecture Layers

#### 1. Project Structure

```
backend/
  cmd/
    api/
      main.go              # Application entry point
  internal/
    domain/
      entity/              # Business entities
        user.go
        message.go
        chat.go
        connection.go
        group.go
        notification.go
      repository/          # Repository interfaces
        user_repository.go
        chat_repository.go
        connection_repository.go
      service/             # Business logic
        auth_service.go
        user_service.go
        chat_service.go
        connection_service.go
        notification_service.go
        realtime_service.go
    application/
      dto/                 # Data transfer objects
        request/
          auth_request.go
          message_request.go
          connection_request.go
        response/
          user_response.go
          message_response.go
          error_response.go
      usecase/             # Use case orchestration
        auth_usecase.go
        chat_usecase.go
        user_usecase.go
    infrastructure/
      persistence/
        mongodb/
          user_repository_impl.go
          chat_repository_impl.go
          connection_repository_impl.go
        redis/
          cache_repository.go
          session_repository.go
      http/
        gin/
          router.go
          middleware/
            auth_middleware.go
            cors_middleware.go
            rate_limiter.go
            logger_middleware.go
          handler/
            auth_handler.go
            user_handler.go
            chat_handler.go
            connection_handler.go
            websocket_handler.go
      websocket/
        hub.go             # WebSocket connection manager
        client.go          # Individual client connection
        message.go         # WebSocket message types
      email/
        smtp_service.go
      storage/
        s3_service.go      # For file uploads
      notification/
        fcm_service.go     # Firebase Cloud Messaging
    pkg/
      utils/
        jwt.go
        validator.go
        password.go
        uuid.go
      errors/
        errors.go          # Custom error types
      constants/
        constants.go
  config/
    config.go              # Configuration management
    config.yaml            # Config file
  migrations/              # Database migrations
  scripts/                 # Utility scripts
  tests/                   # Tests
  go.mod
  go.sum
```

#### 2. Domain Layer (Entities & Repositories)

**Entity Example:**

```go
// internal/domain/entity/message.go

package entity

import (
    "time"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type MessageType string

const (
    MessageTypeText  MessageType = "text"
    MessageTypeImage MessageType = "image"
    MessageTypeVoice MessageType = "voice"
    MessageTypeVideo MessageType = "video"
    MessageTypeFile  MessageType = "file"
    MessageTypeSystem MessageType = "system"
)

type MessageStatus string

const (
    StatusSending   MessageStatus = "sending"
    StatusSent      MessageStatus = "sent"
    StatusDelivered MessageStatus = "delivered"
    StatusSeen      MessageStatus = "seen"
)

type Message struct {
    ID          primitive.ObjectID `bson:"_id,omitempty"`
    ChatID      primitive.ObjectID `bson:"chat_id"`
    SenderID    primitive.ObjectID `bson:"sender_id"`
    Type        MessageType        `bson:"type"`
    Content     string             `bson:"content"`
    Metadata    *MessageMetadata   `bson:"metadata,omitempty"`
    ReplyToID   *primitive.ObjectID `bson:"reply_to_id,omitempty"`
    Reactions   []Reaction         `bson:"reactions"`
    Status      MessageStatus      `bson:"status"`
    DeliveredAt *time.Time         `bson:"delivered_at,omitempty"`
    SeenAt      *time.Time         `bson:"seen_at,omitempty"`
    EditedAt    *time.Time         `bson:"edited_at,omitempty"`
    DeletedAt   *time.Time         `bson:"deleted_at,omitempty"`
    CreatedAt   time.Time          `bson:"created_at"`
    UpdatedAt   time.Time          `bson:"updated_at"`
}

type MessageMetadata struct {
    MimeType    string     `bson:"mime_type,omitempty"`
    FileSize    int64      `bson:"file_size,omitempty"`
    Duration    int        `bson:"duration,omitempty"`
    Dimensions  *Dimension `bson:"dimensions,omitempty"`
    ThumbnailURL string    `bson:"thumbnail_url,omitempty"`
    Filename    string     `bson:"filename,omitempty"`
}

type Reaction struct {
    UserID    primitive.ObjectID `bson:"user_id"`
    Emoji     string             `bson:"emoji"`
    CreatedAt time.Time          `bson:"created_at"`
}

// Business logic methods
func (m *Message) CanBeEditedBy(userID primitive.ObjectID) bool {
    if m.SenderID != userID || m.DeletedAt != nil {
        return false
    }
    
    editWindow := 15 * time.Minute
    return time.Since(m.CreatedAt) < editWindow
}

func (m *Message) CanBeDeletedForEveryoneBy(userID primitive.ObjectID) bool {
    if m.SenderID != userID {
        return false
    }
    
    deleteWindow := 24 * time.Hour
    return time.Since(m.CreatedAt) < deleteWindow
}

func (m *Message) MarkAsDelivered() {
    now := time.Now()
    m.Status = StatusDelivered
    m.DeliveredAt = &now
    m.UpdatedAt = now
}

func (m *Message) MarkAsSeen() {
    now := time.Now()
    m.Status = StatusSeen
    m.SeenAt = &now
    m.UpdatedAt = now
}
```

**Repository Interface:**

```go
// internal/domain/repository/chat_repository.go

package repository

import (
    "context"
    "backend/internal/domain/entity"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type ChatRepository interface {
    // Chat operations
    CreateChat(ctx context.Context, chat *entity.Chat) error
    GetChatByID(ctx context.Context, chatID primitive.ObjectID) (*entity.Chat, error)
    GetUserChats(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*entity.Chat, error)
    UpdateChat(ctx context.Context, chat *entity.Chat) error
    DeleteChat(ctx context.Context, chatID primitive.ObjectID) error
    
    // Message operations
    CreateMessage(ctx context.Context, message *entity.Message) error
    GetMessages(ctx context.Context, chatID primitive.ObjectID, limit int, beforeID *primitive.ObjectID) ([]*entity.Message, error)
    GetMessageByID(ctx context.Context, messageID primitive.ObjectID) (*entity.Message, error)
    UpdateMessage(ctx context.Context, message *entity.Message) error
    UpdateMessageStatus(ctx context.Context, messageID primitive.ObjectID, status entity.MessageStatus) error
    DeleteMessage(ctx context.Context, messageID primitive.ObjectID, soft bool) error
    
    // Bulk operations
    MarkMessagesAsDelivered(ctx context.Context, messageIDs []primitive.ObjectID) error
    MarkMessagesAsSeen(ctx context.Context, chatID, userID primitive.ObjectID) error
    
    // Search
    SearchMessages(ctx context.Context, chatID primitive.ObjectID, query string) ([]*entity.Message, error)
}
```

#### 3. Application Layer (Use Cases & DTOs)

**DTO Example:**

```go
// internal/application/dto/request/message_request.go

package request

import (
    "backend/internal/domain/entity"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type SendMessageRequest struct {
    ChatID    string              `json:"chat_id" binding:"required"`
    Type      entity.MessageType  `json:"type" binding:"required,oneof=text image voice video file"`
    Content   string              `json:"content" binding:"required,max=5000"`
    ReplyToID *string             `json:"reply_to_id,omitempty"`
    Metadata  *MessageMetadata    `json:"metadata,omitempty"`
}

type MessageMetadata struct {
    MimeType     string     `json:"mime_type,omitempty"`
    FileSize     int64      `json:"file_size,omitempty"`
    Duration     int        `json:"duration,omitempty"`
    ThumbnailURL string     `json:"thumbnail_url,omitempty"`
    Filename     string     `json:"filename,omitempty"`
}

func (r *SendMessageRequest) Validate() error {
    if r.Type == entity.MessageTypeText && len(r.Content) == 0 {
        return errors.New("text message cannot be empty")
    }
    
    if len(r.Content) > 5000 {
        return errors.New("message content too long")
    }
    
    return nil
}

func (r *SendMessageRequest) ToEntity(senderID primitive.ObjectID) (*entity.Message, error) {
    chatID, err := primitive.ObjectIDFromHex(r.ChatID)
    if err != nil {
        return nil, err
    }
    
    message := &entity.Message{
        ChatID:    chatID,
        SenderID:  senderID,
        Type:      r.Type,
        Content:   r.Content,
        Status:    entity.StatusSent,
        Reactions: []entity.Reaction{},
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }
    
    if r.ReplyToID != nil {
        replyID, err := primitive.ObjectIDFromHex(*r.ReplyToID)
        if err == nil {
            message.ReplyToID = &replyID
        }
    }
    
    if r.Metadata != nil {
        message.Metadata = &entity.MessageMetadata{
            MimeType:     r.Metadata.MimeType,
            FileSize:     r.Metadata.FileSize,
            Duration:     r.Metadata.Duration,
            ThumbnailURL: r.Metadata.ThumbnailURL,
            Filename:     r.Metadata.Filename,
        }
    }
    
    return message, nil
}
```

**Use Case Example:**

```go
// internal/application/usecase/chat_usecase.go

package usecase

import (
    "context"
    "backend/internal/domain/entity"
    "backend/internal/domain/repository"
    "backend/internal/application/dto/request"
    "backend/internal/application/dto/response"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type ChatUseCase interface {
    SendMessage(ctx context.Context, req *request.SendMessageRequest, senderID primitive.ObjectID) (*response.MessageResponse, error)
    GetMessages(ctx context.Context, chatID string, limit int, beforeID *string, userID primitive.ObjectID) (*response.MessagesResponse, error)
    UpdateMessageStatus(ctx context.Context, messageID string, status entity.MessageStatus, userID primitive.ObjectID) error
    EditMessage(ctx context.Context, messageID, newContent string, userID primitive.ObjectID) error
    DeleteMessage(ctx context.Context, messageID string, deleteForEveryone bool, userID primitive.ObjectID) error
}

type chatUseCase struct {
    chatRepo         repository.ChatRepository
    connectionRepo   repository.ConnectionRepository
    realtimeService  service.RealtimeService
    notificationSvc  service.NotificationService
}

func NewChatUseCase(
    chatRepo repository.ChatRepository,
    connectionRepo repository.ConnectionRepository,
    realtimeService service.RealtimeService,
    notificationSvc service.NotificationService,
) ChatUseCase {
    return &chatUseCase{
        chatRepo:        chatRepo,
        connectionRepo:  connectionRepo,
        realtimeService: realtimeService,
        notificationSvc: notificationSvc,
    }
}

func (uc *chatUseCase) SendMessage(
    ctx context.Context,
    req *request.SendMessageRequest,
    senderID primitive.ObjectID,
) (*response.MessageResponse, error) {
    // Validate request
    if err := req.Validate(); err != nil {
        return nil, err
    }
    
    // Check if users are connected
    chatID, _ := primitive.ObjectIDFromHex(req.ChatID)
    chat, err := uc.chatRepo.GetChatByID(ctx, chatID)
    if err != nil {
        return nil, err
    }
    
    // Verify sender is participant
    if !chat.IsParticipant(senderID) {
        return nil, errors.New("unauthorized")
    }
    
    // Rate limiting check
    if err := uc.checkRateLimit(ctx, senderID, chatID); err != nil {
        return nil, err
    }
    
    // Convert to entity
    message, err := req.ToEntity(senderID)
    if err != nil {
        return nil, err
    }
    
    // Save to database
    if err := uc.chatRepo.CreateMessage(ctx, message); err != nil {
        return nil, err
    }
    
    // Update chat's last message
    chat.LastMessageAt = &message.CreatedAt
    chat.LastMessageID = &message.ID
    uc.chatRepo.UpdateChat(ctx, chat)
    
    // Send real-time update
    uc.realtimeService.BroadcastMessage(chat.Participants, message)
    
    // Send push notification to offline users
    for _, participantID := range chat.Participants {
        if participantID != senderID {
            if !uc.realtimeService.IsUserOnline(participantID) {
                uc.notificationSvc.SendMessageNotification(ctx, participantID, message)
            }
        }
    }
    
    return response.NewMessageResponse(message), nil
}

func (uc *chatUseCase) checkRateLimit(
    ctx context.Context,
    userID, chatID primitive.ObjectID,
) error {
    // Implement rate limiting: max 100 messages per hour per chat
    // Use Redis with key: "rate_limit:messages:{userID}:{chatID}"
    // This would interact with a cache repository
    return nil
}
```

#### 4. Infrastructure Layer

**MongoDB Repository Implementation:**

```go
// internal/infrastructure/persistence/mongodb/chat_repository_impl.go

package mongodb

import (
    "context"
    "backend/internal/domain/entity"
    "backend/internal/domain/repository"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

type chatRepository struct {
    db               *mongo.Database
    chatCollection   *mongo.Collection
    messageCollection *mongo.Collection
}

func NewChatRepository(db *mongo.Database) repository.ChatRepository {
    return &chatRepository{
        db:                db,
        chatCollection:    db.Collection("chats"),
        messageCollection: db.Collection("messages"),
    }
}

func (r *chatRepository) CreateMessage(
    ctx context.Context,
    message *entity.Message,
) error {
    message.ID = primitive.NewObjectID()
    message.CreatedAt = time.Now()
    message.UpdatedAt = time.Now()
    
    _, err := r.messageCollection.InsertOne(ctx, message)
    return err
}

func (r *chatRepository) GetMessages(
    ctx context.Context,
    chatID primitive.ObjectID,
    limit int,
    beforeID *primitive.ObjectID,
) ([]*entity.Message, error) {
    filter := bson.M{
        "chat_id": chatID,
        "deleted_at": nil,
    }
    
    if beforeID != nil {
        filter["_id"] = bson.M{"$lt": beforeID}
    }
    
    opts := options.Find().
        SetSort(bson.D{{Key: "created_at", Value: -1}}).
        SetLimit(int64(limit))
    
    cursor, err := r.messageCollection.Find(ctx, filter, opts)
    if err != nil {
        return nil, err
    }
    defer cursor.Close(ctx)
    
    var messages []*entity.Message
    if err := cursor.All(ctx, &messages); err != nil {
        return nil, err
    }
    
    return messages, nil
}

func (r *chatRepository) UpdateMessageStatus(
    ctx context.Context,
    messageID primitive.ObjectID,
    status entity.MessageStatus,
) error {
    update := bson.M{
        "$set": bson.M{
            "status":     status,
            "updated_at": time.Now(),
        },
    }
    
    if status == entity.StatusDelivered {
        update["$set"].(bson.M)["delivered_at"] = time.Now()
    } else if status == entity.StatusSeen {
        update["$set"].(bson.M)["seen_at"] = time.Now()
    }
    
    _, err := r.messageCollection.UpdateOne(
        ctx,
        bson.M{"_id": messageID},
        update,
    )
    return err
}

func (r *chatRepository) MarkMessagesAsSeen(
    ctx context.Context,
    chatID, userID primitive.ObjectID,
) error {
    filter := bson.M{
        "chat_id":   chatID,
        "sender_id": bson.M{"$ne": userID},
        "status":    bson.M{"$ne": entity.StatusSeen},
        "deleted_at": nil,
    }
    
    update := bson.M{
        "$set": bson.M{
            "status":     entity.StatusSeen,
            "seen_at":    time.Now(),
            "updated_at": time.Now(),
        },
    }
    
    _, err := r.messageCollection.UpdateMany(ctx, filter, update)
    return err
}
```

**HTTP Handler (Gin):**

```go
// internal/infrastructure/http/gin/handler/chat_handler.go

package handler

import (
    "net/http"
    "backend/internal/application/usecase"
    "backend/internal/application/dto/request"
    "backend/internal/pkg/utils"
    "github.com/gin-gonic/gin"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type ChatHandler struct {
    chatUseCase usecase.ChatUseCase
}

func NewChatHandler(chatUseCase usecase.ChatUseCase) *ChatHandler {
    return &ChatHandler{
        chatUseCase: chatUseCase,
    }
}

func (h *ChatHandler) SendMessage(c *gin.Context) {
    var req request.SendMessageRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    // Get user ID from JWT token (set by auth middleware)
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
        return
    }
    
    senderID := userID.(primitive.ObjectID)
    
    message, err := h.chatUseCase.SendMessage(c.Request.Context(), &req, senderID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, gin.H{"data": message})
}

func (h *ChatHandler) GetMessages(c *gin.Context) {
    chatID := c.Param("chat_id")
    limit := utils.ParseIntQuery(c, "limit", 50)
    beforeID := c.Query("before_id")
    
    userID := c.MustGet("user_id").(primitive.ObjectID)
    
    var beforeIDPtr *string
    if beforeID != "" {
        beforeIDPtr = &beforeID
    }
    
    messages, err := h.chatUseCase.GetMessages(
        c.Request.Context(),
        chatID,
        limit,
        beforeIDPtr,
        userID,
    )
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"data": messages})
}

func (h *ChatHandler) UpdateMessageStatus(c *gin.Context) {
    messageID := c.Param("message_id")
    
    var req struct {
        Status string `json:"status" binding:"required,oneof=delivered seen"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    userID := c.MustGet("user_id").(primitive.ObjectID)
    
    status := entity.MessageStatus(req.Status)
    
    err := h.chatUseCase.UpdateMessageStatus(
        c.Request.Context(),
        messageID,
        status,
        userID,
    )
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "status updated"})
}
```

**WebSocket Hub:**

```go
// internal/infrastructure/websocket/hub.go

package websocket

import (
    "sync"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type Hub struct {
    clients    map[primitive.ObjectID]*Client
    broadcast  chan *Message
    register   chan *Client
    unregister chan *Client
    mu         sync.RWMutex
}

func NewHub() *Hub {
    return &Hub{
        clients:    make(map[primitive.ObjectID]*Client),
        broadcast:  make(chan *Message, 256),
        register:   make(chan *Client),
        unregister: make(chan *Client),
    }
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client.UserID] = client
            h.mu.Unlock()
            
            // Notify others that user is online
            h.BroadcastPresence(client.UserID, "online")
            
        case client := <-h.unregister:
            h.mu.Lock()
            if _, ok := h.clients[client.UserID]; ok {
                delete(h.clients, client.UserID)
                close(client.send)
            }
            h.mu.Unlock()
            
            // Notify others that user is offline
            h.BroadcastPresence(client.UserID, "offline")
            
        case message := <-h.broadcast:
            h.mu.RLock()
            for _, recipientID := range message.Recipients {
                if client, ok := h.clients[recipientID]; ok {
                    select {
                    case client.send <- message:
                    default:
                        // Client's send channel is full, close it
                        close(client.send)
                        delete(h.clients, client.UserID)
                    }
                }
            }
            h.mu.RUnlock()
        }
    }
}

func (h *Hub) BroadcastMessage(recipients []primitive.ObjectID, payload interface{}) {
    message := &Message{
        Type:       "message",
        Recipients: recipients,
        Payload:    payload,
    }
    h.broadcast <- message
}

func (h *Hub) BroadcastPresence(userID primitive.ObjectID, status string) {
    // Send to all connected clients (for presence updates)
    h.mu.RLock()
    defer h.mu.RUnlock()
    
    message := &Message{
        Type: "presence",
        Payload: map[string]interface{}{
            "user_id": userID.Hex(),
            "status":  status,
        },
    }
    
    for _, client := range h.clients {
        select {
        case client.send <- message:
        default:
        }
    }
}

func (h *Hub) SendToUser(userID primitive.ObjectID, messageType string, payload interface{}) {
    h.mu.RLock()
    defer h.mu.RUnlock()
    
    if client, ok := h.clients[userID]; ok {
        message := &Message{
            Type:    messageType,
            Payload: payload,
        }
        select {
        case client.send <- message:
        default:
        }
    }
}

func (h *Hub) IsUserOnline(userID primitive.ObjectID) bool {
    h.mu.RLock()
    defer h.mu.RUnlock()
    _, ok := h.clients[userID]
    return ok
}
```

**WebSocket Client:**

```go
// internal/infrastructure/websocket/client.go

package websocket

import (
    "encoding/json"
    "time"
    "github.com/gorilla/websocket"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

const (
    writeWait      = 10 * time.Second
    pongWait       = 60 * time.Second
    pingPeriod     = (pongWait * 9) / 10
    maxMessageSize = 512 * 1024 // 512KB
)

type Client struct {
    hub    *Hub
    conn   *websocket.Conn
    send   chan *Message
    UserID primitive.ObjectID
}

func (c *Client) ReadPump() {
    defer func() {
        c.hub.unregister <- c
        c.conn.Close()
    }()
    
    c.conn.SetReadLimit(maxMessageSize)
    c.conn.SetReadDeadline(time.Now().Add(pongWait))
    c.conn.SetPongHandler(func(string) error {
        c.conn.SetReadDeadline(time.Now().Add(pongWait))
        return nil
    })
    
    for {
        _, message, err := c.conn.ReadMessage()
        if err != nil {
            break
        }
        
        // Handle incoming messages from client
        var msg map[string]interface{}
        if err := json.Unmarshal(message, &msg); err != nil {
            continue
        }
        
        // Process message type
        switch msg["type"] {
        case "ping":
            // Client heartbeat
            c.send <- &Message{Type: "pong"}
        case "typing":
            // Broadcast typing indicator
            // Extract chat_id and notify other participants
        }
    }
}

func (c *Client) WritePump() {
    ticker := time.NewTicker(pingPeriod)
    defer func() {
        ticker.Stop()
        c.conn.Close()
    }()
    
    for {
        select {
        case message, ok := <-c.send:
            c.conn.SetWriteDeadline(time.Now().Add(writeWait))
            if !ok {
                c.conn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }
            
            data, err := json.Marshal(message)
            if err != nil {
                continue
            }
            
            if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
                return
            }
            
        case <-ticker.C:
            c.conn.SetWriteDeadline(time.Now().Add(writeWait))
            if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
                return
            }
        }
    }
}
```

**Middleware:**

```go
// internal/infrastructure/http/gin/middleware/auth_middleware.go

package middleware

import (
    "net/http"
    "strings"
    "backend/internal/pkg/utils"
    "github.com/gin-gonic/gin"
)

func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
            c.Abort()
            return
        }
        
        // Extract token
        parts := strings.SplitN(authHeader, " ", 2)
        if len(parts) != 2 || parts[0] != "Bearer" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
            c.Abort()
            return
        }
        
        token := parts[1]
        
        // Verify JWT
        claims, err := utils.VerifyJWT(token, jwtSecret)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
            c.Abort()
            return
        }
        
        // Set user ID in context
        userID, err := primitive.ObjectIDFromHex(claims.UserID)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id in token"})
            c.Abort()
            return
        }
        
        c.Set("user_id", userID)
        c.Set("user_role", claims.Role)
        c.Next()
    }
}

// Rate Limiter Middleware
func RateLimiter(redis *redis.Client) gin.HandlerFunc {
    return func(c *gin.Context) {
        userID := c.GetString("user_id")
        if userID == "" {
            c.Next()
            return
        }
        
        key := fmt.Sprintf("rate_limit:%s:%s", c.Request.URL.Path, userID)
        
        // Check rate limit
        count, err := redis.Incr(c.Request.Context(), key).Result()
        if err != nil {
            c.Next()
            return
        }
        
        if count == 1 {
            redis.Expire(c.Request.Context(), key, time.Minute)
        }
        
        // Limit: 100 requests per minute
        if count > 100 {
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error": "rate limit exceeded",
            })
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

---

## Real-Time Communication Architecture

### WebSocket Message Protocol

**Message Types:**

```go
type WSMessageType string

const (
    WSMessageTypeMessage        WSMessageType = "message"
    WSMessageTypeTyping         WSMessageType = "typing"
    WSMessageTypeMessageStatus  WSMessageType = "message_status"
    WSMessageTypePresence       WSMessageType = "presence"
    WSMessageTypeReaction       WSMessageType = "reaction"
    WSMessageTypeRead           WSMessageType = "read"
    WSMessageTypePing           WSMessageType = "ping"
    WSMessageTypePong           WSMessageType = "pong"
)

type WSMessage struct {
    Type      WSMessageType   `json:"type"`
    Data      interface{}     `json:"data"`
    Timestamp time.Time       `json:"timestamp"`
}

// Specific message structures
type MessageData struct {
    MessageID string    `json:"message_id"`
    ChatID    string    `json:"chat_id"`
    SenderID  string    `json:"sender_id"`
    Type      string    `json:"type"`
    Content   string    `json:"content"`
    CreatedAt time.Time `json:"created_at"`
}

type TypingData struct {
    ChatID   string `json:"chat_id"`
    UserID   string `json:"user_id"`
    IsTyping bool   `json:"is_typing"`
}

type MessageStatusData struct {
    MessageID string `json:"message_id"`
    ChatID    string `json:"chat_id"`
    Status    string `json:"status"`
    UserID    string `json:"user_id"`
    Timestamp time.Time `json:"timestamp"`
}

type PresenceData struct {
    UserID    string `json:"user_id"`
    Status    string `json:"status"`
    LastSeen  time.Time `json:"last_seen,omitempty"`
}
```

### Redis for Presence & Caching

**Presence Management:**

```go
// Store online users in Redis
type PresenceService struct {
    redis *redis.Client
}

func (s *PresenceService) SetUserOnline(userID string) error {
    key := fmt.Sprintf("presence:%s", userID)
    return s.redis.Set(context.Background(), key, "online", 2*time.Minute).Err()
}

func (s *PresenceService) SetUserOffline(userID string) error {
    key := fmt.Sprintf("presence:%s", userID)
    return s.redis.Set(
        context.Background(),
        key,
        time.Now().Format(time.RFC3339),
        24*time.Hour,
    ).Err()
}

func (s *PresenceService) GetUserPresence(userID string) (string, error) {
    key := fmt.Sprintf("presence:%s", userID)
    val, err := s.redis.Get(context.Background(), key).Result()
    if err == redis.Nil {
        return "offline", nil
    }
    if err != nil {
        return "", err
    }
    
    if val == "online" {
        return "online", nil
    }
    
    // Parse last seen time
    return val, nil
}

// Heartbeat to keep user online
func (s *PresenceService) Heartbeat(userID string) error {
    return s.SetUserOnline(userID)
}
```

**Message Caching:**

```go
// Cache recent messages for quick retrieval
type MessageCacheService struct {
    redis *redis.Client
}

func (s *MessageCacheService) CacheMessage(chatID string, message *entity.Message) error {
    key := fmt.Sprintf("chat:messages:%s", chatID)
    
    data, err := json.Marshal(message)
    if err != nil {
        return err
    }
    
    // Store in sorted set with timestamp as score
    score := float64(message.CreatedAt.Unix())
    
    return s.redis.ZAdd(
        context.Background(),
        key,
        redis.Z{Score: score, Member: data},
    ).Err()
}

func (s *MessageCacheService) GetCachedMessages(chatID string, limit int) ([]*entity.Message, error) {
    key := fmt.Sprintf("chat:messages:%s", chatID)
    
    // Get most recent messages
    vals, err := s.redis.ZRevRange(context.Background(), key, 0, int64(limit-1)).Result()
    if err != nil {
        return nil, err
    }
    
    messages := make([]*entity.Message, 0, len(vals))
    for _, val := range vals {
        var message entity.Message
        if err := json.Unmarshal([]byte(val), &message); err != nil {
            continue
        }
        messages = append(messages, &message)
    }
    
    return messages, nil
}
```

---

## Database Schema Design (MongoDB)

### Collections

**1. Users Collection**

```javascript
{
  _id: ObjectId,
  username: String (indexed, unique),
  email: String (indexed, unique, hashed),
  password_hash: String,
  display_name: String,
  bio: String,
  profile_picture_url: String,
  location: {
    country: String,
    timezone: String
  },
  age_verified: Boolean,
  email_verified: Boolean,
  phone_verified: Boolean,
  account_status: String (enum: active, suspended, deactivated),
  profile_completion: Number,
  created_at: Date,
  updated_at: Date,
  last_active: Date,
  privacy_settings: {
    profile_visibility: String,
    online_status_visibility: String,
    last_seen_visibility: String,
    // ... other privacy settings
  },
  notification_settings: {
    push_enabled: Boolean,
    email_enabled: Boolean,
    // ... other notification settings
  }
}

// Indexes
db.users.createIndex({ username: 1 }, { unique: true });
db.users.createIndex({ email: 1 }, { unique: true });
db.users.createIndex({ "location.country": 1 });
db.users.createIndex({ last_active: -1 });
```

**2. Language Profiles Collection**

```javascript
{
  _id: ObjectId,
  user_id: ObjectId (indexed),
  language_code: String (ISO 639-1),
  category: String (enum: learning, teaching),
  proficiency: String,
  since: Date,
  certifications: [String],
  created_at: Date
}

// Indexes
db.language_profiles.createIndex({ user_id: 1, language_code: 1, category: 1 });
db.language_profiles.createIndex({ language_code: 1, category: 1 });
```

**3. Connections Collection**

```javascript
{
  _id: ObjectId,
  user_1_id: ObjectId,
  user_2_id: ObjectId,
  language_focus: String,
  connected_at: Date,
  total_messages: Number,
  last_message_at: Date,
  connection_strength: Number,
  is_favorite: Boolean,
  notes: String,
  created_at: Date,
  updated_at: Date
}

// Indexes
db.connections.createIndex({ user_1_id: 1, user_2_id: 1 }, { unique: true });
db.connections.createIndex({ user_1_id: 1, last_message_at: -1 });
db.connections.createIndex({ user_2_id: 1, last_message_at: -1 });
```

**4. Connection Requests Collection**

```javascript
{
  _id: ObjectId,
  sender_id: ObjectId (indexed),
  receiver_id: ObjectId (indexed),
  message: String,
  language_focus: String,
  suggested_time: Date,
  status: String (enum: pending, accepted, declined, expired, cancelled),
  created_at: Date,
  responded_at: Date,
  expires_at: Date
}

// Indexes
db.connection_requests.createIndex({ receiver_id: 1, status: 1 });
db.connection_requests.createIndex({ sender_id: 1, status: 1 });
db.connection_requests.createIndex({ expires_at: 1 }); // For TTL
```

**5. Chats Collection**

```javascript
{
  _id: ObjectId,
  type: String (enum: one_on_one, group),
  participants: [ObjectId] (indexed),
  connection_id: ObjectId, // For one-on-one chats
  last_message_id: ObjectId,
  last_message_at: Date,
  created_at: Date,
  updated_at: Date
}

// Indexes
db.chats.createIndex({ participants: 1, last_message_at: -1 });
db.chats.createIndex({ type: 1 });
```

**6. Messages Collection**

```javascript
{
  _id: ObjectId,
  chat_id: ObjectId (indexed),
  sender_id: ObjectId (indexed),
  type: String (enum: text, image, voice, video, file, system),
  content: String,
  metadata: {
    mime_type: String,
    file_size: Number,
    duration: Number,
    dimensions: { width: Number, height: Number },
    thumbnail_url: String,
    filename: String
  },
  reply_to_id: ObjectId,
  reactions: [{
    user_id: ObjectId,
    emoji: String,
    created_at: Date
  }],
  status: String (enum: sending, sent, delivered, seen),
  delivered_at: Date,
  seen_at: Date,
  edited_at: Date,
  deleted_at: Date,
  created_at: Date,
  updated_at: Date
}

// Indexes
db.messages.createIndex({ chat_id: 1, created_at: -1 });
db.messages.createIndex({ sender_id: 1 });
db.messages.createIndex({ chat_id: 1, status: 1 }); // For unread counts
db.messages.createIndex({ content: "text" }); // Full-text search
```

**7. Groups Collection**

```javascript
{
  _id: ObjectId,
  name: String,
  description: String,
  profile_picture_url: String,
  language_focus: String,
  category: String,
  created_by: ObjectId,
  member_count: Number,
  max_members: Number,
  is_public: Boolean,
  settings: {
    allow_member_invites: Boolean,
    only_admins_can_post: Boolean,
    message_approval_required: Boolean,
    allow_polls: Boolean,
    allow_file_sharing: Boolean
  },
  created_at: Date,
  updated_at: Date
}

// Indexes
db.groups.createIndex({ language_focus: 1, is_public: 1 });
db.groups.createIndex({ created_by: 1 });
```

**8. Group Members Collection**

```javascript
{
  _id: ObjectId,
  group_id: ObjectId (indexed),
  user_id: ObjectId (indexed),
  role: String (enum: creator, admin, moderator, member),
  joined_at: Date,
  last_read_message_id: ObjectId,
  notification_preference: String,
  nickname: String
}

// Indexes
db.group_members.createIndex({ group_id: 1, user_id: 1 }, { unique: true });
db.group_members.createIndex({ user_id: 1, role: 1 });
```

**9. Notifications Collection**

```javascript
{
  _id: ObjectId,
  user_id: ObjectId (indexed),
  type: String,
  title: String,
  body: String,
  icon_url: String,
  deeplink: String,
  data: Object,
  priority: String,
  read: Boolean,
  created_at: Date,
  expires_at: Date
}

// Indexes
db.notifications.createIndex({ user_id: 1, created_