#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."

bump="${1:-patch}"
if [[ $# -gt 1 || ! "$bump" =~ ^(patch|minor|major)$ ]]; then
  echo 'Usage: just release [patch|minor|major]' >&2
  exit 2
fi

if [[ "$(git config user.name || true)" != "Kyxie" ||
      "$(git config user.email || true)" != "kyriexie@outlook.com" ]]; then
  echo 'Release requires the personal Git identity configured for this repository.' >&2
  exit 1
fi

if [[ -n "$(git status --porcelain)" ]]; then
  echo 'Commit or remove working tree changes before releasing.' >&2
  exit 1
fi

branch="$(git symbolic-ref --quiet --short HEAD)" || {
  echo 'Release from a branch, not detached HEAD.' >&2
  exit 1
}

git fetch --quiet origin "$branch" --tags
remote_head="$(git ls-remote origin "refs/heads/$branch" | awk '{print $1}')"
if [[ -z "$remote_head" ]] || ! git merge-base --is-ancestor "$remote_head" HEAD; then
  echo "Local $branch is behind or diverged from origin/$branch; pull first." >&2
  exit 1
fi

latest="$(git tag --list 'v*.*.*' --sort=-version:refname | grep -Em1 '^v[0-9]+\.[0-9]+\.[0-9]+$' || true)"
latest="${latest:-v0.0.0}"
IFS=. read -r major minor patch <<< "${latest#v}"
case "$bump" in
  patch) patch=$((10#$patch + 1)) ;;
  minor) minor=$((10#$minor + 1)); patch=0 ;;
  major) major=$((10#$major + 1)); minor=0; patch=0 ;;
esac

new_tag="v$major.$minor.$patch"
git tag "$new_tag"
if ! git push --atomic origin "HEAD:refs/heads/$branch" "refs/tags/$new_tag" >&2; then
  git tag --delete "$new_tag" >/dev/null
  echo 'Release push failed. The local release tag was removed.' >&2
  exit 1
fi

printf '%s\n' "$new_tag"
