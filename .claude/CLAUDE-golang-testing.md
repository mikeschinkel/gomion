# CLAUDE Golang Testing Best Practices

This file provides general testing guidelines and best practices to follow when writing test code.

## Core Testing Philosophy

### Tests as Documentation
Tests should serve as living documentation that clearly communicates intent. A developer should be able to read a test and immediately understand:
- What is being tested
- What the expected behavior is
- What edge cases are covered

### Declarative Over Imperative
**Prefer declarative test setup over imperative logic**

❌ **Imperative (Bad)**:
```go
// Creates test data using conditional logic
for i := 0; i < 5; i++ {
    var status string
    var priority int
    if i == 0) {
        status = "active"
        priority = 1
    } else if i < 3 {
        status = "pending" 
        priority = 2
    } else {
        status = "inactive"
        priority = 3
    }
    users = append(users, User{
        ID: i,
        Status: status,
        Priority: priority,
    })
}
```

✅ **Declarative (Good)**:
```go
// Explicitly define each test scenario
activeUser := User{ID: 0, Status: "active", Priority: 1}

pendingUsers := []User{
    {ID: 1, Status: "pending", Priority: 2},
    {ID: 2, Status: "pending", Priority: 2},
}

inactiveUsers := []User{
    {ID: 3, Status: "inactive", Priority: 3},
    {ID: 4, Status: "inactive", Priority: 3},
}
```

**Why Declarative is Better:**
- Intent is immediately clear by reading the code
- No need to trace through conditional logic to understand test data
- Bugs are more visible (like incorrect status assignments)
- Each test scenario is explicitly defined
- Easier to modify individual cases without affecting others

### Duplicate Code in Tests is OK
**Favor clarity over DRY (Don't Repeat Yourself) in tests**

It's better to have some duplication in test setup if it makes the test's intent clearer. Tests should be self-contained and easy to understand without having to trace through helper functions or shared setup code.

## Code Style for Tests

### No "ClearPath" goto Pattern in Tests
**Do NOT use the `goto end` pattern from ClearPath coding style in test functions**

❌ **Don't do this in tests**:
```go
func TestSomething(t *testing.T) {
    var err error
    var result SomeResult
    
    // ... setup
    if someCondition {
        goto end
    }
    // ... more logic
    
end:
    if err != nil {
        t.Errorf("Error: %v", err)
    }
}
```

✅ **Do this instead**:
```go  
func TestSomething(t *testing.T) {
    // ... setup
    if someCondition {
        t.Errorf("Expected condition failed")
        return
    }
    // ... more logic with direct assertions
}
```

**Rationale:** Tests typically record errors immediately using `t.Error`, `t.Fatal`, `require.NoError`, etc., rather than returning errors. The `goto end` pattern is designed for functions that return errors to callers, which doesn't apply to test functions.

**Exception:** Helper functions that return errors to test functions can still use ClearPath patterns since they may return errors.

### Test Structure

#### Use Fixture Pattern for Complex Setup
For tests requiring complex setup, consider using a fixture pattern to organize test data and cleanup:

```go
type TestFixture struct {
    tempDir string
    cleanup func()
    users   []User
    orders  []Order
}

func NewTestFixture() *TestFixture {
    return &TestFixture{
        users:  []User{},
        orders: []Order{},
    }
}

func (tf *TestFixture) Setup(t *testing.T) {
    var err error
    tf.tempDir, err = os.MkdirTemp("", "test-*")
    require.NoError(t, err)
    
    tf.cleanup = func() {
        os.RemoveAll(tf.tempDir)
    }
}

func (tf *TestFixture) Cleanup() {
    if tf.cleanup != nil {
        tf.cleanup()
    }
}

// Usage in tests
t.Run("TestName", func(t *testing.T) {
    tf := NewTestFixture()
    defer tf.Cleanup()
    tf.Setup(t)
    
    // Test logic
})
```

#### Name Tests Descriptively
Use descriptive test names that clearly indicate:
- What scenario is being tested
- What the expected outcome should be

✅ **Good Examples:**
- `"SingleProjectWithGit"`
- `"MultipleProjectsClearWinner"`
- `"MultipleRootPathsAllowed"`
- `"NoAllowedPaths"`

❌ **Bad Examples:**
- `"Test1"`
- `"Basic"`
- `"Edge"`

#### Use Helper Functions for Repeated Complex Assertions
Create helper functions ONLY when you have complex assertions that are repeated across many tests:

```go
type ValidationOptions struct {
    ExpectError       bool
    ExpectedErrorMsg  string
    ExpectedStatus    string
    ExpectedCount     int
}

func validateUserResult(t *testing.T, result UserResult, opts ValidationOptions) {
    t.Helper()
    
    if opts.ExpectError {
        require.Error(t, result.Error, "Should have error")
        if opts.ExpectedErrorMsg != "" {
            assert.Contains(t, result.Error.Error(), opts.ExpectedErrorMsg)
        }
        return
    }
    
    require.NoError(t, result.Error, "Should not have error")
    if opts.ExpectedStatus != "" {
        assert.Equal(t, opts.ExpectedStatus, result.Status)
    }
    if opts.ExpectedCount > 0 {
        assert.Len(t, result.Items, opts.ExpectedCount)
    }
}
```

**Important:** Only use helper functions when assertions are repeated. If assertions are unique to one test, inline them directly in the test for better clarity.

## Testing Architecture

### Separate Unit and Integration Tests
- **Unit Tests** (`./examplepackage/`): Test individual tool implementations in isolation
- **Integration Tests** (`./test/`): Test complete functionality end-to-end

### Use Direct In-Process Testing
Prefer direct in-process testing over external process execution for:
- Better performance
- More reliable error handling
- Easier debugging
- Framework-level validation testing

## Common Patterns

### Complete Result Validation
**Tests must verify that operations produce ALL expected outcomes, not just that they don't fail**

#### For Successful Operations
Verify return values, side effects, and state changes:

```go
// Test file creation
result, err := CreateFile("test.txt", "content")
require.NoError(t, err, "Should not error creating file")

// Verify return values
assert.Equal(t, "test.txt", result.Filename, "Should return correct filename")
assert.Equal(t, 7, result.Size, "Should return correct file size")

// Verify side effects actually occurred
content, readErr := os.ReadFile("test.txt")
require.NoError(t, readErr, "File should exist on disk")
assert.Equal(t, "content", string(content), "File should have correct content")

// Verify file permissions if relevant
info, statErr := os.Stat("test.txt")
require.NoError(t, statErr, "Should be able to stat file")
assert.Equal(t, 0644, info.Mode().Perm(), "Should have correct permissions")
```

#### For Database Operations
Verify both return values and actual database state:

```go
user, err := CreateUser("john", "john@example.com")
require.NoError(t, err, "Should not error creating user")

// Verify return values
assert.NotZero(t, user.ID, "Should assign ID to new user")
assert.Equal(t, "john", user.Name, "Should return correct name")

// Verify database side effects
dbUser, findErr := FindUserByID(user.ID)
require.NoError(t, findErr, "Should be able to find user in database")
assert.Equal(t, "john@example.com", dbUser.Email, "Should store correct email")
assert.False(t, dbUser.CreatedAt.IsZero(), "Should set creation timestamp")
```

#### For Error Cases
Test both that error occurs and error message content:

```go
result, err := ProcessUser(invalidInput)

// Test that error occurred
require.Error(t, err, "Should return error for invalid input")

// Test specific error message
assert.Contains(t, err.Error(), "invalid user ID", "Should mention invalid ID")

// Verify no side effects occurred
_, findErr := FindUserByID(invalidInput.ID)
assert.Error(t, findErr, "Should not create user record for invalid input")
```

#### For State Changes
Verify that object state or system state changed correctly:

```go
user := &User{Status: "pending", LoginCount: 5}

err := user.Activate()
require.NoError(t, err, "Should not error activating user")

// Verify state changes
assert.Equal(t, "active", user.Status, "Should change status to active")
assert.Equal(t, 5, user.LoginCount, "Should not modify login count")
assert.False(t, user.ActivatedAt.IsZero(), "Should set activation timestamp")

// Verify external side effects if applicable
assert.True(t, mockEmailService.WasCalled("SendWelcomeEmail"), "Should send welcome email")
```

**Key Principle:** If an operation claims to do something, the test must verify that it actually did it.

### Time-Based Testing
When testing time-dependent logic, use explicit time values:

```go
// Use explicit times directly - no intermediate variables for one-time use
user := User{
    CreatedAt:  time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
    ModifiedAt: time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC),
}

// For computed times that are used multiple times, declare once
baseTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
users := []User{
    {CreatedAt: baseTime, ModifiedAt: baseTime.Add(24 * time.Hour)},
    {CreatedAt: baseTime, ModifiedAt: baseTime.Add(48 * time.Hour)},
}
```

## Anti-Patterns to Avoid

1. **Complex conditional logic in test setup** - Use explicit declarative setup instead
2. **Values that require tracing through logic to understand** - Use explicit values that are immediately clear
3. **Shared mutable state between tests** - Each test should be independent
4. **Helper functions that obscure test intent** - Prefer explicit setup; use helpers only for repeated complex assertions with well-named option parameters
5. **Testing implementation details instead of behavior** - Focus on observable outcomes  
6. **One-time use variables in tests** - Use values directly when only used once
7. **Generic helper functions without clear parameters** - If using helpers, prefer ones with well-named option structs that declare expected behavior

## Summary

The overarching principle is: **Tests should be readable, maintainable documentation of system behavior**. When in doubt, choose the approach that makes the test's intent most obvious to a developer reading it for the first time.