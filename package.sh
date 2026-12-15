set -eu
mkdir -p dist
makensis -WX installer/DeskTV.nsi
portable=DeskTV-0.1.0-portable.zip
rm -f "dist/$portable"
zip -q -X "dist/$portable" DeskTV.exe Live.exe PC.exe TV.exe README.md LICENSE Licenses.txt
cd dist
sha256sum DeskTV-Setup-0.1.0-x64.exe "$portable" > SHA256SUMS.txt
sha256sum -c SHA256SUMS.txt
