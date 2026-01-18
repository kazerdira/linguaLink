# LinguaLink - Comprehensive Testing Roadmap

**Version:** 1.0  
**Last Updated:** January 7, 2026  
**Status:** 🔴 Testing Phase - Not Started

---

## 🎯 Testing Philosophy

### Principles
1. **Test First, Then Build** - No new features without tests
2. **Fast Feedback** - Unit tests run in seconds
3. **Realistic Integration** - Use real dependencies where possible
4. **Maintainable** - Tests are documentation
5. **Deterministic** - No flaky tests allowed

### Coverage Goals
- **Unit Tests:** 85%+ coverage
- **Integration Tests:** All critical user journeys
- **E2E Tests:** 5-10 key scenarios
- **Performance Tests:** Response time benchmarks

---

## 📋 Phase 1: Backend Testing Foundation (Week 1)

### Day 1: Environment Setup & Fix Critical Issue

#### Morning: Fix Failing Test ⚠️
```go
// File: backend/internal/infrastructure/websocket/hub_test.go
// Issue: TestHub_SendToUser_Local expects "message" but gets "presence"

Task 1.1: Investigate Hub Registration
- [ ] Review Hub.Register() method
- [ ] Check if presence messages are sent automatically
- [ ] Determine if test expectation is wrong or implementation is wrong

Task 1.2: Fix the Test or Code
Option A: Update test to expect presence first, then message
Option B: Modify Hub to not send presence on registration (if incorrect)

Expected Resolution: 2-3 hours
```

**Deliverable:** All existing tests passing ✅

#### Afternoon: Test Infrastructure Setup
```bash
Task 1.3: Create Test Utilities
```

**File:** `backend/tests/helpers/test_helpers.go`
```go
package helpers

import (
    "context"
    "testing"
    "time"
    
    "github.com/alicebob/miniredis/v2"
    "github.com/lingualink/backend/config"
    "github.com/lingualink/backend/internal/infrastructure/persistence/mongodb"
    "github.com/lingualink/backend/internal/infrastructure/persistence/redis"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

// TestConfig returns a test configuration
func TestConfig() *config.Config {
    return &config.Config{
        Environment: "test",
        MongoDB: config.MongoDBConfig{
            URI:      "mongodb://localhost:27017",
            Database: "lingualink_test",
        },
        JWT: config.JWTConfig{
            AccessSecret:  "test-access-secret",
            RefreshSecret: "test-refresh-secret",
            AccessExpiry:  15 * time.Minute,
            RefreshExpiry: 24 * time.Hour,
        },
    }
}

// SetupTestMongoDB creates a test MongoDB client
func SetupTestMongoDB(t *testing.T) (*mongo.Client, func()) {
    ctx := context.Background()
    client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
    if err != nil {
        t.Skipf("MongoDB not available: %v", err)
    }
    
    // Create cleanup function
    cleanup := func() {
        dbName := "lingualink_test"
        _ = client.Database(dbName).Drop(ctx)
        _ = client.Disconnect(ctx)
    }
    
    return client, cleanup
}

// SetupTestRedis creates a miniredis instance for testing
func SetupTestRedis(t *testing.T) (*redis.Client, func()) {
    mr, err := miniredis.Run()
    if err != nil {
        t.Fatalf("Failed to start miniredis: %v", err)
    }
    
    client, err := redis.NewClient(mr.Addr())
    if err != nil {
        t.Fatalf("Failed to create redis client: %v", err)
    }
    
    cleanup := func() {
        client.Close()
        mr.Close()
    }
    
    return client, cleanup
}
```

**File:** `backend/tests/fixtures/test_data.go`
```go
package fixtures

import (
    "time"
    
    "github.com/lingualink/backend/internal/domain/entity"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "golang.org/x/crypto/bcrypt"
)

// CreateTestUser creates a user for testing
func CreateTestUser(username, email, password string) *entity.User {
    hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    
    user := entity.NewUser(username, email, string(hash))
    user.DisplayName = username
    user.EmailVerified = true
    user.ProfileCompletion = 50
    
    return user
}

// CreateTestUsers creates multiple test users
func CreateTestUsers(count int) []*entity.User {
    users := make([]*entity.User, count)
    for i := 0; i < count; i++ {
        users[i] = CreateTestUser(
            fmt.Sprintf("user%d", i+1),
            fmt.Sprintf("user%d@example.com", i+1),
            "Password123!",
        )
    }
    return users
}

// CreateTestConnection creates a connection between two users
func CreateTestConnection(user1ID, user2ID primitive.ObjectID) *entity.Connection {
    conn := &entity.Connection{
        ID:                 primitive.NewObjectID(),
        User1ID:            user1ID,
        User2ID:            user2ID,
        LanguageFocus:      "en",
        ChatID:             primitive.NewObjectID(),
        ConnectedAt:        time.Now(),
        ConnectionStrength: 50,
        CreatedAt:          time.Now(),
        UpdatedAt:          time.Now(),
    }
    return conn
}

// CreateTestMessage creates a test message
func CreateTestMessage(chatID, senderID primitive.ObjectID, content string) *entity.Message {
    return entity.NewMessage(chatID, senderID, entity.MessageTypeText, content)
}
```

**Checklist:**
- [ ] Create `tests/helpers/test_helpers.go`
- [ ] Create `tests/fixtures/test_data.go`
- [ ] Create `tests/integration/` directory
- [ ] Update `.gitignore` to exclude test databases
- [ ] Create `Makefile` with test commands

**Makefile:**
```makefile
.PHONY: test test-unit test-integration test-coverage

test:
	go test -v ./...

test-unit:
	go test -v -short ./...

test-integration:
	go test -v -run Integration ./tests/integration/...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-watch:
	watchexec -e go -r -- go test -v ./...
```

---

### Day 2-3: Repository Layer Testing

#### Priority 1: Auth Repository Tests (4 hours)

**File:** `backend/internal/infrastructure/persistence/mongodb/auth_repository_test.go`

```go
package mongodb

import (
    "context"
    "testing"
    "time"
    
    "github.com/lingualink/backend/internal/domain/entity"
    "github.com/lingualink/backend/tests/helpers"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

func TestAuthRepository_CreateRefreshToken(t *testing.T) {
    client, cleanup := helpers.SetupTestMongoDB(t)
    defer cleanup()
    
    db := client.Database("lingualink_test")
    repo := NewAuthRepository(db)
    
    userID := primitive.NewObjectID()
    token := entity.NewRefreshToken(
        userID,
        "hashed-token",
        "device-123",
        "iPhone 14",
        "ios",
        "192.168.1.1",
        "Mozilla/5.0...",
        24*time.Hour,
    )
    
    err := repo.CreateRefreshToken(context.Background(), token)
    require.NoError(t, err)
    assert.NotEmpty(t, token.ID)
    
    // Verify it was saved
    retrieved, err := repo.GetRefreshToken(context.Background(), "hashed-token")
    require.NoError(t, err)
    assert.Equal(t, userID, retrieved.UserID)
    assert.Equal(t, "device-123", retrieved.DeviceID)
}

func TestAuthRepository_GetUserTokens(t *testing.T) {
    client, cleanup := helpers.SetupTestMongoDB(t)
    defer cleanup()
    
    db := client.Database("lingualink_test")
    repo := NewAuthRepository(db)
    ctx := context.Background()
    
    userID := primitive.NewObjectID()
    
    // Create multiple tokens for same user
    for i := 0; i < 3; i++ {
        token := entity.NewRefreshToken(
            userID,
            fmt.Sprintf("token-%d", i),
            fmt.Sprintf("device-%d", i),
            "Device",
            "web",
            "192.168.1.1",
            "Mozilla",
            24*time.Hour,
        )
        require.NoError(t, repo.CreateRefreshToken(ctx, token))
    }
    
    // Get all tokens for user
    tokens, err := repo.GetUserTokens(ctx, userID)
    require.NoError(t, err)
    assert.Len(t, tokens, 3)
}

func TestAuthRepository_RevokeToken(t *testing.T) {
    // Test token revocation
    // ... implementation
}

func TestAuthRepository_DeleteExpiredTokens(t *testing.T) {
    // Test cleanup of expired tokens
    // ... implementation
}

// Add 10+ more test cases covering:
// - Email verification CRUD
// - Password reset CRUD
// - Login attempts tracking
// - Token rotation
// - Concurrent token creation (race conditions)
```

**Test Cases Required:**
- [ ] CreateRefreshToken - Success
- [ ] CreateRefreshToken - Duplicate device ID (should update)
- [ ] GetRefreshToken - Exists
- [ ] GetRefreshToken - Not found
- [ ] GetUserTokens - Multiple tokens
- [ ] GetUserTokens - No tokens
- [ ] RevokeToken - Success
- [ ] RevokeAllUserTokens - Success
- [ ] DeleteExpiredTokens - Cleanup works
- [ ] CreateEmailVerification - Success
- [ ] VerifyEmailCode - Correct code
- [ ] VerifyEmailCode - Incorrect code
- [ ] VerifyEmailCode - Expired code
- [ ] VerifyEmailCode - Max attempts exceeded

**Estimated Time:** 4 hours

---

#### Priority 2: User Repository Tests (4 hours)

**File:** `backend/internal/infrastructure/persistence/mongodb/user_repository_test.go`

**Test Cases Required:**
- [ ] Create - Success
- [ ] Create - Duplicate email (should error)
- [ ] Create - Duplicate username (should error)
- [ ] GetByID - Exists
- [ ] GetByID - Not found
- [ ] GetByEmail - Case insensitive
- [ ] GetByUsername - Case insensitive
- [ ] GetByIDs - Batch retrieval
- [ ] Update - Full user update
- [ ] UpdateLastActive - Timestamp update
- [ ] UpdatePrivacySettings - Partial update
- [ ] UpdateAccountStatus - Status change
- [ ] VerifyEmail - Sets flag
- [ ] Delete - Hard delete
- [ ] SoftDelete - Sets deleted_at
- [ ] ExistsByEmail - True/False cases
- [ ] ExistsByUsername - True/False cases
- [ ] Search - Text search works
- [ ] Search - Pagination works

**Estimated Time:** 4 hours

---

#### Priority 3: Connection Repository Tests (3 hours)

**File:** `backend/internal/infrastructure/persistence/mongodb/connection_repository_test.go`

**Test Cases Required:**
- [ ] CreateConnectionRequest - Success
- [ ] GetConnectionRequest - By ID
- [ ] GetPendingRequests - For receiver
- [ ] GetSentRequests - For sender
- [ ] UpdateRequestStatus - Accept
- [ ] UpdateRequestStatus - Decline
- [ ] CreateConnection - From accepted request
- [ ] GetConnection - By ID
- [ ] GetUserConnections - All connections
- [ ] GetConnection - Between two users
- [ ] UpdateConnectionStrength - Increment/decrement
- [ ] DeleteConnection - Soft delete
- [ ] BlockUser - Creates block record
- [ ] UnblockUser - Removes block
- [ ] IsBlocked - Check block status

**Estimated Time:** 3 hours

---

#### Priority 4: Chat Repository Tests (4 hours)

**Test Cases Required:**
- [ ] CreateChat - One-on-one
- [ ] CreateChat - Group
- [ ] GetChat - By ID
- [ ] GetUserChats - All user's chats
- [ ] CreateMessage - Text message
- [ ] CreateMessage - With reply
- [ ] GetMessages - Pagination
- [ ] UpdateMessageStatus - Delivered
- [ ] UpdateMessageStatus - Seen
- [ ] AddReaction - New reaction
- [ ] RemoveReaction - Existing reaction
- [ ] EditMessage - Update content
- [ ] DeleteMessage - Soft delete
- [ ] GetChatMember - Member settings
- [ ] UpdateUnreadCount - Increment/reset
- [ ] UpdateLastRead - Update pointer

**Estimated Time:** 4 hours

---

### Day 4-5: Use Case Testing

#### Auth Use Case Tests (6 hours)

**File:** `backend/internal/application/usecase/auth_usecase_test.go`

```go
package usecase

import (
    "context"
    "testing"
    
    "github.com/lingualink/backend/internal/domain/entity"
    "github.com/lingualink/backend/internal/mocks"
    "github.com/lingualink/backend/internal/pkg/utils"
    "github.com/stretchr/testify/assert"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "go.uber.org/mock/gomock"
)

func TestAuthUseCase_Register(t *testing.T) {
    t.Run("Success", func(t *testing.T) {
        ctrl := gomock.NewController(t)
        defer ctrl.Finish()
        
        mockUserRepo := mocks.NewMockUserRepository(ctrl)
        mockAuthRepo := mocks.NewMockAuthRepository(ctrl)
        jwtManager := utils.NewJWTManager("secret", "refresh", 15*time.Minute, 24*time.Hour)
        
        useCase := NewAuthUseCase(mockUserRepo, mockAuthRepo, jwtManager)
        
        input := RegisterInput{
            Username: "testuser",
            Email:    "test@example.com",
            Password: "Password123!",
        }
        
        // Setup expectations
        mockUserRepo.EXPECT().
            ExistsByEmail(gomock.Any(), input.Email).
            Return(false, nil)
        
        mockUserRepo.EXPECT().
            ExistsByUsername(gomock.Any(), input.Username).
            Return(false, nil)
        
        mockUserRepo.EXPECT().
            Create(gomock.Any(), gomock.Any()).
            DoAndReturn(func(ctx context.Context, user *entity.User) error {
                user.ID = primitive.NewObjectID()
                return nil
            })
        
        mockAuthRepo.EXPECT().
            CreateEmailVerification(gomock.Any(), gomock.Any()).
            Return(nil)
        
        // Execute
        output, err := useCase.Register(context.Background(), input)
        
        // Assert
        assert.NoError(t, err)
        assert.NotEmpty(t, output.UserID)
    })
    
    t.Run("Email Already Exists", func(t *testing.T) {
        // ... test duplicate email
    })
    
    t.Run("Username Already Exists", func(t *testing.T) {
        // ... test duplicate username
    })
    
    t.Run("Weak Password", func(t *testing.T) {
        // ... test password validation
    })
}

func TestAuthUseCase_Login(t *testing.T) {
    t.Run("Success", func(t *testing.T) {
        // ... test successful login
    })
    
    t.Run("Wrong Password", func(t *testing.T) {
        // ... test authentication failure
    })
    
    t.Run("Email Not Found", func(t *testing.T) {
        // ... test user not found
    })
    
    t.Run("Email Not Verified", func(t *testing.T) {
        // ... test unverified email
    })
    
    t.Run("Account Suspended", func(t *testing.T) {
        // ... test suspended account
    })
}

func TestAuthUseCase_RefreshToken(t *testing.T) {
    // Test token refresh logic
}

func TestAuthUseCase_Logout(t *testing.T) {
    // Test logout (single device and all devices)
}

// 20+ more test cases...
```

**Test Cases Required:**
- [ ] Register - Success
- [ ] Register - Duplicate email
- [ ] Register - Duplicate username
- [ ] Register - Weak password
- [ ] Register - Invalid email format
- [ ] Login - Success
- [ ] Login - Wrong password
- [ ] Login - Email not found
- [ ] Login - Unverified email
- [ ] Login - Suspended account
- [ ] Login - Too many attempts (rate limit)
- [ ] RefreshToken - Valid token
- [ ] RefreshToken - Expired token
- [ ] RefreshToken - Revoked token
- [ ] RefreshToken - Max devices exceeded
- [ ] Logout - Single device
- [ ] Logout - All devices
- [ ] VerifyEmail - Correct code
- [ ] VerifyEmail - Wrong code
- [ ] VerifyEmail - Expired code
- [ ] ResendVerification - Success
- [ ] ResendVerification - Too soon
- [ ] ForgotPassword - Success
- [ ] ResetPassword - Valid token
- [ ] ResetPassword - Expired token
- [ ] ChangePassword - Success
- [ ] ChangePassword - Wrong old password

**Estimated Time:** 6 hours

---

#### User Use Case Tests (3 hours)

**Test Cases:**
- Profile retrieval
- Profile updates
- Privacy settings
- Profile picture upload (mock)
- Search users
- Get recommendations

**Estimated Time:** 3 hours

---

#### Connection Use Case Tests (4 hours)

**Test Cases:**
- Send connection request
- Accept request
- Decline request
- Cancel request
- Get pending requests
- Block user
- Unblock user
- Get connections
- Connection strength updates

**Estimated Time:** 4 hours

---

#### Chat Use Case Tests (4 hours)

**Test Cases:**
- Get user chats
- Get chat details
- Send message
- Edit message
- Delete message
- Add reaction
- Mark as read
- Search messages

**Estimated Time:** 4 hours

---

## 📋 Phase 2: Backend Integration Testing (Week 2)

### Integration Test Patterns

**File:** `backend/tests/integration/auth_flow_test.go`

```go
// +build integration

package integration

import (
    "context"
    "testing"
    
    "github.com/lingualink/backend/tests/helpers"
)

func TestRegistrationFlow(t *testing.T) {
    // Setup real MongoDB and Redis
    mongoClient, mongoCleanup := helpers.SetupTestMongoDB(t)
    defer mongoCleanup()
    
    redisClient, redisCleanup := helpers.SetupTestRedis(t)
    defer redisCleanup()
    
    // Initialize all layers (repositories, use cases, handlers)
    // ... 
    
    // Test complete registration flow
    t.Run("Register -> Verify -> Login", func(t *testing.T) {
        // Step 1: Register
        // Step 2: Get verification code from DB
        // Step 3: Verify email
        // Step 4: Login
        // Step 5: Access protected endpoint
    })
}
```

**Integration Tests Required:**
- [ ] Full registration flow
- [ ] Login and JWT validation
- [ ] Connection request flow
- [ ] Send and receive message
- [ ] WebSocket connection and messaging
- [ ] Rate limiting enforcement
- [ ] Session management

**Estimated Time:** 12 hours

---

## 📋 Phase 3: Frontend Testing (Week 3-4)

### BLoC Testing

**File:** `frontend/test/presentation/bloc/auth/auth_bloc_test.dart`

```dart
import 'package:bloc_test/bloc_test.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:lingualink/presentation/bloc/auth/auth_bloc.dart';

class MockAuthRepository extends Mock implements IAuthRepository {}

void main() {
  late MockAuthRepository mockAuthRepository;
  late AuthBloc authBloc;
  
  setUp(() {
    mockAuthRepository = MockAuthRepository();
    authBloc = AuthBloc(authRepository: mockAuthRepository);
  });
  
  tearDown(() {
    authBloc.close();
  });
  
  group('AuthBloc', () {
    blocTest<AuthBloc, AuthState>(
      'emits [AuthLoading, AuthAuthenticated] when login succeeds',
      build: () {
        when(() => mockAuthRepository.login(any(), any()))
            .thenAnswer((_) async => Right(mockUser));
        return authBloc;
      },
      act: (bloc) => bloc.add(LoginRequested(
        email: 'test@example.com',
        password: 'password',
      )),
      expect: () => [
        AuthLoading(),
        AuthAuthenticated(user: mockUser),
      ],
    );
    
    blocTest<AuthBloc, AuthState>(
      'emits [AuthLoading, AuthError] when login fails',
      build: () {
        when(() => mockAuthRepository.login(any(), any()))
            .thenAnswer((_) async => Left(AuthFailure('Invalid credentials')));
        return authBloc;
      },
      act: (bloc) => bloc.add(LoginRequested(
        email: 'test@example.com',
        password: 'wrong',
      )),
      expect: () => [
        AuthLoading(),
        AuthError(message: 'Invalid credentials'),
      ],
    );
  });
}
```

**Frontend Test Checklist:**

### BLoC Tests (16 hours)
- [ ] Auth BLoC - 15 test cases (4h)
- [ ] Chat BLoC - 20 test cases (5h)
- [ ] Connection BLoC - 15 test cases (4h)
- [ ] Profile BLoC - 10 test cases (3h)

### Widget Tests (20 hours)
- [ ] Login Screen - 8 cases (3h)
- [ ] Signup Screen - 10 cases (3h)
- [ ] Chat Screen - 15 cases (5h)
- [ ] Profile Screen - 12 cases (4h)
- [ ] Home Screen - 10 cases (3h)
- [ ] Common widgets - 5 cases (2h)

### Integration Tests (8 hours)
- [ ] Login to chat flow (4h)
- [ ] Send message flow (2h)
- [ ] Connection request flow (2h)

---

## 🎯 Success Criteria

### Week 1 Completion
- ✅ All existing tests passing
- ✅ Repository layer 80%+ coverage
- ✅ Use case layer 85%+ coverage
- ✅ Test infrastructure complete
- ✅ Coverage reporting setup

### Week 2 Completion
- ✅ Handler tests complete
- ✅ Middleware tests complete
- ✅ 5 integration test flows
- ✅ WebSocket testing complete
- ✅ CI/CD pipeline with tests

### Week 3-4 Completion
- ✅ All BLoCs tested
- ✅ Key widgets tested
- ✅ Repository mocks complete
- ✅ 2 E2E flows tested
- ✅ Golden tests for 3 screens

---

## 📊 Coverage Tracking

### Current Status
```
Backend:
  Overall:      ~5%   🔴
  Repositories: 0%    🔴
  Use Cases:    0%    🔴
  Handlers:     ~15%  🔴
  Integration:  0%    🔴

Frontend:
  BLoCs:        0%    🔴
  Widgets:      0%    🔴
  Repositories: 0%    🔴
  Integration:  0%    🔴
```

### Target Status (After 4 weeks)
```
Backend:
  Overall:      85%+  ✅
  Repositories: 90%+  ✅
  Use Cases:    90%+  ✅
  Handlers:     80%+  ✅
  Integration:  Key flows ✅

Frontend:
  BLoCs:        90%+  ✅
  Widgets:      70%+  ✅
  Repositories: 85%+  ✅
  Integration:  2 flows ✅
```

---

## 🚀 Quick Start Commands

```bash
# Backend Testing
cd backend

# Run all tests
make test

# Run with coverage
make test-coverage

# Run only fast unit tests
make test-unit

# Run integration tests
make test-integration

# Watch mode (requires watchexec)
make test-watch

# Frontend Testing
cd frontend

# Run all tests
flutter test

# Run with coverage
flutter test --coverage

# Run specific test file
flutter test test/presentation/bloc/auth/auth_bloc_test.dart

# Run integration tests
flutter test integration_test/

# Generate coverage report
genhtml coverage/lcov.info -o coverage/html
```

---

## 📚 Testing Resources

### Backend
- [Go Testing Best Practices](https://github.com/golang/go/wiki/TestComments)
- [Table-Driven Tests](https://github.com/golang/go/wiki/TableDrivenTests)
- [Testify Documentation](https://github.com/stretchr/testify)
- [gomock Guide](https://github.com/golang/mock)

### Frontend
- [Flutter Testing Guide](https://docs.flutter.dev/testing)
- [bloc_test Package](https://pub.dev/packages/bloc_test)
- [mocktail Documentation](https://pub.dev/packages/mocktail)
- [Golden Toolkit](https://pub.dev/packages/golden_toolkit)

---

**Next Step:** Review this roadmap and confirm you want to start with Phase 1, Day 1! 🚀
