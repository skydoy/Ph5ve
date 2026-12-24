# Ph5ve for Linux

**EN** · [PT](#pt) · [DE](#de)

## EN

Linux binaries are built by `./build/build.sh linux-amd64,linux-arm64,linux-arm` from the repo root. `instalar.sh` installs `ph5ve` as a systemd service in `/opt/ph5ve`:

```bash
cd platform/linux
sudo ./instalar.sh ./ph5ve        # or: sudo ./instalar.sh ../../dist/linux-amd64/ph5ve
```

It copies the binary and `ph5ve.service`, grants `cap_net_bind_service` so ports 53/443 work without root, enables and starts the unit. The unit runs `ph5ve -mode offline`; edit `ExecStart` in `ph5ve.service` (for example `-mode firewall`) and run `sudo systemctl daemon-reload && sudo systemctl restart ph5ve` to change it.

- Panel: `http://<machine-ip>:8080/` — OpenNP: `http://<machine-ip>:8080/np/`
- Logs: `journalctl -u ph5ve -f` — stop: `sudo systemctl stop ph5ve`

**Gateway mode:** to force all PS5 traffic (DNS, HTTP, HTTPS, QUIC drop) through this machine with nftables, see [`gateway/README.md`](gateway/README.md) (`sudo ./gateway/ph5ve-gateway.sh setup --ps5 <IPv4> --policy closed|open`). Not available on Windows/macOS.

## PT

Os binários Linux são compilados com `./build/build.sh linux-amd64,linux-arm64,linux-arm` na raiz do repo. O `instalar.sh` instala o `ph5ve` como serviço systemd em `/opt/ph5ve`:

```bash
cd platform/linux
sudo ./instalar.sh ./ph5ve        # ou: sudo ./instalar.sh ../../dist/linux-amd64/ph5ve
```

Copia o binário e o `ph5ve.service`, dá `cap_net_bind_service` para as portas 53/443 funcionarem sem root, ativa e arranca a unidade. A unidade corre `ph5ve -mode offline`; edita o `ExecStart` em `ph5ve.service` (por exemplo `-mode firewall`) e corre `sudo systemctl daemon-reload && sudo systemctl restart ph5ve` para mudar.

- Painel: `http://<ip-da-máquina>:8080/` — OpenNP: `http://<ip-da-máquina>:8080/np/`
- Logs: `journalctl -u ph5ve -f` — parar: `sudo systemctl stop ph5ve`

**Modo gateway:** para forçar todo o tráfego da PS5 (DNS, HTTP, HTTPS, descarte de QUIC) por esta máquina com nftables, vê [`gateway/README.md`](gateway/README.md) (`sudo ./gateway/ph5ve-gateway.sh setup --ps5 <IPv4> --policy closed|open`). Não existe em Windows/macOS.

## DE

Linux-Binaries werden im Repo-Root mit `./build/build.sh linux-amd64,linux-arm64,linux-arm` gebaut. `instalar.sh` installiert `ph5ve` als systemd-Service unter `/opt/ph5ve`:

```bash
cd platform/linux
sudo ./instalar.sh ./ph5ve        # oder: sudo ./instalar.sh ../../dist/linux-amd64/ph5ve
```

Es kopiert Binary und `ph5ve.service`, setzt `cap_net_bind_service` damit Ports 53/443 ohne root funktionieren, aktiviert und startet die Unit. Die Unit startet `ph5ve -mode offline`; `ExecStart` in `ph5ve.service` anpassen (z. B. `-mode firewall`) und `sudo systemctl daemon-reload && sudo systemctl restart ph5ve` ausführen.

- Panel: `http://<Rechner-IP>:8080/` — OpenNP: `http://<Rechner-IP>:8080/np/`
- Logs: `journalctl -u ph5ve -f` — stoppen: `sudo systemctl stop ph5ve`

**Gateway-Modus:** um den gesamten PS5-Verkehr (DNS, HTTP, HTTPS, QUIC-Drop) per nftables durch diesen Rechner zu zwingen, siehe [`gateway/README.md`](gateway/README.md) (`sudo ./gateway/ph5ve-gateway.sh setup --ps5 <IPv4> --policy closed|open`). Unter Windows/macOS nicht verfügbar.
