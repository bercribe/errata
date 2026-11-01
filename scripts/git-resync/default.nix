{
  git,
  openssh,
  writeShellApplication,
}:
writeShellApplication {
  name = "git-resync";
  runtimeInputs = [git openssh];
  text = builtins.readFile ./git-resync.sh;
}
