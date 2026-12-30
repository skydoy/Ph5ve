Ph5ve - Windows
================

1. Double-click START-Ph5ve.bat and accept the administrator prompt
   (required for ports 53/DNS and 443/HTTPS).
2. The black window shows this machine's IP and instructions. The panel opens at:
   http://localhost:8080/
3. On PS5: Settings > Network > Settings > Set Up Internet Connection
   > choose your network > Advanced Settings
   > DNS = Manual | Primary DNS = the IP shown | Secondary DNS = empty
   > then: Settings > User's Guide, Health and Safety, and Other Information
   > User's Guide (the jailbreak opens automatically).
4. After the jailbreak, restore the PS5 DNS (or use firewall mode).

Modes
-----
- offline (default): the PS5 only talks to this PC; no internet and no updates.
- firewall: the PS5 keeps internet (PSN, games), but firmware update servers
  are blocked (NXDOMAIN).

To start in firewall mode:
  START-Ph5ve.bat -mode firewall

Alternative without admin (use PS5 at https://IP:8443 and export firewall rules for the router):
  ph5ve.exe -dns-port 5353 -https-port 8443 -http-port 0
