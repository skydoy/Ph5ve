; Ph5ve - Windows installer (Inno Setup 6).
; Build with:  build\package.ps1 -Version <x.y.z>
; (which calls ISCC.exe /DMyAppVersion=<x.y.z> on this script)

#ifndef MyAppVersion
  #define MyAppVersion "0.0.0"
#endif
#define MyAppName "Ph5ve"
#define MyAppPublisher "Ph5ve"
#define MyAppExeName "ph5ve-tray.exe"

[Setup]
AppId={{9F5B5VE2-0000-4000-8000-0000000P5VE1}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
DefaultDirName={autopf}\Ph5ve
DefaultGroupName=Ph5ve
DisableProgramGroupPage=yes
; User-level install: no UAC prompt, autostart via HKCU.
PrivilegesRequired=lowest
SourceDir=..\..\..
OutputDir=dist\installers
OutputBaseFilename=Ph5ve-Setup-{#MyAppVersion}
SetupIconFile=build\assets\ph5ve.ico
UninstallDisplayIcon={app}\ph5ve.ico
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible

[Languages]
Name: "en"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; GroupDescription: "Shortcuts:"
Name: "startup"; Description: "Start Ph5ve when I sign in"; GroupDescription: "Startup:"

[Files]
Source: "dist\windows-amd64\ph5ve.exe";      DestDir: "{app}"; Flags: ignoreversion
Source: "dist\windows-amd64\ph5ve-tray.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "build\assets\ph5ve.ico";            DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\Ph5ve";           Filename: "{app}\ph5ve-tray.exe"; IconFilename: "{app}\ph5ve.ico"
Name: "{group}\Uninstall Ph5ve"; Filename: "{uninstallexe}"
Name: "{autodesktop}\Ph5ve";     Filename: "{app}\ph5ve-tray.exe"; IconFilename: "{app}\ph5ve.ico"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; \
  ValueName: "Ph5ve"; ValueData: """{app}\ph5ve-tray.exe"""; Flags: uninsdeletevalue; Tasks: startup

[Run]
Filename: "{app}\ph5ve-tray.exe"; Description: "Launch Ph5ve now"; Flags: nowait postinstall skipifsilent

[UninstallRun]
; Stop a running tray/daemon before removing files (ignore failure).
Filename: "{sys}\taskkill.exe"; Parameters: "/F /IM ph5ve-tray.exe /T"; Flags: runhidden; RunOnceId: "killtray"
Filename: "{sys}\taskkill.exe"; Parameters: "/F /IM ph5ve.exe /T";      Flags: runhidden; RunOnceId: "killdaemon"
