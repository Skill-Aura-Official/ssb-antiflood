# Contributing to SSB AntiFlood

Start with a failing test using synthetic data. Run the commands in the README before opening a pull request. Keep changes small and dependency-free. Explain what the caller sees before and after your change.

## Starter issue

Add a benchmark for new members arriving at capacity. Compare existing and unseen pairs at two table sizes with a frozen clock. Report allocations and check that live entries survive.

## Review checklist

- Preserve existing public behavior unless the change is discussed first.
- Cover invalid input, the normal path and a boundary case.
- Use fake room names or identifiers. Leave credentials, chat exports and real user data out of issues and commits.
- Share only code you have the right to contribute.
