; VICTORIA Windows Setup.exe (Inno Setup 6)
; Build: iscc /DMyAppVersion=<version> windows\installer\Victoria.iss
; (build-release.ps1 passes /DMyAppVersion from the root VERSION file and
;  stages the full payload — app + .NET COM native lib — under
;  releases\windows\staging, which is the single install source below.)
#ifndef MyAppVersion
  #define MyAppVersion "1.0.0"
#endif
[Setup]
AppId={{7C9E5A21-3F64-4B8D-9A17-5E2C0D84F613}
AppName=VICTORIA
AppVersion={#MyAppVersion}
AppPublisher=VICTORIA
DefaultDirName={autopf}\VICTORIA
DefaultGroupName=VICTORIA
DisableProgramGroupPage=yes
PrivilegesRequired=admin
OutputDir=..\..\releases\windows
OutputBaseFilename=VICTORIA-Windows-v{#MyAppVersion}-Setup
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
; Sign with signtool in CI when a certificate secret is configured (never commit certs).

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; GroupDescription: "Shortcuts"; Flags: unchecked

[Files]
; Staged payload: Flutter runner output + published .NET COM native library
Source: "..\..\releases\windows\staging\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{group}\VICTORIA"; Filename: "{app}\victoria_windows.exe"
Name: "{autodesktop}\VICTORIA"; Filename: "{app}\victoria_windows.exe"; Tasks: desktopicon

[Run]
Filename: "{app}\victoria_windows.exe"; Description: "Launch VICTORIA"; Flags: nowait postinstall skipifsilent
