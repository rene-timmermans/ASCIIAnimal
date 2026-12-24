# Security

## Report a vulnerability

Please do not open a public issue. Use **Report a vulnerability** on the
[Security tab](https://github.com/rene-timmermans/ASCIIAnimal/security/advisories/new).
Reports in Dutch or English are welcome. Describe the version, the distribution, the terminal and the steps.
Do not attach your save or its `.save-key` file.

Only the [latest release](https://github.com/rene-timmermans/ASCIIAnimal/releases/latest) receives fixes.

## Check a download

Releases after 0.9.1 carry a signed statement of the workflow and commit that built them:

```sh
gh attestation verify FILE --repo rene-timmermans/ASCIIAnimal
```

`SHA256SUMS` in each release detects damaged downloads: `sha256sum --ignore-missing -c SHA256SUMS`.

## Good to know

- A save from someone else is untrusted input.
- The save is encrypted, but its key is stored next to it. This protects against accidental changes; it is
  not a security boundary against a program that already runs under your own account.
