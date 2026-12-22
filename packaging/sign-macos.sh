#!/bin/bash
# Run only in the isolated macos-signing job. Never launch the input here.
set -euo pipefail
umask 077

input=${1:?Expected the ad hoc ZIP}
output=${2:?Expected a new path for the notarized ZIP}
[[ -f "$input" && ! -e "$output" ]] || { echo "Missing input or existing output" >&2; exit 1; }

for name in APPLE_CERTIFICATE_BASE64 APPLE_CERTIFICATE_PASSWORD APPLE_TEAM_ID \
            APPLE_API_KEY APPLE_API_KEY_ID APPLE_API_ISSUER_ID; do
    if [[ -z ${!name:-} ]]; then
        echo "Missing $name in the macos-signing environment" >&2
        exit 1
    fi
done

work=$(mktemp -d "${RUNNER_TEMP:?}/gotris-signing.XXXXXXXX")
keychain="$work/signing.keychain-db"
cleanup() {
    security delete-keychain "$keychain" >/dev/null 2>&1 || true
    if [[ -s "$work/search-list" ]]; then
        xargs security list-keychains -d user -s < "$work/search-list" || true
    fi
    rm -rf "$work"
}
trap cleanup EXIT
trap 'exit 1' INT TERM

# Do not pass the credential payloads down to child processes.
export -n APPLE_CERTIFICATE_BASE64 APPLE_CERTIFICATE_PASSWORD APPLE_API_KEY
app="$work/unpacked/Gotris.app"
ditto -x -k "$input" "$work/unpacked"
[[ -d "$app" && ! -L "$app" && -x "$app/Contents/MacOS/Gotris" ]]

printf '%s' "$APPLE_CERTIFICATE_BASE64" | base64 -D > "$work/signing.p12"
printf '%s\n' "$APPLE_API_KEY" > "$work/AuthKey.p8"
unset APPLE_CERTIFICATE_BASE64 APPLE_API_KEY
password=$(openssl rand -hex 32)
security list-keychains -d user > "$work/search-list"
security create-keychain -p "$password" "$keychain"
security unlock-keychain -p "$password" "$keychain"
# codesign resolves identities and builds the certificate chain through
# the user search list. security prints each existing path in double quotes.
if [[ -s "$work/search-list" ]]; then
    xargs security list-keychains -d user -s "$keychain" < "$work/search-list"
else
    security list-keychains -d user -s "$keychain"
fi
security import "$work/signing.p12" -k "$keychain" -f pkcs12 -x \
    -P "$APPLE_CERTIFICATE_PASSWORD" -T /usr/bin/codesign >/dev/null
unset APPLE_CERTIFICATE_PASSWORD
security set-key-partition-list -S apple-tool:,apple:,codesign: -s -k "$password" "$keychain" >/dev/null
unset password

identity=$(security find-identity -v -p codesigning "$keychain" |
    awk -v team="$APPLE_TEAM_ID" '/"Developer ID Application: / && index($0, "(" team ")\"") { print $2 }')
if [[ ! "$identity" =~ ^[[:xdigit:]]{40}$ ]]; then
    echo "Expected one valid Developer ID Application identity for APPLE_TEAM_ID" >&2
    exit 1
fi

codesign --force --sign "$identity" --options runtime --timestamp "$app"
codesign --verify --strict --all-architectures "$app"

# A completed request can still be rejected. Only an accepted request may
# produce a release archive. Keep the submission ID for Apple's notary log.
ditto -c -k --keepParent "$app" "$work/submission.zip"
auth=(--key "$work/AuthKey.p8" --key-id "$APPLE_API_KEY_ID" --issuer "$APPLE_API_ISSUER_ID")
xcrun notarytool submit "$work/submission.zip" "${auth[@]}" \
    --wait --timeout 30m --output-format json > "$work/result.json"
id=$(jq -er '.id' "$work/result.json")
status=$(jq -er '.status' "$work/result.json")
echo "Apple notarization $id returned $status"
if [[ "$status" != Accepted ]]; then
    xcrun notarytool log "$id" "${auth[@]}" | jq '.issues' >&2 || true
    exit 1
fi

xcrun stapler staple "$app"
xcrun stapler validate "$app"
codesign --verify --strict --all-architectures "$app"
ditto -c -k --keepParent "$app" "$output"
