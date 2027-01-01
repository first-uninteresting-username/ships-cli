{pkgs, ...}: {
  packages = [pkgs.git];

  languages.go = {
    enable = true;

    # gopls 0.24.0 crashes on code actions in code that does not type-check yet.
    # Remove this override once nixpkgs ships gopls 0.25.0 or newer.
    lsp.package = pkgs.gopls.overrideAttrs (finalAttrs: _: {
      version = "0.25.0";
      src = pkgs.fetchFromGitHub {
        owner = "golang";
        repo = "tools";
        tag = "gopls/v${finalAttrs.version}";
        hash = "sha256-z6QXubvItVIIdcr6giC+LQyH6mNJ91NeBbefydFjM9w=";
      };
      vendorHash = "sha256-fPnB0e+WJRNpL3ue7tbMFwqT3tMOzISfxFurx3yUGUw=";
    });
  };

  # Claude Code in ~/Agents, so it does not load this repository's AGENTS.md and skills.
  scripts.cclaude.exec = ''
    cd "$HOME/Agents" && exec claude "$@"
  '';

  git-hooks.hooks = {
    check-added-large-files.enable = true;
    check-merge-conflicts.enable = true;
    detect-private-keys.enable = true;
    # Patches need their exact whitespace: blank context lines are a single space.
    end-of-file-fixer = {
      enable = true;
      excludes = ["devenv.lock" "\\.patch$"];
    };
    trim-trailing-whitespace = {
      enable = true;
      excludes = ["\\.patch$"];
    };
    check-json.enable = true;
    check-yaml.enable = true;
    alejandra.enable = true;

    # Go: formatting, then linting (golangci-lint includes go vet and staticcheck).
    gofmt.enable = true;
    golangci-lint.enable = true;
  };
}
