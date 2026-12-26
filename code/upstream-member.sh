#!/bin/bash

# Is a GitHub user entitled to speak for the upstream project of an entry?
#
# Usage: code/upstream-member.sh URL LOGIN     (needs GH_TOKEN for `gh api`)
# Exit 0 if LOGIN
#   - is the account the AppImage comes from (code/upstream-owner.sh), or
#   - when that account is an organization: is a publicly listed member of it, or,
#     if the organization lists no public members at all, is one of the 5 top
#     committers of the repository the URL points to.
# Exit 1 otherwise (also when GitHub cannot be asked: never allow on doubt).
# Prints the reason on stdout when allowed.
#
# Costs at most 4 API requests, and only for a commenter who is not the owner.

HERE=$(dirname "$0")
URL="$1"
LOGIN="$2"
lc() { tr 'A-Z' 'a-z' <<<"$1" ; }

OWNER=$(bash "$HERE/upstream-owner.sh" "$URL")
[ -n "$OWNER" ] && [[ "$LOGIN" =~ ^[A-Za-z0-9]([A-Za-z0-9-]{0,37}[A-Za-z0-9])?$ ]] || exit 1

if [ "$(lc "$OWNER")" = "$(lc "$LOGIN")" ] ; then
  echo "the account the AppImage comes from"
  exit 0
fi

# Only organizations have members
[ "$(gh api "users/$OWNER" --jq .type 2>/dev/null)" = Organization ] || exit 1

# Publicly listed members
if gh api "orgs/$OWNER/public_members/$LOGIN" >/dev/null 2>&1 ; then
  echo "a public member of $OWNER"
  exit 0
fi

# No public members at all: the 5 top committers of the repository
PUBLIC=$(gh api "orgs/$OWNER/public_members?per_page=1" --jq length 2>/dev/null)
if [ "$PUBLIC" = 0 ] ; then
  REPO=$(echo "$URL" | sed -nE 's#^https?://(www\.)?github\.com/[^/?#]+/([^/?#]+).*#\2#p' | head -n 1)
  REPO=${REPO%.git}
  if [[ "$REPO" =~ ^[A-Za-z0-9._-]+$ ]] ; then
    TOP=$(gh api "repos/$OWNER/$REPO/contributors?per_page=5" --jq '.[].login' 2>/dev/null)
    while read -r C ; do
      if [ -n "$C" ] && [ "$(lc "$C")" = "$(lc "$LOGIN")" ] ; then
        echo "one of the top committers of $OWNER/$REPO"
        exit 0
      fi
    done <<<"$TOP"
  fi
fi
exit 1
