src=$(tmux display -p '#{pane_id}')
cur_win=$(tmux display -p -t "$src" '#{window_id}')
tab=$'\t'

target=$(
    {
        tmux list-windows -a -F "#{window_id}$tab#{session_name}:#{window_index}  #{window_name}  (#{window_panes} panes)" |
            awk -F'\t' -v w="$cur_win" '$1 != w'
        tmux list-sessions -F "#{session_name}:$tab#{session_name}:  [new window]"
    } | fzf --delimiter='\t' --with-nth=2 --prompt='move pane to> ' \
        --preview='tmux capture-pane -ep -t {1}' | cut -f1
) || true

[ -z "$target" ] && exit 0
case $target in
    *:) tmux break-pane -s "$src" -t "$target" ;;
    *) tmux join-pane -s "$src" -t "$target" ;;
esac
tmux switch-client -t "$src"
