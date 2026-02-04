# Security

## Reporting a vulnerability

If you believe you've found a security vulnerability, please report it responsibly:

- **Preferred**: Open a [GitHub Security Advisory](https://github.com/nick-neely/homescout/security/advisories/new) (visible only to maintainers until published).
- Alternatively, you can open a private issue or contact the maintainers through GitHub.

Please include a description of the issue, steps to reproduce (if applicable), and any impact you're aware of.

## What to expect

- We will acknowledge your report and aim to respond in a reasonable time.
- We may ask for clarification or more details.
- If we accept the report, we will work on a fix and coordinate disclosure (e.g. release notes, CVE if appropriate).

## Scope

homescout runs locally: it scans your network, runs speedtests, and writes JSON/JSONL to a configurable output directory. It does not phone home or send data to third parties. Config files and device lists are stored only where you configure them. Please report any issue that could compromise user data or system security.
