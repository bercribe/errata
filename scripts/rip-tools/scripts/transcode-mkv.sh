shopt -s nullglob

videoDir=${1:?Provide a video directory}
configDir=${RIP_HB_CONFS:?}

configPath=$(printf '%s\n' "$configDir"/*.json |
    fzf --prompt "handbrake config: " --delimiter / --with-nth -1)
configName=$(jq -r '.PresetList[0].PresetName' "$configPath")

cd "$videoDir" || return

for f in *.mkv; do
    HandBrakeCLI -i "$f" -o "${f%.*}.mp4" \
        --preset-import-file "$configPath" --preset "$configName" </dev/null
done
