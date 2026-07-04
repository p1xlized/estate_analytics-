{ pkgs, inputs, ... }: {
  packages = [
    pkgs.git
    inputs.gomod2nix.packages.${pkgs.system}.default
  ];

  languages.go = {
    enable = true;
    version = "1.26.3";
  };

    git-hooks.hooks = {
      govet = {
        enable = true;
        pass_filenames = false;
      };
      gotest.enable = true;
      golangci-lint = {
        enable = true;
        pass_filenames = false;
      };
    };

    outputs =
      let
        name = "my-app";
        version = "1.0.0";
      in
      { app = import ./default.nix { inherit pkgs name version; }; };

    # See full reference at https://devenv.sh/reference/options/
}
