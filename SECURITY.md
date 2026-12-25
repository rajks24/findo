# Security policy

## Report a vulnerability

Open the repository's **Security** tab, select **Advisories**, and use **Report a vulnerability** to send a private report. If private reporting is unavailable, contact the maintainer privately and keep technical details out of public issues.

Include the affected version or commit, your platform, what you observed, and steps using synthetic data. Remove real command libraries, backups, credentials, and private paths from attachments.

## Saved commands and backups

Only execute entries you trust. findo runs commands with the privileges of your shell. Its library and backups contain entry text in plain TOML, so keep them private if your entries contain sensitive information.
