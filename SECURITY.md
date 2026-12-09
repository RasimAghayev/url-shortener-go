# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| Latest  | :white_check_mark: |

## Reporting a Vulnerability

We take security vulnerabilities seriously. If you discover a security
vulnerability in this project, please report it responsibly.

**Report via GitHub Private Vulnerability Reporting**
Use the "Security" tab of this repository and select "Report a vulnerability"
to submit details privately.

**What to include:**
- A description of the vulnerability and its impact
- Steps to reproduce the issue
- Affected versions (if known)
- Any suggested mitigations or fixes

**What to expect:**
- Acknowledgment within 7 days
- Regular updates on the progress of the fix
- Public disclosure coordinated after a fix is released
- Credit in the security advisory (unless you prefer anonymity)

Please do not open public issues for security vulnerabilities.

## Security Best Practices

- Keep dependencies updated (Dependabot is configured)
- Use environment variables for secrets (never commit them)
- Validate and sanitize all user inputs
- Implement rate limiting for URL creation
- Use HTTPS in production
- Sanitize redirect targets to prevent open redirects
- Implement authentication for admin endpoints