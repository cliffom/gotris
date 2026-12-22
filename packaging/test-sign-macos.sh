#!/bin/bash
# Exercise the signing control flow on macOS without touching a real
# keychain, contacting Apple or using any GitHub secrets.
set -euo pipefail
cd "$(dirname "$0")"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/bin" "$work/temp" "$work/Gotris.app"
mkdir -p "$work/Gotris.app/Contents/MacOS" "$work/Gotris.app/Contents/Resources"
cp ../NOTICE "$work/Gotris.app/Contents/Resources/"
touch "$work/Gotris.app/Contents/MacOS/Gotris"
chmod +x "$work/Gotris.app/Contents/MacOS/Gotris"
ditto -c -k --keepParent "$work/Gotris.app" "$work/input.zip"

cat > "$work/bin/security" <<'EOF'
#!/bin/bash
case "$1" in
    list-keychains)
        if [[ $4 == -s ]]; then
            shift 4
            printf '    "%s"\n' "$@" > "$RUNNER_TEMP/search-list"
        else
            cat "$RUNNER_TEMP/search-list"
        fi
        ;;
    find-identity)
        echo '  1) 0123456789ABCDEF0123456789ABCDEF01234567 "Developer ID Application: Test (TESTTEAM01)"'
        ;;
    delete-keychain) touch "$RUNNER_TEMP/deleted" ;;
esac
EOF
cat > "$work/bin/codesign" <<'EOF'
#!/bin/bash
case "$1" in
    --force)
        # An explicit find-identity can succeed even when codesign cannot
        # resolve the certificate through the user's keychain search list.
        grep -q '/signing.keychain-db"' "$RUNNER_TEMP/search-list" || exit 1
        [[ "$*" == *"--sign 0123456789ABCDEF0123456789ABCDEF01234567 "* ]] || exit 1
        [[ "$*" == *"--options runtime --timestamp"* ]] || exit 1
        touch "${!#}/signed"
        ;;
    --verify) test -f "${!#}/signed" ;;
    *) exit 1 ;;
esac
EOF
cat > "$work/bin/xcrun" <<'EOF'
#!/bin/bash
case "$1 $2" in
    "notarytool submit") printf '{"id":"test","status":"%s"}\n' "$STATUS" ;;
    "notarytool log") echo '{"issues":[]}' ;;
    "stapler staple") test "$STATUS" = Accepted && touch "$3/stapled" ;;
    "stapler validate") test -f "$3/stapled" && test "$VALIDATE" = yes ;;
    *) exit 1 ;;
esac
EOF
chmod +x "$work"/bin/*
export PATH="$work/bin:$PATH" RUNNER_TEMP="$work/temp"
export APPLE_CERTIFICATE_BASE64=ZmFrZQ== APPLE_CERTIFICATE_PASSWORD=dummy-password
export APPLE_API_KEY=dummy-key APPLE_API_KEY_ID=test APPLE_API_ISSUER_ID=test
export APPLE_TEAM_ID=TESTTEAM01 STATUS=Accepted VALIDATE=yes
printf '    "%s"\n' "/Users/test/login.keychain-db" "/Users/test/second keychain" > "$work/original"
cp "$work/original" "$RUNNER_TEMP/search-list"

sign() {
    bash sign-macos.sh "$work/input.zip" "$work/output.zip" > "$work/log" 2>&1
}
reject() {
    if sign || [[ -e "$work/output.zip" ]]; then
        echo "Unexpected signing success" >&2
        exit 1
    fi
    cmp "$work/original" "$RUNNER_TEMP/search-list"
    test -z "$(find "$RUNNER_TEMP" -name 'gotris-signing.*')"
}
APPLE_API_KEY='' reject
grep -q 'Missing APPLE_API_KEY' "$work/log"
APPLE_TEAM_ID=OTHERTEAM1 reject
grep -q 'Developer ID Application' "$work/log"
STATUS=Invalid reject
grep -q 'returned Invalid' "$work/log"
VALIDATE=no reject
test -f "$RUNNER_TEMP/deleted"
rm "$RUNNER_TEMP/deleted"
sign
cmp "$work/original" "$RUNNER_TEMP/search-list"
test -f "$RUNNER_TEMP/deleted"
test -z "$(find "$RUNNER_TEMP" -name 'gotris-signing.*')"
ditto -x -k "$work/output.zip" "$work/final"
test -f "$work/final/Gotris.app/signed"
test -f "$work/final/Gotris.app/stapled"
cmp ../NOTICE "$work/final/Gotris.app/Contents/Resources/NOTICE"
echo "macOS signing control flow passed"
