{
  description = "Hushbang: self-hosted !bang redirects, DuckDuckGo style";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";

  outputs = { self, nixpkgs }:
  let
    system = "x86_64-linux";
    pkgs = nixpkgs.legacyPackages.${system};
    inherit (pkgs) lib;

    # Each build also runs the tests of the package it builds.
    build = { pname, subPackage, files }: pkgs.buildGoModule {
      inherit pname;
      version = "0.1.0";
      src = lib.fileset.toSource {
        root = ./.;
        fileset = lib.fileset.unions ([ ./go.mod ] ++ files);
      };
      vendorHash = null; # standard library only
      subPackages = [ subPackage ];
      env.CGO_ENABLED = 0;
      ldflags = [ "-s" "-w" ];
      meta.mainProgram = pname;
    };
  in {
    packages.${system} = rec {
      hushbang = build {
        pname = "hushbang";
        subPackage = ".";
        files = [
          (lib.fileset.fileFilter (f: f.hasExt "go") ./.)
          ./bangs.json
          ./index.html
        ];
      };
      default = hushbang;

      # `nix run .#update-bangs`, from the checkout: refreshes bangs.json and
      # commits it, alone. It never pushes.
      update-bangs = pkgs.writeShellApplication {
        name = "update-bangs";
        runtimeInputs = [ pkgs.git ];
        text = ''
          cd "$(git rev-parse --show-toplevel)"
          if [ ! -f cmd/update-bangs/main.go ]; then
            echo "update-bangs: run it from the hushbang checkout" >&2
            exit 1
          fi
          ${lib.getExe (build {
            pname = "update-bangs";
            subPackage = "cmd/update-bangs";
            files = [ ./cmd/update-bangs ];
          })} bangs.json
          git add bangs.json
          if git diff --cached --quiet -- bangs.json; then
            echo "bangs.json is already current"
          else
            git commit -m "bangs: refresh the list from DuckDuckGo" -- bangs.json
          fi
        '';
      };
    };

    nixosModules.default = import ./nix/module.nix self;

    checks.${system} = {
      inherit (self.packages.${system}) hushbang update-bangs;
      vm = import ./nix/vm-test.nix { inherit pkgs self; };
    };

    devShells.${system}.default = pkgs.mkShell { packages = [ pkgs.go ]; };
  };
}
