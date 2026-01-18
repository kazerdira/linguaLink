# LinguaLink - Testing Patterns & Examples

This document provides copy-paste ready testing patterns for the LinguaLink project.

---

## 🎯 Table of Contents

1. [Backend Testing Patterns](#backend-testing-patterns)
   - [Repository Tests](#repository-tests)
   - [Use Case Tests](#use-case-tests)
   - [Handler Tests](#handler-tests)
   - [Integration Tests](#integration-tests)
2. [Frontend Testing Patterns](#frontend-testing-patterns)
   - [BLoC Tests](#bloc-tests)
   - [Widget Tests](#widget-tests)
   - [Repository Tests](#frontend-repository-tests)
3. [Common Testing Utilities](#common-testing-utilities)

---

## Backend Testing Patterns

### Repository Tests

#### Pattern 1: Basic CRUD Operations

```go
package mongodb

import (
    "context"
    "testing"
    
    "github.com/lingualink/backend/tests/fixtures"
    "github.com/lingualink/backend/tests/helpers"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestUserRepository_Create(t *testing.T) {
    // Arrange
    client, cleanup := helpers.SetupTestMongoDB(t)
    defer cleanup()
    
    db := client.Database("lingualink_test")
    repo := NewUserRepository(db)
    ctx := context.Background()
    
    user := fixtures.CreateTestUser("testuser", "test@example.com", "Password123!")
    
    // Act
    err := repo.Create(ctx, user)
    
    // Assert
    require.NoError(t, err)
    assert.NotEmpty(t, user.ID)
    
    // Verify in database
    retrieved, err := repo.GetByID(ctx, user.ID)
    require.NoError(t, err)
    assert.Equal(t, user.Email, retrieved.Email)
    assert.Equal(t, user.Username, retrieved.Username)
}
```

#### Pattern 2: Error Cases

```go
func TestUserRepository_Create_DuplicateEmail(t *testing.T) {
    client, cleanup := helpers.SetupTestMongoDB(t)
    defer cleanup()
    
    db := client.Database("lingualink_test")
    repo := NewUserRepository(db)
    ctx := context.Background()
    
    // Create first user
    user1 := fixtures.CreateTestUser("user1", "test@example.com", "Password123!")
    require.NoError(t, repo.Create(ctx, user1))
    
    // Try to create second user with same email
    user2 := fixtures.CreateTestUser("user2", "test@example.com", "Password123!")
    err := repo.Create(ctx, user2)
    
    // Should get duplicate key error
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "duplicate")
}
```

#### Pattern 3: Table-Driven Tests

```go
func TestUserRepository_GetByEmail(t *testing.T) {
    client, cleanup := helpers.SetupTestMongoDB(t)
    defer cleanup()
    
    db := client.Database("lingualink_test")
    repo := NewUserRepository(db)
    ctx := context.Background()
    
    // Setup test user
    user := fixtures.CreateTestUser("testuser", "Test@Example.com", "Password123!")
    require.NoError(t, repo.Create(ctx, user))
    
    tests := []struct {
        name    string
        email   string
        wantErr bool
    }{
        {
            name:    "exact match",
            email:   "Test@Example.com",
            wantErr: false,
        },
        {
            name:    "lowercase",
            email:   "test@example.com",
            wantErr: false,
        },
        {
            name:    "uppercase",
            email:   "TEST@EXAMPLE.COM",
            wantErr: false,
        },
        {
            name:    "not found",
            email:   "notfound@example.com",
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := repo.GetByEmail(ctx, tt.email)
            
            if tt.wantErr {
                assert.Error(t, err)
                assert.Nil(t, result)
            } else {
                require.NoError(t, err)
                assert.Equal(t, user.ID, result.ID)
            }
        })
    }
}
```

---

### Use Case Tests

#### Pattern 1: Success Case with Mocks

```go
package usecase

import (
    "context"
    "testing"
    "time"
    
    "github.com/lingualink/backend/internal/domain/entity"
    "github.com/lingualink/backend/internal/mocks"
    "github.com/lingualink/backend/internal/pkg/utils"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "go.uber.org/mock/gomock"
)

func TestAuthUseCase_Register_Success(t *testing.T) {
    // Setup
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()
    
    mockUserRepo := mocks.NewMockUserRepository(ctrl)
    mockAuthRepo := mocks.NewMockAuthRepository(ctrl)
    jwtManager := utils.NewJWTManager(
        "test-secret",
        "test-refresh",
        15*time.Minute,
        24*time.Hour,
    )
    
    uc := NewAuthUseCase(mockUserRepo, mockAuthRepo, jwtManager, AuthConfig{
        RefreshExpiry: 24 * time.Hour,
    })
    
    input := RegisterInput{
        Username: "testuser",
        Email:    "test@example.com",
        Password: "Password123!",
    }
    
    // Expectations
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
    ctx := context.Background()
    output, err := uc.Register(ctx, input)
    
    // Assert
    require.NoError(t, err)
    assert.NotEmpty(t, output.UserID)
}
```

#### Pattern 2: Error Case Testing

```go
func TestAuthUseCase_Register_DuplicateEmail(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()
    
    mockUserRepo := mocks.NewMockUserRepository(ctrl)
    mockAuthRepo := mocks.NewMockAuthRepository(ctrl)
    jwtManager := utils.NewJWTManager("secret", "refresh", 15*time.Minute, 24*time.Hour)
    
    uc := NewAuthUseCase(mockUserRepo, mockAuthRepo, jwtManager, AuthConfig{})
    
    input := RegisterInput{
        Username: "testuser",
        Email:    "existing@example.com",
        Password: "Password123!",
    }
    
    // Email already exists
    mockUserRepo.EXPECT().
        ExistsByEmail(gomock.Any(), input.Email).
        Return(true, nil)
    
    // Execute
    _, err := uc.Register(context.Background(), input)
    
    // Assert
    require.Error(t, err)
    assert.Contains(t, err.Error(), "email already exists")
}
```

#### Pattern 3: Testing with Context Timeout

```go
func TestAuthUseCase_Login_ContextTimeout(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()
    
    mockUserRepo := mocks.NewMockUserRepository(ctrl)
    mockAuthRepo := mocks.NewMockAuthRepository(ctrl)
    jwtManager := utils.NewJWTManager("secret", "refresh", 15*time.Minute, 24*time.Hour)
    
    uc := NewAuthUseCase(mockUserRepo, mockAuthRepo, jwtManager, AuthConfig{})
    
    // Create context with very short timeout
    ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
    defer cancel()
    
    time.Sleep(10 * time.Millisecond) // Ensure timeout occurs
    
    input := LoginInput{
        Email:    "test@example.com",
        Password: "Password123!",
    }
    
    // Execute
    _, err := uc.Login(ctx, input)
    
    // Assert
    require.Error(t, err)
    assert.Equal(t, context.DeadlineExceeded, err)
}
```

---

### Handler Tests

#### Pattern 1: Success Response

```go
package handler

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    
    "github.com/gin-gonic/gin"
    "github.com/lingualink/backend/internal/application/usecase"
    "github.com/lingualink/backend/internal/mocks"
    "github.com/stretchr/testify/assert"
    "go.uber.org/mock/gomock"
)

func TestRegisterHandler_Success(t *testing.T) {
    // Setup
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()
    
    gin.SetMode(gin.TestMode)
    
    w := httptest.NewRecorder()
    c, _ := gin.CreateTestContext(w)
    
    // Create request
    reqBody := RegisterRequest{
        Username: "testuser",
        Email:    "test@example.com",
        Password: "Password123!",
    }
    jsonBytes, _ := json.Marshal(reqBody)
    c.Request = httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(jsonBytes))
    c.Request.Header.Set("Content-Type", "application/json")
    
    // Setup services
    services := &Services{
        AuthUseCase: mockAuthUseCase,
    }
    
    mockAuthUseCase := mocks.NewMockAuthUseCase(ctrl)
    mockAuthUseCase.EXPECT().
        Register(gomock.Any(), gomock.Any()).
        Return(&usecase.RegisterOutput{
            UserID: "507f1f77bcf86cd799439011",
        }, nil)
    
    // Execute
    RegisterHandler(services)(c)
    
    // Assert
    assert.Equal(t, http.StatusCreated, w.Code)
    
    var response map[string]interface{}
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(t, err)
    assert.Equal(t, "success", response["status"])
    assert.NotEmpty(t, response["data"])
}
```

#### Pattern 2: Validation Error

```go
func TestRegisterHandler_InvalidEmail(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()
    
    gin.SetMode(gin.TestMode)
    w := httptest.NewRecorder()
    c, _ := gin.CreateTestContext(w)
    
    reqBody := RegisterRequest{
        Username: "testuser",
        Email:    "invalid-email",  // Invalid
        Password: "Password123!",
    }
    jsonBytes, _ := json.Marshal(reqBody)
    c.Request = httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(jsonBytes))
    c.Request.Header.Set("Content-Type", "application/json")
    
    services := &Services{}
    
    // Execute
    RegisterHandler(services)(c)
    
    // Assert
    assert.Equal(t, http.StatusBadRequest, w.Code)
    
    var response map[string]interface{}
    json.Unmarshal(w.Body.Bytes(), &response)
    assert.Equal(t, "error", response["status"])
    assert.Contains(t, response["message"], "email")
}
```

#### Pattern 3: Testing with Authentication

```go
func TestGetProfileHandler_Authenticated(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()
    
    gin.SetMode(gin.TestMode)
    w := httptest.NewRecorder()
    c, _ := gin.CreateTestContext(w)
    
    // Set authenticated user in context
    userID := primitive.NewObjectID()
    c.Set("user_id", userID)
    
    // Setup mock
    mockUserUseCase := mocks.NewMockUserUseCase(ctrl)
    mockUserUseCase.EXPECT().
        GetProfile(gomock.Any(), userID).
        Return(&usecase.UserProfileOutput{
            ID:       userID.Hex(),
            Username: "testuser",
            Email:    "test@example.com",
        }, nil)
    
    services := &Services{
        UserUseCase: mockUserUseCase,
    }
    
    // Execute
    GetProfileHandler(services)(c)
    
    // Assert
    assert.Equal(t, http.StatusOK, w.Code)
}
```

---

### Integration Tests

#### Pattern 1: End-to-End Flow

```go
// +build integration

package integration

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    
    "github.com/gin-gonic/gin"
    "github.com/lingualink/backend/config"
    "github.com/lingualink/backend/internal/infrastructure/http/gin/handler"
    "github.com/lingualink/backend/tests/helpers"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestRegistrationAndLoginFlow(t *testing.T) {
    // Setup infrastructure
    mongoClient, mongoCleanup := helpers.SetupTestMongoDB(t)
    defer mongoCleanup()
    
    redisClient, redisCleanup := helpers.SetupTestRedis(t)
    defer redisCleanup()
    
    cfg := helpers.TestConfig()
    db := mongoClient.Database(cfg.MongoDB.Database)
    
    // Initialize all layers
    repos := mongodb.NewRepositories(db)
    services := handler.NewServices(repos, redisClient, nil, cfg)
    
    // Setup router
    router := gin.New()
    handler.SetupRoutes(router, services, nil, cfg)
    
    // Step 1: Register
    t.Run("Register", func(t *testing.T) {
        reqBody := map[string]string{
            "username": "integrationtest",
            "email":    "integration@example.com",
            "password": "Password123!",
        }
        body, _ := json.Marshal(reqBody)
        
        req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(body))
        req.Header.Set("Content-Type", "application/json")
        w := httptest.NewRecorder()
        
        router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusCreated, w.Code)
        
        var response map[string]interface{}
        json.Unmarshal(w.Body.Bytes(), &response)
        assert.Equal(t, "success", response["status"])
    })
    
    // Step 2: Verify Email (in test, we'll mark as verified directly)
    // In real scenario, you'd extract the code and call verify endpoint
    
    // Step 3: Login
    var accessToken string
    t.Run("Login", func(t *testing.T) {
        reqBody := map[string]string{
            "email":    "integration@example.com",
            "password": "Password123!",
        }
        body, _ := json.Marshal(reqBody)
        
        req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(body))
        req.Header.Set("Content-Type", "application/json")
        w := httptest.NewRecorder()
        
        router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusOK, w.Code)
        
        var response map[string]interface{}
        json.Unmarshal(w.Body.Bytes(), &response)
        
        data := response["data"].(map[string]interface{})
        tokens := data["tokens"].(map[string]interface{})
        accessToken = tokens["access_token"].(string)
        
        assert.NotEmpty(t, accessToken)
    })
    
    // Step 4: Access Protected Resource
    t.Run("GetProfile", func(t *testing.T) {
        req := httptest.NewRequest(http.MethodGet, "/api/v1/users/profile", nil)
        req.Header.Set("Authorization", "Bearer "+accessToken)
        w := httptest.NewRecorder()
        
        router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusOK, w.Code)
        
        var response map[string]interface{}
        json.Unmarshal(w.Body.Bytes(), &response)
        
        data := response["data"].(map[string]interface{})
        user := data["user"].(map[string]interface{})
        
        assert.Equal(t, "integrationtest", user["username"])
        assert.Equal(t, "integration@example.com", user["email"])
    })
}
```

---

## Frontend Testing Patterns

### BLoC Tests

#### Pattern 1: Basic BLoC Test

```dart
import 'package:bloc_test/bloc_test.dart';
import 'package:dartz/dartz.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:lingualink/domain/entities/user.dart';
import 'package:lingualink/presentation/bloc/auth/auth_bloc.dart';
import 'package:lingualink/presentation/bloc/auth/auth_event.dart';
import 'package:lingualink/presentation/bloc/auth/auth_state.dart';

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
  
  group('AuthBloc - Login', () {
    final testUser = User(
      id: '1',
      username: 'testuser',
      email: 'test@example.com',
    );
    
    blocTest<AuthBloc, AuthState>(
      'emits [AuthLoading, AuthAuthenticated] when login succeeds',
      build: () {
        when(() => mockAuthRepository.login(
          email: any(named: 'email'),
          password: any(named: 'password'),
        )).thenAnswer((_) async => Right(testUser));
        
        return authBloc;
      },
      act: (bloc) => bloc.add(const LoginRequested(
        email: 'test@example.com',
        password: 'Password123!',
      )),
      expect: () => [
        AuthLoading(),
        AuthAuthenticated(user: testUser),
      ],
      verify: (_) {
        verify(() => mockAuthRepository.login(
          email: 'test@example.com',
          password: 'Password123!',
        )).called(1);
      },
    );
    
    blocTest<AuthBloc, AuthState>(
      'emits [AuthLoading, AuthError] when login fails',
      build: () {
        when(() => mockAuthRepository.login(
          email: any(named: 'email'),
          password: any(named: 'password'),
        )).thenAnswer((_) async => Left(AuthFailure('Invalid credentials')));
        
        return authBloc;
      },
      act: (bloc) => bloc.add(const LoginRequested(
        email: 'test@example.com',
        password: 'wrongpassword',
      )),
      expect: () => [
        AuthLoading(),
        const AuthError(message: 'Invalid credentials'),
      ],
    );
  });
}
```

---

### Widget Tests

#### Pattern 1: Basic Widget Test

```dart
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:lingualink/presentation/screens/login_screen.dart';

void main() {
  testWidgets('LoginScreen has email and password fields', (tester) async {
    await tester.pumpWidget(
      const MaterialApp(
        home: LoginScreen(),
      ),
    );
    
    // Find widgets
    expect(find.byType(TextField), findsNWidgets(2)); // Email and password
    expect(find.text('Email'), findsOneWidget);
    expect(find.text('Password'), findsOneWidget);
    expect(find.text('Login'), findsOneWidget);
  });
  
  testWidgets('LoginScreen shows error when email is invalid', (tester) async {
    await tester.pumpWidget(
      const MaterialApp(
        home: LoginScreen(),
      ),
    );
    
    // Enter invalid email
    await tester.enterText(
      find.byKey(const Key('email_field')),
      'invalid-email',
    );
    
    // Tap login button
    await tester.tap(find.text('Login'));
    await tester.pump();
    
    // Verify error message
    expect(find.text('Please enter a valid email'), findsOneWidget);
  });
}
```

#### Pattern 2: Widget Test with BLoC

```dart
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mocktail/mocktail.dart';
import 'package:lingualink/presentation/bloc/auth/auth_bloc.dart';
import 'package:lingualink/presentation/screens/login_screen.dart';

class MockAuthBloc extends MockBloc<AuthEvent, AuthState> implements AuthBloc {}

void main() {
  late MockAuthBloc mockAuthBloc;
  
  setUp(() {
    mockAuthBloc = MockAuthBloc();
  });
  
  testWidgets('LoginScreen triggers login event on button press', (tester) async {
    when(() => mockAuthBloc.state).thenReturn(AuthInitial());
    
    await tester.pumpWidget(
      MaterialApp(
        home: BlocProvider<AuthBloc>.value(
          value: mockAuthBloc,
          child: const LoginScreen(),
        ),
      ),
    );
    
    // Enter credentials
    await tester.enterText(
      find.byKey(const Key('email_field')),
      'test@example.com',
    );
    await tester.enterText(
      find.byKey(const Key('password_field')),
      'Password123!',
    );
    
    // Tap login
    await tester.tap(find.text('Login'));
    await tester.pump();
    
    // Verify event was added
    verify(() => mockAuthBloc.add(const LoginRequested(
      email: 'test@example.com',
      password: 'Password123!',
    ))).called(1);
  });
}
```

---

## Common Testing Utilities

### Test Data Builders

```go
// backend/tests/fixtures/builders.go
package fixtures

import (
    "time"
    "github.com/lingualink/backend/internal/domain/entity"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type UserBuilder struct {
    user *entity.User
}

func NewUserBuilder() *UserBuilder {
    return &UserBuilder{
        user: entity.NewUser("testuser", "test@example.com", "hashedpassword"),
    }
}

func (b *UserBuilder) WithUsername(username string) *UserBuilder {
    b.user.Username = username
    return b
}

func (b *UserBuilder) WithEmail(email string) *UserBuilder {
    b.user.Email = email
    return b
}

func (b *UserBuilder) Verified() *UserBuilder {
    b.user.EmailVerified = true
    return b
}

func (b *UserBuilder) WithProfileCompletion(completion int) *UserBuilder {
    b.user.ProfileCompletion = completion
    return b
}

func (b *UserBuilder) Build() *entity.User {
    return b.user
}

// Usage:
// user := NewUserBuilder().
//     WithUsername("john").
//     WithEmail("john@example.com").
//     Verified().
//     WithProfileCompletion(100).
//     Build()
```

### Custom Matchers

```dart
// frontend/test/helpers/matchers.dart
import 'package:flutter_test/flutter_test.dart';

class IsAuthenticatedState extends Matcher {
  @override
  bool matches(dynamic item, Map matchState) {
    return item is AuthAuthenticated;
  }
  
  @override
  Description describe(Description description) {
    return description.add('is AuthAuthenticated state');
  }
}

Matcher isAuthenticatedState() => IsAuthenticatedState();

// Usage in tests:
// expect(state, isAuthenticatedState());
```

---

## 📚 Best Practices Summary

### Backend
1. ✅ Use table-driven tests for multiple scenarios
2. ✅ Always clean up test databases
3. ✅ Use builders for complex test data
4. ✅ Test error cases, not just happy path
5. ✅ Mock external dependencies
6. ✅ Use subtests for organization
7. ✅ Test context cancellation
8. ✅ Run integration tests separately

### Frontend
1. ✅ Use bloc_test for BLoC testing
2. ✅ Mock repositories, not BLoCs
3. ✅ Use Keys for finding widgets
4. ✅ Test widget states and transitions
5. ✅ Use golden tests for UI regression
6. ✅ Test error states and loading states
7. ✅ Use pump() and pumpAndSettle() correctly
8. ✅ Test navigation flows

---

**Ready to start implementing tests!** 🚀

Copy these patterns and adapt them for your specific use cases. Each pattern is production-ready and follows industry best practices.
