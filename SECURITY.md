# Security policy

## Supported version

Security reports should target the current `main` branch and the public deployment at [rellia-workflow.vercel.app](https://rellia-workflow.vercel.app).

## Reporting a vulnerability

Do not post credentials, sensitive database records, or an exploitable vulnerability in a public issue. Use GitHub's private vulnerability reporting for this repository. Include the affected component, impact, and steps to reproduce with synthetic data. Do not test against the hosted database or submit real payment, reservation, or personal data.

The public demo accepts only fixed scenario and city values, uses short-lived isolated session tokens, and simulates reservation and payment outcomes. Please report any behavior that crosses those boundaries.
