# wifi - control wifi
wifi_off() {
  if hash nmcli 2>/dev/null; then
    nmcli radio wifi off
  elif [[ "$(uname)" == 'Darwin' ]]; then
    networksetup -setairportpower en0 off
  else
    sudo rfkill block wifi
  fi
}

wifi_on() {
  if hash nmcli 2>/dev/null; then
    nmcli radio wifi on
  elif [[ "$(uname)" == 'Darwin' ]]; then
    networksetup -setairportpower en0 on
  else
    sudo rfkill unblock wifi
  fi
}

wifi_toggle() {
  wifi_off
  sleep 1
  wifi_on
}

require_nmcli() {
  hash nmcli 2>/dev/null || { echo 'wifi: this command needs nmcli' >&2; return 1; }
}

wifi_list() {
  require_nmcli || return
  nmcli device wifi list --rescan yes
}

wifi_pick() {
  local ssids
  ssids=$(nmcli --escape no -g SSID device wifi list --rescan yes | awk 'NF && !seen[$0]++')
  [[ -n $ssids ]] || { echo 'wifi: no networks found' >&2; return 1; }

  fzf --prompt='network> ' <<<"$ssids"
}

wifi_switch() {
  require_nmcli || return
  nmcli radio wifi on || return
  local ssid=$1
  if [[ -z $ssid ]]; then
    ssid=$(wifi_pick) || return
  fi
  nmcli --ask device wifi connect "$ssid" && return

  echo "Connection failed, rescanning..." >&2
  nmcli device wifi list --rescan yes >/dev/null || return
  nmcli --ask device wifi connect "$ssid"
}

help() {
  echo 'wifi off            turn off wifi'
  echo 'wifi on             turn on wifi'
  echo 'wifi toggle         turn off wifi, then on'
  echo 'wifi help           show this message'
  echo 'wifi list           list available networks'
  echo 'wifi switch [ssid]  connect to a network'
}

if [[ $# == 0 ]]; then
  help
  exit 0
fi

case "$1" in
  help)    help ;;
  off)     wifi_off ;;
  on)      wifi_on ;;
  toggle)  wifi_toggle ;;
  list)    wifi_list ;;
  switch)  wifi_switch "${2:-}" ;;
  *)       echo "unknown command: $1" >&2; exit 1 ;;
esac
