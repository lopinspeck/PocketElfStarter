#!/usr/bin/env bash
# macOS 專案啟動器。開發工具只裝在這一份專案的 .tools。
set -euo pipefail
cd "$(dirname "$0")"
root="$(pwd -P)"
app="$root/build/bin/PocketElfStarter.app"
tools="$root/.tools"
mode="${1:-run}"
case "$mode" in
  run|--build|--check|--setup) ;;
  *) echo '用法：bash Start.sh [--check | --setup | --build]' >&2; exit 2 ;;
esac
[[ "$(uname -s)" == Darwin ]] || { echo '這份啟動器適用於 macOS。Windows 請使用 Start.ps1。' >&2; exit 1; }
if [[ "$mode" == run && -x "$app/Contents/MacOS/PocketElfStarter" ]]; then
  exec open "$app"
fi
export PATH="$tools/bin:$tools/go/bin:$tools/node/bin:$PATH"
export GOTOOLCHAIN=local
if [[ -x "$tools/go/bin/go" ]]; then export GOROOT="$tools/go"; fi

meets_version() {
  awk -v current="$1" -v minimum="$2" 'BEGIN{
    split(current,a,"."); split(minimum,b,".")
    for (i=1;i<=3;i++) if (a[i]+0!=b[i]+0) exit (a[i]+0<b[i]+0)
    exit 0
  }'
}
check_go() {
  command -v go >/dev/null && meets_version "$(go env GOVERSION | sed 's/^go//')" 1.27.5
}
check_node() {
  command -v node >/dev/null && command -v npm >/dev/null && meets_version "$(node -p 'process.versions.node')" 22.12.0 && npm --version >/dev/null
}
locate_wails() {
  if command -v wails >/dev/null; then command -v wails
  elif [[ -x "$(go env GOPATH)/bin/wails" ]]; then echo "$(go env GOPATH)/bin/wails"
  else return 1; fi
}
install_archive() {
  local name="$1" url="$2" expected="$3"
  if [[ -e "$tools/$name" ]]; then
    echo "請檢查 .tools/$name，已有內容，未覆蓋。" >&2
    exit 1
  fi
  echo "正在下載 $name 到專案內的 .tools。"
  curl -fsSL --retry 3 -o "$scratch/$name.tar.gz" "$url"
  echo "$expected  $scratch/$name.tar.gz" | shasum -a 256 --check
  mkdir "$scratch/$name"
  tar -xzf "$scratch/$name.tar.gz" -C "$scratch/$name" --strip-components=1
  mv "$scratch/$name" "$tools/$name"
}
if [[ "$mode" == --setup ]]; then
  mkdir -p "$tools/bin"
  scratch="$(mktemp -d "$tools/install.XXXXXXXX")"
  trap 'rm -rf "$scratch"' EXIT
  case "$(uname -m)" in
    arm64)
      go_arch=arm64; node_arch=arm64
      go_hash=fc3e42ad253316ca380b8c79650e5949a2070035240bcba14020400eef19d2b0
      node_hash=5ed4db0fcf1eaf84d91ad12462631d73bf4576c1377e192d222e48026a902640 ;;
    x86_64)
      go_arch=amd64; node_arch=x64
      go_hash=830cfc7aa9cac957f03908131bee2a0e0e5d5b22f1596e2b5dcdd8740e1ee597
      node_hash=5ea50c9d6dea3dfa3abb66b2656f7a4e1c8cef23432b558d45fb538c7b5dedce ;;
    *) echo '需要 Apple Silicon 或 Intel Mac。' >&2; exit 1 ;;
  esac
  if ! check_go; then
    install_archive go "https://go.dev/dl/go1.27.5.darwin-$go_arch.tar.gz" "$go_hash"
    export GOROOT="$tools/go"
    hash -r
  fi
  if ! check_node; then
    install_archive node "https://nodejs.org/dist/v22.22.0/node-v22.22.0-darwin-$node_arch.tar.gz" "$node_hash"
    hash -r
  fi
  if ! locate_wails >/dev/null; then
    GOBIN="$tools/bin" go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4
  fi
fi
missing=0
check_go || { echo '需要 Go 1.27.5 以上。'; missing=1; }
check_node || { echo '需要 Node.js 22.12 以上與 npm。'; missing=1; }
if ! wails_cli="$(locate_wails 2>/dev/null)"; then echo '需要 Wails v2 CLI。'; missing=1; fi
if [[ "$missing" -ne 0 ]]; then echo '請執行 bash Start.sh --setup 準備缺少的工具。'; exit 1; fi
xcrun --find clang >/dev/null 2>&1 && xcrun --sdk macosx --show-sdk-path >/dev/null 2>&1 || {
  echo '請先透過 xcode-select --install 安裝 Apple 命令列工具。' >&2; exit 1;
}
echo "$(go version)　Node.js $(node -v)　npm $(npm -v)　Wails $("$wails_cli" version | head -1)"
if [[ "$mode" == --setup || "$mode" == --check ]]; then exit 0; fi
# Codex 的工作區可能只能讀取家目錄中的編譯快取。
cache="$(go env GOCACHE)"
if [[ -d "$cache" && ! -w "$cache" ]]; then
  export GOCACHE="$tools/go-cache"
fi
(
  cd frontend
  stamp=node_modules/.starter-lock.sha256
  digest="$(shasum -a 256 package-lock.json | cut -d' ' -f1)"
  if [[ ! -x node_modules/.bin/vite || ! -f "$stamp" || "$(cat "$stamp")" != "$digest" ]]; then
    npm ci --no-audit --no-fund
    echo "$digest" > "$stamp"
  fi
  npm run build
  npm test
)
go test -mod=readonly ./...
export CGO_CFLAGS="-mmacosx-version-min=13.0" CGO_LDFLAGS="-mmacosx-version-min=13.0"
if sysctl kern.osproductversion >/dev/null 2>&1 && sysctl kern.osversion >/dev/null 2>&1; then
  "$wails_cli" build -m -nosyncgomod -s -skipbindings -trimpath
else
  # Wails CLI 先讀這兩個 sysctl 值。受限環境下用同一份 Go 程式、資產和版本資料建置。
  echo '目前環境無法讀取系統版本，改用 Go 和 macOS 內建工具建立同一份桌面程式。'
  mkdir -p build/bin
  stage="$(mktemp -d "$root/build/bin/.bundle.XXXXXXXX")"
  trap 'rm -rf "$stage"' EXIT
  bundle="$stage/PocketElfStarter.app"
  contents="$bundle/Contents"
  mkdir -p "$contents/MacOS" "$contents/Resources"
  CGO_ENABLED=1 go build -mod=readonly -buildvcs=false -trimpath -tags desktop,production \
    -ldflags '-w -s' -o "$contents/MacOS/PocketElfStarter" .
  go run -mod=readonly build/darwin/render.go > "$contents/Info.plist"
  plutil -lint "$contents/Info.plist"
  sips -s format icns build/appicon.png --out "$contents/Resources/iconfile.icns" >/dev/null
  codesign --force --sign - "$bundle"
  codesign --verify --strict "$bundle"
  "$contents/MacOS/PocketElfStarter" --check
  if [[ -e "$app" ]]; then mv "$app" "$stage/previous.app"; fi
  if ! mv "$bundle" "$app"; then
    if [[ -e "$stage/previous.app" ]]; then mv "$stage/previous.app" "$app"; fi
    exit 1
  fi
fi
"$app/Contents/MacOS/PocketElfStarter" --check
if [[ ! -e "$root/PocketElfStarter.app" && ! -L "$root/PocketElfStarter.app" ]]; then
  ln -s build/bin/PocketElfStarter.app "$root/PocketElfStarter.app"
fi
echo '已完成建置，可開啟 PocketElfStarter.app。'
if [[ "$mode" == run ]]; then open "$app"; fi
