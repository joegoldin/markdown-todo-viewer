{
  description = "Live Markdown checklist viewer";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
  outputs =
    { self, nixpkgs, ... }:
    let
      each = nixpkgs.lib.genAttrs [
        "aarch64-darwin"
        "x86_64-darwin"
        "aarch64-linux"
        "x86_64-linux"
      ];
    in
    {
      checks = each (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          terminal =
            pkgs.runCommand "markdown-todo-viewer-terminal"
              {
                nativeBuildInputs = [
                  pkgs.python3
                  pkgs.tmux
                ];
              }
              ''
                export HOME="$TMPDIR"
                python3 ${./tests/terminal.py} ${self.packages.${system}.default}/bin/checklist-view
                touch "$out"
              '';
        }
      );
      packages = each (
        system:
        let
          package = nixpkgs.legacyPackages.${system}.callPackage ./package.nix { };
        in
        {
          default = package;
          markdown-todo-viewer = package;
        }
      );
    };
}
