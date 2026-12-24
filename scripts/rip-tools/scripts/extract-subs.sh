languages="(${RIP_SUB_LANGS:?})"
declare -A codecs
codecs[hdmv_pgs_subtitle]=sup
codecs[subrip]=srt

pushd "$1" || return

find ./*.mkv | while read -r f; do
    index=$(ffprobe -loglevel error -select_streams s -show_entries stream=index:stream=codec_name:stream_tags=language -of csv=p=0 "$f")
    for row in $index; do
        IFS=',' read -ra entries <<< "$row"
        index=${entries[0]}
        codec=${entries[1]}
        lang=${entries[2]}
        format=${codecs[$codec]}
        out=${f%.*}.$lang.$index.$format

        if [ -z "$format" ]; then
            echo "Unrecognized codec $codec on stream $index"
            continue
        fi

        if [[ ! "$lang" =~ $languages ]]; then
            echo "Skipping language $lang"
            continue
        fi

        ffmpeg -i "$f" -map "0:$index" -scodec copy "$out" -nostdin
    done
done

popd || return
