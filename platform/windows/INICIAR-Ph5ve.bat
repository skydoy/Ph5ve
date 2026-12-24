@echo off
setlocal
cd /d "%~dp0"

if not exist "ph5ve.exe" (
  echo [erro] ph5ve.exe nao esta nesta pasta.
  pause
  exit /b 1
)

net session >nul 2>&1
if %errorlevel%==0 (
  "ph5ve.exe" %*
  pause
  exit /b %errorlevel%
)

echo A pedir permissoes de administrador para usar as portas 53 e 443...
powershell -NoProfile -ExecutionPolicy Bypass -Command "Start-Process -FilePath '%cd%\ph5ve.exe' -ArgumentList '%*' -Verb RunAs"
if errorlevel 1 (
  echo.
  echo Nao foi possivel abrir como administrador.
  echo Clica com o botao direito neste ficheiro e escolhe "Executar como administrador".
  echo.
  echo Alternativa sem administrador ^(usa a PS5 em https://IP:8443 e exporta o firewall para o router^):
  echo   ph5ve.exe -dns-port 5353 -https-port 8443 -http-port 0
  pause
  exit /b 1
)
exit /b 0
