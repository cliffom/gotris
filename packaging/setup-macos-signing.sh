#!/bin/bash
# Run in a local macOS terminal. gh prompts without echoing sensitive input.
set -euo pipefail
repo=cliffom/gotris
environment=macos-signing

if [[ $# != 2 || $1 != *.p12 || $2 != *.p8 || ! -s $1 || ! -s $2 ]]; then
    echo "Usage: bash packaging/setup-macos-signing.sh /path/to/Gotris.p12 /path/to/AuthKey_KEYID.p8" >&2
    exit 1
fi
if [[ ! -t 0 ]]; then
    echo "Run in a terminal so gh can prompt for each value." >&2
    exit 1
fi
if ! grep -q '^-----BEGIN PRIVATE KEY-----' -- "$2"; then
    echo "Expected an App Store Connect team private key as the second file." >&2
    exit 1
fi

# Check the destination before sending any credentials.
gh api "repos/$repo/environments/$environment/deployment-branch-policies" |
    jq -e '([.branch_policies[] | [.type, .name]] | sort) ==
           [["branch", "main"], ["tag", "v*.*.*"]]' >/dev/null || {
        echo "Check GitHub access and the deployment restrictions on $environment." >&2
        exit 1
    }

echo "Setting six Apple secrets in $repo / $environment. Existing values will be replaced."
echo "Enter the .p12 export password, Team ID, Key ID and Issuer ID when prompted."
for name in APPLE_CERTIFICATE_PASSWORD APPLE_TEAM_ID APPLE_API_KEY_ID APPLE_API_ISSUER_ID; do
    echo "$name"
    gh secret set "$name" --env "$environment" --repo "$repo"
done
base64 -i "$1" | gh secret set APPLE_CERTIFICATE_BASE64 --env "$environment" --repo "$repo"
gh secret set APPLE_API_KEY --env "$environment" --repo "$repo" < "$2"
gh secret list --env "$environment" --repo "$repo" --json name --jq '.[].name'
