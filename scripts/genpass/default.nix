{
  pwgen,
  writeShellApplication,
}:
writeShellApplication {
  name = "genpass";
  runtimeInputs = [pwgen];
  text = builtins.readFile ./genpass.sh;
}
