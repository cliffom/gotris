# Signing Gotris for macOS

The [release workflow](../.github/workflows/release.yml) signs the universal app for distribution outside the Mac App Store. It requires a **Developer ID Application** identity and an App Store Connect **Team Key** for notarization. Windows and Linux packages pass through unchanged.

## Prepare the two files

1. In **Keychain Access → My Certificates**, expand **Developer ID Application** for your team. Check for a private key underneath. Export the identity with its private key as a password-protected `.p12`. Keep it outside the repository. A downloaded `.cer` alone won't work. If necessary, [create a Developer ID Application certificate](https://developer.apple.com/help/account/certificates/create-developer-id-certificates/).
2. In your [Apple Developer account](https://developer.apple.com/account/), copy the **Team ID** from Membership details. Match it to the ID in parentheses on the certificate.
3. Open [App Store Connect](https://appstoreconnect.apple.com/access/integrations/api) → **Users and Access → Integrations → App Store Connect API → Team Keys**. Reuse an active key for that team with notarization access if you have its original `.p8`. Record the **Key ID** and **Issuer ID**. The Issuer ID is a UUID, distinct from the Apple Team ID.
4. If needed, have an Account Holder or Admin [generate a team key](https://developer.apple.com/documentation/appstoreconnectapi/creating-api-keys-for-app-store-connect-api) with the Developer role. Download the `.p8` and store it securely. Apple allows one download. A dedicated key lets you revoke access independently of other projects.

## Configure GitHub

In [Settings → Environments](https://github.com/cliffom/gotris/settings/environments), use the **macos-signing** environment. Its selected deployment rules allow the **branch** `main` and **tags** matching `v*.*.*`. Signing runs automatically. Limit who can push to those refs, since anyone able to modify workflows there could use the credentials.

In a local Mac terminal, sign in to GitHub CLI with repository admin access and run this command from the Gotris root. Substitute your file paths. The helper uses `gh` and `jq`, checks the environment rules, then sets or replaces the six environment secrets below. Enter the four prompted values directly in Terminal. Never put secret values in commands, issues, logs or chat.

```sh
bash packaging/setup-macos-signing.sh "$HOME/Downloads/Gotris.p12" "$HOME/Downloads/AuthKey_KEYID.p8"
```

| Environment secret | Source |
| --- | --- |
| `APPLE_CERTIFICATE_PASSWORD` | Password chosen during the Keychain export |
| `APPLE_TEAM_ID` | Apple Developer membership Team ID |
| `APPLE_API_KEY_ID` | App Store Connect Team Key ID |
| `APPLE_API_ISSUER_ID` | App Store Connect Issuer ID |
| `APPLE_CERTIFICATE_BASE64` | The helper encodes the complete `.p12` as Base64 |
| `APPLE_API_KEY` | The helper sends the raw multiline `.p8` file, including its header and footer |

The helper lists secret names when finished. You can also enter these six values manually under **Environment secrets**. Keep both private files and the export password in secure storage.

## Test without publishing

In [Actions → Release binaries](https://github.com/cliffom/gotris/actions/workflows/release.yml), choose **Run workflow** from `main`. Enter `v0.1.0` and leave **Attach the verified archives to the existing release** unchecked. This performs a real signing and submission to Apple. It creates a temporary Actions artifact named `gotris-release` and leaves GitHub Releases unchanged.

The signing job imports the identity into a temporary keychain. It signs with Hardened Runtime and a secure timestamp, waits for Apple to accept the submission, staples the ticket to the app, then creates a new ZIP. Both Mac launch jobs check the signature, stapled ticket and Gatekeeper assessment after extraction. Pull requests skip the environment and publishing. Missing credentials, signing failures or rejected submissions block publication for all platforms.

If Apple rejects the submission, check the signing step for the submission ID and reported issues. If the wait times out, Apple may still be processing it. See [Apple's notarization workflow](https://developer.apple.com/documentation/security/customizing-the-notarization-workflow) for details.
