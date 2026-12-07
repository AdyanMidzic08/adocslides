#!/usr/bin/env bash
# Nimmt docs/demo.gif auf: Terminal (vhs) + Browser (playwright-cli), zusammengefügt mit ffmpeg.
# Braucht vhs, playwright-cli, ffmpeg und laufendes Docker. Aufruf aus dem Repo-Root: docs/demo.sh
set -euo pipefail

root="$(pwd)"
frames="$(mktemp -d)"
go build -o bin/adocslides .
vhs docs/demo.tape

# Server für den Browser-Teil im Demo-Projekt starten, das vhs angelegt hat
(cd ~/adocslides-demo && exec "$root/bin/adocslides" serve >/dev/null 2>&1) &
server=$!
trap 'kill $server 2>/dev/null; playwright-cli close >/dev/null 2>&1 || true' EXIT
until curl -s -o /dev/null http://localhost:8080/; do sleep 0.5; done

playwright-cli open >/dev/null
sed "s|FRAMES_DIR|$frames|" docs/demo-browser.js > "$frames/run.js"
playwright-cli run-code --filename="$frames/run.js" | grep -A3 "### Error" && exit 1

# Standbilder mit Anzeigedauer, dann Terminal + Browser zu einem GIF
cat > "$frames/list.txt" <<LIST
file '$frames/1.png'
duration 2
file '$frames/2.png'
duration 2
file '$frames/3.png'
duration 2
file '$frames/4.png'
duration 2.5
file '$frames/4.png'
LIST
ffmpeg -loglevel error -y -i docs/demo-terminal.gif -f concat -safe 0 -i "$frames/list.txt" -filter_complex \
  "[0:v]fps=10,scale=1100:600,setsar=1[a];[1:v]fps=10,scale=1100:600,setsar=1[b];[a][b]concat=n=2:v=1[v];[v]split[x][y];[x]palettegen[p];[y][p]paletteuse" \
  docs/demo.gif
rm -rf "$frames" docs/demo-terminal.gif
echo "docs/demo.gif written"
