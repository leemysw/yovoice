; 由打包脚本传入版本、应用目录、输出文件名和经过签名校验的 WebView2 安装器。
; 完整安装包携带一个内核（CPU、CUDA 12.4 或 CUDA 13.3）；定义 AppOnly 时生成只含应用本体的更新包，
; 覆盖安装时保留已安装的内核。
#ifndef OutputName
  #define OutputName "yovoice-windows-x64-setup"
#endif
[Setup]
AppId=yovoice.Desktop
AppName=yovoice
AppVersion={#AppVersion}
DefaultDirName={localappdata}\Programs\yovoice
DefaultGroupName=yovoice
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0.17763
AppMutex=Local\VoiceWorkbench.Desktop
CloseApplications=yes
RestartApplications=no
OutputDir={#OutputDir}
OutputBaseFilename={#OutputName}
SetupIconFile=..\VoiceWorkbench\Resources\AppIcon.ico
UninstallDisplayIcon={app}\yovoice.exe
; 向导外观随编译器版本逐级启用，旧版 Inno Setup 仍能编译：
; 6.5.2 起用应用图标替换 Inno 自带的默认插图（插图由 scripts/desktop/installer-art.py 生成）；
; 6.6 起跟随系统深浅色，并换成 Windows 11 风格的控件；6.7 起去掉分隔线，底色与应用的纸色、墨色一致。
#if Ver >= EncodeVer(6, 7, 0)
WizardStyle=modern dynamic windows11 hidebevels
WizardBackColor=#F7F7F7
WizardBackColorDynamicDark=#0F0F11
#elif Ver >= EncodeVer(6, 6, 0)
WizardStyle=modern dynamic windows11
#else
WizardStyle=modern
#endif
#if Ver >= EncodeVer(6, 5, 2)
WizardImageFile=art\wizard-100.png,art\wizard-150.png,art\wizard-200.png
WizardSmallImageFile=art\wizard-small-100.png,art\wizard-small-150.png,art\wizard-small-200.png
#endif
Compression=lzma2
SolidCompression=yes

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; Flags: unchecked

#ifndef AppOnly
[InstallDelete]
; 不同内核的完整安装包可互相覆盖安装，先移除旧内核，避免混入其他构建的 DLL。
Type: filesandordirs; Name: "{app}\engine"
#endif

[InstallDelete]
; Kokoro 发音库改为随模型下载到数据目录，清除旧版本安装目录中的内置副本。
Type: filesandordirs; Name: "{app}\tools\kokoro"

[Files]
#ifdef DeltaFiles
#include DeltaFiles
#else
Source: "{#AppDir}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs
#endif
Source: "{#Bootstrapper}"; DestName: "MicrosoftEdgeWebView2Setup.exe"; Flags: dontcopy

[Icons]
Name: "{autoprograms}\yovoice"; Filename: "{app}\yovoice.exe"; WorkingDir: "{app}"
Name: "{autodesktop}\yovoice"; Filename: "{app}\yovoice.exe"; WorkingDir: "{app}"; Tasks: desktopicon

[Run]
Filename: "{app}\yovoice.exe"; Description: "Launch yovoice"; Flags: nowait postinstall skipifsilent

[Code]
#ifdef AppOnly
// 更新包不含内核，只能覆盖已有安装；首次安装需使用完整安装包。
function InitializeSetup(): Boolean;
begin
  Result := RegKeyExists(HKCU, 'Software\Microsoft\Windows\CurrentVersion\Uninstall\yovoice.Desktop_is1');
  if not Result then
    SuppressibleMsgBox('This update package requires an existing yovoice installation. Please download a full -setup.exe installer.', mbError, MB_OK, IDOK);
end;
#endif

function HasRuntime(Root: Integer): Boolean;
var
  Version: String;
begin
  Result := RegQueryStringValue(Root,
    'SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}', 'pv', Version)
    and (Version <> '') and (Version <> '0.0.0.0');
end;

function IsWebView2Installed(): Boolean;
begin
  Result := HasRuntime(HKLM32) or HasRuntime(HKLM64) or HasRuntime(HKCU);
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  ResultCode: Integer;
begin
  Result := '';
  if IsWebView2Installed() then Exit;
  ExtractTemporaryFile('MicrosoftEdgeWebView2Setup.exe');
  if not Exec(ExpandConstant('{tmp}\MicrosoftEdgeWebView2Setup.exe'), '/silent /install', '',
    SW_HIDE, ewWaitUntilTerminated, ResultCode) then
    Result := 'Unable to start WebView2 installation. Please install Microsoft WebView2 Runtime and retry.'
  else if not IsWebView2Installed() then
    Result := 'WebView2 installation failed. Please check your network connection and retry. Exit code: ' + IntToStr(ResultCode);
end;
// 卸载只移除安装文件，保留用户目录中的 .yovoice 数据。
