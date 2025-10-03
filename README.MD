# ESEP Grade Calculator

This library is a simple utility to calculate grades from assignments, exams, and essays

## Runtime requirements:
- Golang 1.24+

## Install + Run tests:
From repo root:


```bash
cd grade_calculator/
go test ./...
```

## Run unit tests with code coverage:
```
cd grade_calculator
go test -coverprofile=coverage.txt ./...
go tool cover -func=coverage.txt   # prints coverage summary
go tool cover -html=coverage.txt   # opens html coverage report
```

## Notes

- Assignments: 50% of final grade

- Exams: 35% of final grade

- Essays: 15% of final grade

- Letter mapping: A >= 90, B >= 80, C >= 70, D >= 60, otherwise F

See clarifying questions if you plan to change weighting behavior