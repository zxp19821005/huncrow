#!/usr/bin/env bash
# 同步上游 Licoy/huncrow 到本地定制分支。
#
# 用法:
#   ./sync-upstream.sh            # 同步 + rebase 定制改动 + 推送
#   ./sync-upstream.sh --no-push  # 只同步本地，不推送
#
# 分支模型:
#   main                  —— 永远与 upstream/main 保持一致，不放任何自定义提交
#   feature/pkbuild-syntax —— 你的定制分支，rebase 在 main 之上
#
# 这样 GitHub 上的 "Sync fork" 按钮也能正常工作（main 无本地提交）。

set -euo pipefail

cd "$(dirname "$0")"

PUSH=1
[[ "${1:-}" == "--no-push" ]] && PUSH=0

CUSTOM_BRANCH="feature/pkbuild-syntax"

echo "==> 抓取上游"
git fetch upstream --tags
git fetch origin

echo "==> 更新 main 到上游最新"
git checkout main
git merge --ff-only upstream/main
git push origin main

echo "==> rebase 定制分支 onto main"
git checkout "$CUSTOM_BRANCH"
# 有冲突时：解决后 git add <文件> && git rebase --continue
git rebase main

if [[ $PUSH -eq 1 ]]; then
	echo "==> 推送定制分支"
	git push --force-with-lease origin "$CUSTOM_BRANCH"
fi

echo
echo "==> 当前状态"
git branch -vv
echo
echo "完成。定制提交："
git log --oneline main.."$CUSTOM_BRANCH"
