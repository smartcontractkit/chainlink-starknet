{
  stdenv,
  pkgs,
  lib,
  scriptDir,
}: let
  go = pkgs.go_1_27;

  helm = pkgs.kubernetes-helm.overrideAttrs (_old: {
    doCheck = false;
  });

  mkShell' = pkgs.mkShell.override {
    stdenv = pkgs.clangStdenv;
  };

  # This nixpkgs' buildGoModule builds with go1.26, and golangci-lint refuses to
  # target the go1.27.5 modules when built with an older Go. Use the official
  # 2.15.0 release binary (built with go1.27) instead.
  golangciLintPlatforms = {
    aarch64-darwin = "darwin-arm64";
    x86_64-linux = "linux-amd64";
    aarch64-linux = "linux-arm64";
  };
  golangciLintHashes = {
    darwin-arm64 = "sha256-0eQJSBqMqEbEvJfngetcsb1cIzU6Czl3ocvaGxtkR9U=";
    linux-amd64 = "sha256-m3/mpr9jNLmN7PjYaxFBXqeImv2r3RlZ/c4jryqevOo=";
    linux-arm64 = "sha256-tNjxcGizXuYGDML2mhb7SHQNcG+7qBZhwxhknBFKaZg=";
  };
  custom-golangci-lint = let
    version = "2.15.0";
    platform = golangciLintPlatforms.${pkgs.stdenv.hostPlatform.system};
  in
    pkgs.stdenvNoCC.mkDerivation {
      pname = "golangci-lint";
      inherit version;
      src = pkgs.fetchurl {
        url = "https://github.com/golangci/golangci-lint/releases/download/v${version}/golangci-lint-${version}-${platform}.tar.gz";
        hash = golangciLintHashes.${platform};
      };
      dontStrip = true;
      installPhase = ''
        mkdir -p $out/bin
        cp ./golangci-lint $out/bin/
      '';
    };
in
  mkShell' {
    buildInputs = [
      pkgs.zizmor
    ];

    nativeBuildInputs =
      [
        stdenv.cc.cc.lib
        (pkgs.rust-bin.stable.latest.default.override {extensions = ["rust-src"];})
        pkgs.nodejs_22
        (pkgs.yarn.override {nodejs = pkgs.nodejs_22;})
        pkgs.typescript
        pkgs.typescript-language-server
        pkgs.python3
        pkgs.python311Packages.ledgerwallet
        go
        pkgs.gopls
        pkgs.delve
        custom-golangci-lint
        pkgs.gotools
        pkgs.kubectl
        helm
        pkgs.postgresql_15
      ]
      ++ pkgs.lib.optionals pkgs.stdenv.isLinux [
        pkgs.libudev-zero
        pkgs.libusb1
      ];

    LD_LIBRARY_PATH = pkgs.lib.makeLibraryPath [pkgs.zlib stdenv.cc.cc.lib];

    GOROOT = "${go}/share/go";
    CGO_ENABLED = 1;
    HELM_REPOSITORY_CONFIG = "${scriptDir}/.helm-repositories.yaml";

    shellHook = ''
      helm repo update > /dev/null
      export GOBIN=$HOME/.nix-go/bin
      mkdir -p $GOBIN
      export PATH=$GOBIN:$PATH
      go install github.com/smartcontractkit/chainlink-testing-framework/tools/gotestloghelper@latest
    '';
  }
