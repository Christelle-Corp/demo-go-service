# Demo Go Service - GHAS Testing

**⚠️ WARNING: This repository contains intentionally vulnerable dependencies for security scanning demonstration purposes.**

## Purpose

This repository demonstrates GitHub Advanced Security (GHAS) Dependabot capabilities for Go modules, including:
- Direct and indirect dependency detection
- Lock file (`go.sum`) handling
- Automated PR workflow testing

## Vulnerable Dependencies

This project includes the following known vulnerabilities:

- **github.com/dgrijalva/jwt-go v3.2.0** - CVE-2020-26160 (JWT validation bypass)
- **github.com/gin-gonic/gin v1.4.0** - CVE-2020-28483 (Path traversal)
- **gopkg.in/yaml.v2 v2.2.2** - CVE-2019-11254 (Denial of service)

## Expected GHAS Behavior

When Dependabot is enabled, it should:
- Detect vulnerable dependencies in `go.mod`
- Parse `go.sum` for complete dependency graph including indirect dependencies
- Create security alerts for each CVE
- Optionally create automated PRs with version bumps

## Testing the PR E2E Workflow

This repository is the recommended candidate for demonstrating:
1. Vulnerability detection
2. Automated PR creation
3. PR review and merge workflow
4. Verification of fix

## Running the Service (Not Recommended)

```bash
go run main.go
# Starts HTTP server on :8080
# GET /health - Returns health status
```

## DO NOT USE IN PRODUCTION

This code is for demonstration purposes only and should never be deployed to production environments.
