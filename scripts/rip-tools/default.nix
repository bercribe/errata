{
  coreutils,
  fd,
  ffmpeg-headless,
  ffsubsync,
  findutils,
  fzf,
  handbrake,
  jq,
  lib,
  linkFarm,
  makemkv,
  symlinkJoin,
  systemd,
  writeShellApplication,
  writeText,
  xdg-utils,
}: let
  subLangs = ["eng" "jpn" "chi" "zho"];
  hbLangs = {
    English = ["eng"];
    Chinese = ["chi" "eng"];
    Japanese = ["jpn" "eng"];
  };

  hbTemplate = lib.importJSON ./templates/handbrake-HQ_1080p30_Surround.json;
  mkHbConf = label: audio: let
    name = "HQ 1080p30 Surround (${label})";
    preset =
      builtins.head hbTemplate.PresetList
      // {
        PresetName = name;
        AudioLanguageList = audio;
      };
  in {
    name = "${name}.json";
    path =
      writeText "${name}.json"
      (builtins.toJSON (hbTemplate // {PresetList = [preset];}));
  };
  hbConfs =
    linkFarm "handbrake-configs"
    (lib.mapAttrsToList mkHbConf hbLangs);

  mkScript = name: runtimeInputs:
    writeShellApplication {
      inherit name runtimeInputs;
      text = builtins.readFile ./scripts/${name}.sh;
      runtimeEnv = {
        RIP_HB_CONFS = "${hbConfs}";
        RIP_SUB_LANGS = builtins.concatStringsSep "|" subLangs;
      };
    };

  scripts = builtins.mapAttrs mkScript {
    align-subs = [
      fd
      ffsubsync
      fzf
    ];
    extract-subs = [
      ffmpeg-headless
      findutils
    ];
    transcode-mkv = [
      coreutils
      fzf
      handbrake
      jq
    ];
  };

  rip-dvd = writeShellApplication {
    name = "rip-dvd";
    runtimeInputs =
      [
        coreutils
        systemd
        makemkv
        xdg-utils
      ]
      ++ builtins.attrValues scripts;
    text = builtins.readFile ./rip-dvd.sh;
  };
in
  symlinkJoin {
    name = "rip-tools";
    paths = [rip-dvd] ++ builtins.attrValues scripts;
    meta.mainProgram = "rip-dvd";
  }
