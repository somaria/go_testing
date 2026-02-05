# Go Tutorial - Lesson 29: Unit Testing

This repository contains the source code for **Go Tutorial for Beginners #29 - Unit Testing**.

## Examples

### test_basics/
- `math.go` - Add, Subtract, Multiply, Divide functions
- `math_test.go` - Basic test functions with `t.Errorf` and `t.Fatalf`

### test_table/
- `stringutil.go` - Reverse and IsPalindrome string utilities
- `stringutil_test.go` - Table-driven tests with struct slices

### test_subtests/
- `validator.go` - ValidateAge and ValidateEmail functions
- `validator_test.go` - Subtests with `t.Run()` for named test cases

### test_helpers/
- `calculator.go` - Calculator struct with stateful operations
- `calculator_test.go` - Test helpers with `t.Helper()`, `TestMain`, and `t.Skip()`

## Running the Tests

```bash
# Run tests in any example directory
cd test_basics && go test -v
cd test_table && go test -v
cd test_subtests && go test -v
cd test_helpers && go test -v

# Run a specific subtest
cd test_subtests && go test -v -run TestValidateAge/valid_age
```

## Watch the Tutorial

[Go Tutorial for Beginners #29 - Unit Testing](https://youtube.com/@CelesteAI)

## License

MIT License - Feel free to use this code for learning!
