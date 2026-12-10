{
  coreutils,
  fzf,
  gawk,
  writeShellApplication,
}:
writeShellApplication {
  name = "tmp";
  runtimeInputs = [coreutils fzf gawk];
  text = builtins.readFile ./tmp.sh;
}
