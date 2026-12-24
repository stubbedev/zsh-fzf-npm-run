{
  perSystem = { config, inputs', lib, pkgs, ... }:
    let
      npm-run-comp = config.packages.npm-run-comp;
    in
    {
      packages = {
        npm-run-comp = (pkgs.buildGoModule.override { go = inputs'.devtools.packages.go; }) {
          pname = "npm-run-comp";
          version = lib.strings.trim (builtins.readFile ../VERSION);

          src = lib.fileset.toSource {
            root = ../.;
            fileset = lib.fileset.difference (lib.fileset.gitTracked ../.) (
              lib.fileset.unions [
                ../flake.nix
                ../flake.lock
                ../nix
              ]
            );
          };

          vendorHash = null;

          subPackages = [ "cmd/npm-run-comp" ];

          env.CGO_ENABLED = 0;

          ldflags = [ "-s" "-w" ];

          doCheck = true;

          meta = {
            description = "Completion engine for zsh-fzf-npm-run";
            homepage = "https://github.com/stubbedev/zsh-fzf-npm-run";
            license = lib.licenses.mit;
            mainProgram = "npm-run-comp";
            platforms = lib.platforms.unix;
          };
        };
        default = npm-run-comp;
      };

      apps.default = {
        type = "app";
        program = lib.getExe npm-run-comp;
      };

      checks.build = npm-run-comp;
    };
}
