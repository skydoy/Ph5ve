Ph5ve - Windows
====================

1. Faz duplo clique em INICIAR-Ph5ve.bat e aceita o pedido de administrador
   (necessario para usar as portas 53/DNS e 443/HTTPS).
2. A janela preta mostra o IP desta maquina e as instrucoes. O painel abre em:
   http://localhost:8080/
3. Na PS5: Definicoes > Rede > Configurar ligacao a Internet > editar a ligacao
   > DNS primario = o IP mostrado | DNS secundario = vazio
   > depois: Definicoes > Guia do Utilizador (o jailbreak abre sozinho).
4. Depois do jailbreak, restaura o DNS da PS5 (ou usa o modo firewall).

Modos
-----
- offline  (por omissao): a PS5 so fala com este PC; sem internet nem atualizacoes.
- firewall: a PS5 mantem internet (PSN, jogos), mas os servidores de atualizacao
  de firmware ficam bloqueados (NXDOMAIN).

Para arrancar em modo firewall:
  INICIAR-Ph5ve.bat -mode firewall

Alternativa sem administrador (portas altas):
  ph5ve.exe -dns-port 5353 -https-port 8443 -http-port 0
  Na PS5 abre https://IP_DO_PC:8443/ (aceita o aviso de certificado).
  Para o bloqueio de atualizacoes usa os ficheiros do painel ("Firewall para
  router") no teu router/Pi-hole/AdGuard.

Paineis e rede comunitaria
--------------------------
- Painel: http://localhost:8080/
- OpenNP (Play-Mesh, rede comunitaria): http://localhost:8080/np/
- Exportacoes: dnsmasq.conf, AdGuard Home, hosts/Pi-hole, TV LG

Desligar: fecha a janela preta (Ctrl+C) ou termina o processo ph5ve.exe.

Aviso: so para consolas que sejam tuas. Nao atualizes o firmware da PS5.
