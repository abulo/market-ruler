#!/usr/bin/env bash
#
# 交叉编译 Wails3 桌面端产物 —— darwin / windows / linux 三个平台的 Go 编译
# 全部在 `wails-cross` Docker 镜像内完成，宿主只做前端构建等准备步骤。
#
# 用法：
#   scripts/cross-build.sh                             # 默认 darwin/amd64 darwin/arm64 windows/amd64 linux/amd64 linux/arm64
#   scripts/cross-build.sh windows/amd64 linux/arm64   # 只构建指定目标
#   CROSS_IMAGE=my-cross scripts/cross-build.sh        # 指定其它镜像
#
# 产物统一放到 dist/，文件名带 goos-goarch，避免各平台写 bin/<APP_NAME> 互相覆盖。
#
# 前置：镜像需先构建一次
#   wails3 task setup:docker   # docker build -t wails-cross -f build/docker/Dockerfile.cross build/docker/
#
# 为什么不能再用 purego：项目引入了 sqlite（mattn/go-sqlite3）与嵌入式 duckdb，
# 两者都要求 CGO_ENABLED=1，因此每个平台都必须在镜像里用真实的 C/C++ 工具链编译。
# duckdb-go-bindings 只提供 darwin-amd64 / darwin-arm64 / linux-amd64 / linux-arm64 /
# windows-amd64 五套预编译库，所以 **windows/arm64 无法构建**（脚本会自动跳过）。
#
# 各目标使用的镜像与工具链（镜像内 build.sh 决定）：
#   darwin/amd64,arm64 : wails-cross        Zig cc + macOS SDK
#   linux/amd64        : wails-cross        容器自带 gcc
#   windows/amd64      : wails-cross        UCRT mingw-w64 gcc + libstdc++（duckdb C++ 静态库）
#   linux/arm64        : wails-cross-arm64  原生 arm64 的 gcc + arm64 GTK/WebKit
#                        （amd64 镜像里的 amd64 -dev 包与 arm64 -dev 包无法共存）
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

DIST_DIR="${DIST_DIR:-dist}"
CROSS_IMAGE="${CROSS_IMAGE:-wails-cross}"
CROSS_IMAGE_ARM64="${CROSS_IMAGE_ARM64:-wails-cross-arm64}"
APP_NAME="$(awk -F'"' '/^ *APP_NAME:/{print $2; exit}' Taskfile.yml)"
APP_NAME="${APP_NAME:-market-ruler}"
EXTRA_TAGS="${EXTRA_TAGS:-}"

# 优先用 wails3 内置的 task runner，没有则回退到独立 task 命令
if command -v wails3 >/dev/null 2>&1; then
  TASK_RUNNER=(wails3 task)
elif command -v task >/dev/null 2>&1; then
  TASK_RUNNER=(task)
else
  echo "错误：未找到 wails3 或 task 命令，无法执行构建任务" >&2
  exit 1
fi

targets=("$@")
# 也支持通过 TARGETS 环境变量传目标（便于 `wails3 task build:cross TARGETS=...`）
if [ ${#targets[@]} -eq 0 ] && [ -n "${TARGETS:-}" ]; then
  # shellcheck disable=SC2206
  targets=($TARGETS)
fi
if [ ${#targets[@]} -eq 0 ]; then
  targets=(darwin/amd64 darwin/arm64 windows/amd64 linux/amd64 linux/arm64)
fi

# --- 前置检查 ---------------------------------------------------------------
docker info >/dev/null 2>&1 || {
  echo "错误：Docker 未运行，交叉编译需要 Docker" >&2
  exit 1
}
if ! docker image inspect "$CROSS_IMAGE" >/dev/null 2>&1; then
  echo "错误：找不到镜像 $CROSS_IMAGE，请先执行：wails3 task setup:docker" >&2
  exit 1
fi

# 容器以宿主当前用户身份运行：写出的文件属主和宿主一致（Linux CI 上尤其重要），
# 也因此可以安全地复用宿主的 Go 缓存。
DOCKER_USER_ARGS=(--user "$(id -u):$(id -g)" -e HOME=/tmp -e GOCACHE=/tmp/gocache)

# 卷挂载：项目根 + Go 模块缓存（避免每次重新下载依赖）。
# MOUNT_GOMODCACHE=0 可关闭模块缓存挂载，让容器自己下载。
DOCKER_MOUNTS=(-v "$ROOT:/app")
if [ "${MOUNT_GOMODCACHE:-1}" = "1" ]; then
  DOCKER_MOUNTS+=(-v "$(go env GOMODCACHE):/go/pkg/mod")
fi
# MOUNT_GOCACHE=1 时把宿主 build cache 也挂进去，CI 上能显著缩短重复编译时间。
if [ "${MOUNT_GOCACHE:-0}" = "1" ]; then
  DOCKER_MOUNTS+=(-v "$(go env GOCACHE):/tmp/gocache")
fi

mkdir -p "$DIST_DIR"

# --- 宿主侧准备（只做一次） --------------------------------------------------
echo "==> 准备：bindings / 图标 / 前端产物"
"${TASK_RUNNER[@]}" common:generate:bindings >/dev/null
"${TASK_RUNNER[@]}" common:generate:icons >/dev/null
"${TASK_RUNNER[@]}" common:build:frontend >/dev/null
echo "    完成"

# --- 单个目标构建 -----------------------------------------------------------
# 编译器 / CGO 参数全部由镜像内的 build.sh 按 <os> <arch> 决定，这里只负责
# 宿主侧准备（bindings、图标、前端、Windows syso）和产物归位。
build_one() {
  local target="$1"
  local goos="${target%%/*}"
  local goarch="${target##*/}"
  local ext=""
  local image="$CROSS_IMAGE"
  local run_args=()

  # duckdb-go-bindings 不提供 windows-arm64 预编译库，无法链接
  if [ "$goos" = "windows" ] && [ "$goarch" = "arm64" ]; then
    echo "==> 跳过 ${goos}/${goarch}：duckdb-go-bindings 没有 windows-arm64 预编译库" >&2
    return 0
  fi

  case "$goos" in
    darwin) ;;
    linux)
      # arm64 的 GTK/WebKit 与 amd64 -dev 包不能共存，用独立的 arm64 镜像
      if [ "$goarch" = "arm64" ]; then
        image="$CROSS_IMAGE_ARM64"
        # 镜像本身是 arm64，显式声明平台避免 docker 警告（amd64 主机靠 qemu 模拟）
        run_args+=(--platform linux/arm64)
        if ! docker image inspect "$image" >/dev/null 2>&1; then
          echo "错误：找不到镜像 $image，请先执行：wails3 task setup:docker" >&2
          return 1
        fi
      fi
      ;;
    windows)
      ext=".exe"
      # 先生成 syso（图标 + manifest），容器内的 go build 会自动链接它
      "${TASK_RUNNER[@]}" windows:generate:syso ARCH="$goarch" >/dev/null
      ;;
    *)
      echo "错误：不支持的目标系统 $goos" >&2
      return 1
      ;;
  esac

  echo "==> 构建 ${goos}/${goarch}（docker ${image}）"
  # 镜像内 build.sh 输出 bin/<APP>-<goos>-<goarch>[.exe]
  docker run --rm ${run_args[@]+"${run_args[@]}"} ${DOCKER_USER_ARGS[@]+"${DOCKER_USER_ARGS[@]}"} \
    "${DOCKER_MOUNTS[@]}" \
    -e APP_NAME="$APP_NAME" ${EXTRA_TAGS:+-e EXTRA_TAGS="$EXTRA_TAGS"} \
    "$image" "$goos" "$goarch"

  local out="bin/${APP_NAME}-${goos}-${goarch}${ext}"
  [ -f "$out" ] || {
    echo "错误：未找到构建产物 $out" >&2
    return 1
  }
  mv "$out" "${DIST_DIR}/"
  # 清理中间物：Windows 资源文件；darwin 的 Zig 交叉链接会在项目根留下 `-.o` 空文件
  rm -f wails_windows_*.syso ./-.o
  echo "==> 产出 ${DIST_DIR}/$(basename "$out") ($(du -h "${DIST_DIR}/$(basename "$out")" | cut -f1))"
}

for target in "${targets[@]}"; do
  if [[ "$target" != */* ]]; then
    echo "错误：目标格式应为 os/arch，例如 windows/amd64，收到：$target" >&2
    exit 1
  fi
  build_one "$target"
done

echo
echo "全部完成，产物位于 ${DIST_DIR}/："
ls -lh "$DIST_DIR"
