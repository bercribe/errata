shopt -s nullglob
cd "${1:?Provide a video directory}" || return
subDir=$(fd --type dir | fzf --prompt "sub dir: ")

for f in *.mkv; do
    base=${f%.*}
    for sub in "${subDir%/}/$base".*srt; do
        ffs "$f" -i "$sub" -o "${sub##*/}" </dev/null
    done
done
