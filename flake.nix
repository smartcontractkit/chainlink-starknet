{
  description = "Starknet integration";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
    rust-overlay.url = "github:oxalica/rust-overlay";
  };

  outputs = inputs @ {
    self,
    nixpkgs,
    flake-utils,
    rust-overlay,
    ...
  }:
    flake-utils.lib.eachDefaultSystem (system: let
      # This nixpkgs has no go_1_27, and go_1_26 cannot build modules that
      # require go >= 1.27.5. Use the official 1.27.5 distribution until
      # nixpkgs catches up.
      goPlatforms = {
        aarch64-darwin = "darwin-arm64";
        x86_64-linux = "linux-amd64";
        aarch64-linux = "linux-arm64";
      };
      goHashes = {
        darwin-arm64 = "sha256-/D5CrSUzFso4C4x5ZQ5ZSaIHADUkC8uhQCBADu8Z0rA=";
        linux-amd64 = "sha256-F0so6u2rBO+YvxTuctJBItFPZvzeYYx2Aoth2fiP/5E=";
        linux-arm64 = "sha256-Zkbw/KQfiAkK7z67/CuTqAszwynxb4oUAwKAnuoOu9s=";
      };
      goOverlay = _final: prev: {
        go_1_27 = let
          platform = goPlatforms.${system};
        in
          prev.stdenvNoCC.mkDerivation {
            pname = "go";
            version = "1.27.5";
            src = prev.fetchurl {
              url = "https://go.dev/dl/go1.27.5.${platform}.tar.gz";
              hash = goHashes.${platform};
            };
            dontStrip = true;
            # Attributes buildGoModule reads from the go package.
            CGO_ENABLED = 1;
            installPhase = ''
              runHook preInstall
              mkdir -p $out/share
              cp -r . $out/share/go
              mkdir -p $out/bin
              ln -s $out/share/go/bin/go $out/bin/go
              ln -s $out/share/go/bin/gofmt $out/bin/gofmt
              runHook postInstall
            '';
          };
      };
      pkgs = import nixpkgs {
        inherit system;
        config = {
          permittedInsecurePackages = [
            "python3.11-ecdsa-0.19.1"
            "python3.11-ecdsa-0.19.2"
          ];
        };
        overlays = [rust-overlay.overlays.default goOverlay];
      };
      # Use interpolation, not toString. Newer Nix versions (for example 2.36) do
      # not copy the flake source to the store, and only interpolation forces the
      # copy. Without the copy, HELM_REPOSITORY_CONFIG points to a missing file.
      scriptDir = "${./.}";
    in {
      devShells = {
        default = pkgs.callPackage ./shell.nix {
          inherit pkgs scriptDir;
        };
        ci = pkgs.callPackage ./shell-ci.nix {
          inherit pkgs scriptDir;
        };
      };

      packages = {
        starknet-devnet = pkgs.stdenv.mkDerivation rec {
          name = "starknet-devnet";
          src = ./ops/scripts;
          installPhase = ''
            mkdir -p $out/bin
            cp $src/devnet-hardhat.sh $out/bin/${name}
            cp $src/devnet-hardhat-down.sh $out/bin/
            chmod +x $out/bin/${name}
          '';
        };

        starknet-devnet-down = pkgs.stdenv.mkDerivation rec {
          name = "starknet-devnet-down";
          src = ./ops/scripts;
          installPhase = ''
            mkdir -p $out/bin
            cp $src/devnet-hardhat-down.sh $out/bin/${name}
            chmod +x $out/bin/${name}
          '';
        };
      };

      formatter = pkgs.nixpkgs-fmt;
    });
}
