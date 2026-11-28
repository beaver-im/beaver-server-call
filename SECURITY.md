# 🔒 Security Policy

## Supported Versions

| Version | Supported |
| ------- | --------- |
| 3.0.x   | :white_check_mark: |
| < 3.0   | :x: |

## Reporting a Vulnerability

We take security vulnerabilities in **beaver-server-call** seriously. If you discover a security issue, please report it privately instead of opening a public issue.

### 🚨 Immediate Actions

1. **DO NOT** create a public GitHub issue for the vulnerability
2. **DO NOT** discuss exploit details in public forums or social media
3. **DO** report it privately to our security team

### 📧 How to Report

- **Email**: [751135385@qq.com](mailto:751135385@qq.com)
- **Subject**: `[SECURITY] beaver-server-call Vulnerability Report`
- **Alternative Contact**: [QQ Group 1013328597](https://qm.qq.com/q/82rbf7QBzO) (private message to maintainer)

### 📋 Vulnerability Report Template

```markdown
## Vulnerability Report

**Title**: [Brief description of the vulnerability]
**Severity**: [Critical / High / Medium / Low]
**Component**: [e.g. call_api / LiveKit webhook / JwtS2s]
**Description**: [Detailed description]
**Steps to Reproduce**:
1. ...
2. ...
**Expected vs Actual Behavior**: ...
**Environment**:
- Version: [e.g. 3.0.1]
- Go Version: [e.g. 1.26.8]
- OS / Container: ...
**Impact**: [Potential impact]
**Suggested Fix**: [Optional]
```

## 🔍 Security Practices in This Repository

- **S2S Auth (Fail-Closed)**: `call_api` enforces `JwtS2s` on `/beaver-call/api/call/call/v1/*` and panics at startup if `S2S.Secret` or required `RemoteProxy` addresses are missing.
- **Webhook Surface**: `/beaver-call/.../webhook_public` receives LiveKit callbacks; if exposing publicly, ensure network-level isolation / LiveKit webhook signature verification is configured according to your deployment requirements.
- **Production Deployment**: Rotate local placeholder DSNs, S2S secrets, and LiveKit API Key/Secret in `etc/call.yaml` and `deploy/` before production use.

## 🔄 Response Timeline

1. **Initial Response**: Within 24–48 hours
2. **Assessment**: 1–3 business days
3. **Fix & Release**: Coordinated disclosure after a patch is available
