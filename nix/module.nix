self:
{ config, lib, pkgs, ... }:

let
  cfg = config.services.hushbang;
in
{
  options.services.hushbang = {
    enable = lib.mkEnableOption "Hushbang, self-hosted !bang redirects";

    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.hushbang;
      defaultText = lib.literalExpression "hushbang.packages.\${system}.hushbang";
      description = "The hushbang package to run.";
    };

    port = lib.mkOption {
      type = lib.types.port;
      default = 8092;
      description = ''
        HTTP port, on every interface. The module doesn't open the firewall:
        what may reach the port is the host's decision.
      '';
    };

    fallbackUrl = lib.mkOption {
      type = lib.types.str;
      default = "https://duckduckgo.com/?q={{{s}}}";
      example = "https://www.startpage.com/do/search?q={{{s}}}";
      description = "Where a query without a known bang goes. `{{{s}}}` is replaced by the query.";
    };
  };

  config = lib.mkIf cfg.enable {
    systemd.services.hushbang = {
      description = "Hushbang (!bang redirects)";
      wantedBy = [ "multi-user.target" ];
      after = [ "network.target" ];
      serviceConfig = {
        # Percent signs are systemd specifiers, hence the doubling.
        ExecStart = lib.replaceStrings [ "%" ] [ "%%" ] (lib.escapeShellArgs [
          (lib.getExe cfg.package)
          "-listen" ":${toString cfg.port}"
          "-fallback" cfg.fallbackUrl
        ]);
        Restart = "on-failure";

        # It answers HTTP from memory: no files, no privileges, no other sockets.
        DynamicUser = true;
        CapabilityBoundingSet = "";
        LockPersonality = true;
        MemoryDenyWriteExecute = true;
        PrivateDevices = true;
        ProtectClock = true;
        ProtectControlGroups = true;
        ProtectHome = true;
        ProtectHostname = true;
        ProtectKernelLogs = true;
        ProtectKernelModules = true;
        ProtectKernelTunables = true;
        ProtectProc = "invisible";
        RestrictAddressFamilies = [ "AF_INET" "AF_INET6" ];
        RestrictNamespaces = true;
        RestrictRealtime = true;
        SystemCallArchitectures = "native";
        SystemCallFilter = [ "@system-service" "~@privileged @resources" ];
        UMask = "0077";
      };
    };
  };
}
