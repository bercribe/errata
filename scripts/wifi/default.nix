{
  coreutils,
  fzf,
  gawk,
  lib,
  networkmanager,
  stdenv,
  util-linux,
  writeShellApplication,
}:
writeShellApplication {
  name = "wifi";
  runtimeInputs =
    [
      coreutils
    ]
    ++ lib.optionals stdenv.hostPlatform.isLinux [
      fzf
      gawk
      networkmanager
      util-linux
    ];
  text = builtins.readFile ./wifi.sh;
}
