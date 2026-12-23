{
  yt-dlp,
  writeShellApplication,
}:
writeShellApplication {
  name = "dl-vids";
  runtimeInputs = [yt-dlp];
  text = builtins.readFile ./dl-vids.sh;
}
