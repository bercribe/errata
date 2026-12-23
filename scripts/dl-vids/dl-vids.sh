videos=$(realpath "$1")
mkdir -p ~/Videos/yt-dlp
pushd ~/Videos/yt-dlp || return
systemd-inhibit --who="dl-vids" --why="downloading with yt-dlp" yt-dlp -a "$videos"
popd || return
