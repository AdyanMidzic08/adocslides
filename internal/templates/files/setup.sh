#!/usr/bin/env bash
# setup.sh — push this project to GitHub and enable Pages in one step.
# Usage: bash setup.sh [repo-name]   (defaults to current directory name)
set -euo pipefail

REPO="${1:-$(basename "$PWD")}"
USER=$(gh api user --jq .login 2>/dev/null) || { echo "Error: gh not logged in. Run: gh auth login"; exit 1; }

echo "Creating GitHub repo '$REPO' and enabling Pages..."

git init -b main
git add .
git commit -m "init: adocslides project" --allow-empty

# drop a stale origin (e.g. from an earlier run) so gh can set the new one
git remote remove origin 2>/dev/null || true
gh repo create "$REPO" --public --source=. --remote=origin --push

# enable GitHub Actions as Pages source (may fail if Pages not available on free plan — harmless)
echo '{"build_type":"workflow"}' \
  | gh api "repos/$USER/$REPO/pages" --method POST \
      --header "Accept: application/vnd.github+json" \
      --header "X-GitHub-Api-Version: 2022-11-28" \
      --input - 2>/dev/null \
  && echo "Pages enabled." \
  || echo "Could not enable Pages automatically — go to Settings → Pages → Source: GitHub Actions"

echo ""
echo "Done! Your repo:  https://github.com/$USER/$REPO"
echo "Pages URL:        https://$USER.github.io/$REPO/"
echo "(Pages takes ~1 min to deploy after the first push)"
