# Usage: provide directory to rip videos to in first arg

if [ -z "${1-}" ]; then
    echo "Provide a path to rip to"
    exit 1
fi

videoDir=$1

# rip
mkdir -p "$videoDir"
systemd-inhibit --who="rip-dvd" --why="ripping media" makemkv
echo "Rename and cleanup..."
echo "Can use mkvtoolnix to split by chapters"
read -p "Jellyfin naming guide: https://jellyfin.org/docs/general/server/media/shows/" -r

# process mkv
systemd-inhibit --who="rip-dvd" --why="transcoding" "transcode-mkv" "$videoDir"
systemd-inhibit --who="rip-dvd" --why="extracting subs" "extract-subs" "$videoDir"
read -p "Rename and cleanup..." -r

# subs
xdg-open 'https://kitsunekko.net/dirlist.php?dir=subtitles%2Fjapanese%2F'
read -p "Download some subs..." -r _
systemd-inhibit --who="rip-dvd" --why="aligning subs" "align-subs" "$videoDir"

echo "Done!"
