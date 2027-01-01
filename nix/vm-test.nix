# The module on a NixOS machine: it starts under its hardening, and answers
# over real HTTP.
{ pkgs, self }:

pkgs.testers.runNixOSTest {
  name = "hushbang";

  nodes.machine = {
    imports = [ self.nixosModules.default ];
    services.hushbang = {
      enable = true;
      # A percent escape, to check it survives systemd's specifiers.
      fallbackUrl = "https://search.test/?tag=a%20b&q={{{s}}}";
    };
  };

  testScript = ''
    import json

    def headers(path):
        return machine.succeed(f"curl -sS -D - -o /dev/null 'http://localhost:8092{path}'")

    machine.wait_for_unit("hushbang.service")
    machine.wait_for_open_port(8092)

    h = headers("/?q=!w+United+Nations")
    assert "302 Found" in h, h
    assert "Location: https://en.wikipedia.org/wiki/Special:Search?search=United%20Nations\r\n" in h, h
    assert "Referrer-Policy: same-origin\r\n" in h, h

    h = headers("/?q=foo")
    assert "Location: https://search.test/?tag=a%20b&q=foo\r\n" in h, h

    h = headers("/")
    assert "200 OK" in h and "Referrer-Policy: same-origin\r\n" in h, h

    out = json.loads(machine.succeed("curl -sS 'http://localhost:8092/api/resolve?q=!w+United+Nations'"))
    assert out == {"url": "https://en.wikipedia.org/wiki/Special:Search?search=United%20Nations"}, out
    assert "400 Bad Request" in headers("/api/resolve")

    machine.succeed("systemctl stop hushbang")
    assert machine.succeed("systemctl show -p Result --value hushbang").strip() == "success"
  '';
}
