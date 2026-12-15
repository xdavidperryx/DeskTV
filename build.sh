set -eu
export GO111MODULE=on
export GOFLAGS=-buildvcs=false
go test -v wizard.go wizard_test.go controller.go controller_test.go hotkeys.go hotkeys_test.go logic.go logic_test.go retry.go retry_test.go shade.go shade_test.go toggle.go remote.go wake.go remote_test.go
export GOOS=windows GOARCH=amd64
rsrc -arch amd64 -ico PC.ico,TV.ico -o icon.syso
go vet .
go build -trimpath -ldflags="-s -w -H windowsgui" -o DeskTV.exe .
cp DeskTV.exe Live.exe
cp DeskTV.exe PC.exe
rsrc -arch amd64 -ico TV.ico,PC.ico -o icon.syso
go build -trimpath -ldflags="-s -w -H windowsgui" -o TV.exe .
rm icon.syso
