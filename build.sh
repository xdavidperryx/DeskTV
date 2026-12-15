set -eu
export GO111MODULE=on
export GOFLAGS=-buildvcs=false
go test -v wizard.go wizard_test.go controller.go controller_test.go hotkeys.go hotkeys_test.go logic.go logic_test.go retry.go retry_test.go shade.go shade_test.go toggle.go remote.go wake.go remote_test.go
export GOOS=windows GOARCH=amd64
trap 'rm -f icon.syso .desktv-res.json' EXIT
resources() {
  cat > .desktv-res.json <<EOF
{
  "RT_GROUP_ICON":{"#1":{"0000":"$1.ico"},"#10":{"0000":"$2.ico"}},
  "RT_VERSION":{"#1":{"0000":{
    "fixed":{"file_version":"0.1.0.0","product_version":"0.1.0.0","flags":"Prerelease"},
    "info":{"0409":{"FileDescription":"DeskTV display switcher","ProductName":"DeskTV","ProductVersion":"0.1.0","FileVersion":"0.1.0","LegalCopyright":"Copyright (c) 2026 xdavidperryx"}}
  }}}
}
EOF
  go-winres make --in .desktv-res.json --arch amd64 --no-suffix --out icon.syso
}
resources PC TV
go vet .
go build -trimpath -ldflags="-s -w -H windowsgui" -o DeskTV.exe .
cp DeskTV.exe Live.exe
cp DeskTV.exe PC.exe
resources TV PC
go build -trimpath -ldflags="-s -w -H windowsgui" -o TV.exe .
rm icon.syso
