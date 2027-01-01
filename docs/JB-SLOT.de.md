[English](JB-SLOT.md) · [Português](JB-SLOT.pt.md) · **Deutsch**

# Der Jailbreak-Slot (`-jb-dir` / `-jb-url`)

Ph5ve liefert normalerweise die eingebettete **HenKatio**-Seite über den gehijackten HTTPS-Namen des Benutzerhandbuchs aus (DNS zeigt auf die Hive; TLS nutzt das eingebettete Zertifikat für diesen Namen). Der Jailbreak-Slot ersetzt diese Seite durch eine von dir gelieferte Seite oder wirkt als Reverse-Proxy für einen bestehenden externen Host über die Hive.

## Was die Flags tun

| Flag | Wirkung |
|---|---|
| `-jb-dir <Ordner>` | Liefert diesen statischen Ordner unter `/` aus statt der eingebetteten HenKatio-Seite. Er muss eine `index.html` enthalten; die übrigen Dateien kommen aus demselben Ordner. |
| `-jb-url <https://…>` | Wirkt als Reverse-Proxy für einen bestehenden externen Host-URL über die Hive, sodass die PS5 nur mit der Hive spricht. |

## Wann einsetzen

- **PS5 13.60** — die eingebettete Kette unterstützt **14.00, 14.10, 14.20, 14.22, 14.23, 14.40 und 14.42**; auf 13.60 protokolliert sie `Firmware X is not supported by HenKatio`, setzt `Unsupported firmware` und bricht ab.
- Jede andere Firmware außerhalb dieser fünf Versionen oder ein eigener Host, den du über den gehijackten Namen ausliefern willst.
- Auf 13.60 funktioniert alles andere in Ph5ve weiter: DNS-Hijack, HTTPS-Host, Update-Firewall, Hive Proxy und OpenNP.

## Host-Ordner vorbereiten

- `index.html` im Ordnerstamm samt Dateien, nur mit **relativen Links** (`./…`).
- Eine eigenständige statische Seite: kein Server-Code, keine absoluten Dateisystempfade.
- Fertiges Gerüst: `platform/ps5-1360/` (deinen Host nach `platform/ps5-1360/files/` legen).

## Beispiele

```powershell
ph5ve -mode firewall -jb-dir C:\caminho\para\o\teu\host-1360   # dein eigener Host-Ordner (index.html darin)
ph5ve -mode offline  -jb-dir platform\ps5-1360                 # Gerüst: Host in platform\ps5-1360\files\, /files/index.html auf der Seite öffnen
ph5ve -mode firewall -jb-url https://<host-1360-existente>     # Reverse-Proxy für einen bestehenden 13.60-Host-URL
```

`-jb-url` wird gerade in den Core eingebaut; falls es in deinem Build fehlt, nutze `-jb-dir`. Mit `-proxy-mode closed` (optional `-proxy-port 8088`) ist die Hive selbst immer erlaubt, sodass die PS5 die Seite über den Hive-Proxy laden kann.

## Sicherheitshinweise

- Ph5ve enthält **keinen** 13.60-Exploit; nutze nur Hosts/Ketten, denen du vertraust, und nur auf deiner eigenen Konsole.
- TLS nutzt weiterhin das eingebettete Zertifikat für die Adresse des Benutzerhandbuchs; `-jb-dir`/`-jb-url` ändern daran nichts.
- Siehe `platform/ps5-1360/` für die Gerüstseite und `docs/COMPATIBILITY*.md` für das 13.60-Urteil.
