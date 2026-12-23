#define Version "0.3.0-preview.1"

[Setup]
AppId=Yoripane.Windows
AppName=Yoripane
AppVersion={#Version}
AppPublisher=Yoripane
DefaultDirName={autopf}\Yoripane
DisableDirPage=yes
DisableProgramGroupPage=yes
UsePreviousAppDir=no
UninstallDisplayIcon={app}\Yoripane.exe
OutputDir=..\scratch
OutputBaseFilename=Yoripane-{#Version}-Setup-x64
PrivilegesRequired=admin
ArchitecturesAllowed=x64
ArchitecturesInstallIn64BitMode=x64
MinVersion=10.0.22000
WizardStyle=modern
Compression=lzma2
ArchiveExtraction=full
AppMutex=Local\YoripaneResident
SetupMutex=YoripaneSetup
CloseApplications=no
RestartApplications=no

[Languages]
Name: "japanese"; MessagesFile: "compiler:Languages\Japanese.isl"

[Tasks]
Name: desktopicon; Description: "デスクトップにショートカットを作成"
Name: publicnet; Description: "Windows が「パブリック」と判定した信頼できる自宅 LAN でも許可する"; Flags: unchecked

[Files]
Source: "..\scratch\YoripaneInstalled.exe"; DestName: "Yoripane.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\scratch\THIRD-PARTY.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\README.ja.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "https://github.com/GyanD/codexffmpeg/releases/download/9.1/ffmpeg-9.1-essentials_build.zip"; DestName: "ffmpeg.zip"; DestDir: "{app}\tools"; Hash: "b9bbbb3acece000cbeec994f856649354e52c773807841e78908374b24d658fd"; ExternalSize: 119467219; Flags: external download extractarchive recursesubdirs ignoreversion
Source: "https://github.com/VirtualDrivers/Virtual-Display-Driver/releases/download/26.12.3/VirtualDisplayDriver-x64.Driver.Only.zip"; DestName: "vdd.zip"; DestDir: "{tmp}\driver"; Hash: "9238068c6288e05445381e7bfb111d71e1a554d44f5f9293d5156d181c83c066"; ExternalSize: 189381; Flags: external download extractarchive recursesubdirs ignoreversion; Check: NeedDriver
Source: "https://github.com/nefarius/nefcon/releases/download/v1.21.1/nefcon_v1.21.1.zip"; DestName: "nefcon.zip"; DestDir: "{tmp}\nef"; Hash: "28292f4b1417484db6ad23c47ffc18ea99d3de3bdb3bbbe60c8ed11703a3780a"; ExternalSize: 2752287; Flags: external download extractarchive recursesubdirs ignoreversion; Check: NeedDriver

[Icons]
Name: "{commonprograms}\Yoripane"; Filename: "{app}\Yoripane.exe"; WorkingDir: "{app}"
Name: "{commondesktop}\Yoripane"; Filename: "{app}\Yoripane.exe"; WorkingDir: "{app}"; Tasks: desktopicon

[Run]
Filename: "{app}\Yoripane.exe"; Description: "Yoripane を開いて QR コードを表示する"; Flags: postinstall nowait skipifsilent runasoriginaluser

[UninstallDelete]
Type: files; Name: "{app}\receiver.txt"

[Code]
const
  RuleName = 'Yoripane.Setup.WebRTC.UDP';
  PageRuleName = 'Yoripane.Setup.LAN.TCP';
  EasyMode = 'lan';
  RootDevices = 'SYSTEM\CurrentControlSet\Enum\ROOT\DISPLAY';
var
  Mode: TInputOptionWizardPage;
  Site: TInputQueryWizardPage;
  InstallDriver, RebootPending: Boolean;

function HasDriver: Boolean;
var
  Keys: TArrayOfString;
  Id: String;
  I: Integer;
begin
  Result := False;
  if RegGetSubkeyNames(HKLM64, RootDevices, Keys) then
    for I := 0 to GetArrayLength(Keys)-1 do
      if RegQueryMultiStringValue(HKLM64, RootDevices + '\' + Keys[I], 'HardwareID', Id) then
        if Pos('ROOT\MTTVDD', Uppercase(Id)) > 0 then begin
          Result := True;
          Exit;
        end;
end;

function NeedDriver: Boolean;
begin
  Result := InstallDriver;
end;

function Easy: Boolean;
begin
  Result := Mode.SelectedValueIndex = 0;
end;

function ValidSite(S: String): Boolean;
var
  I: Integer;
begin
  Result := False;
  if (Length(S)<12) or (Length(S)>200) or (Copy(S,1,8)<>'https://') then Exit;
  Delete(S,1,8);
  if (Pos('.',S)<2) or (Pos('..',S)>0) or (Pos('.-',S)>0) or (Pos('-.',S)>0) or (S[1]='-') then Exit;
  for I := 1 to Length(S) do
    if Pos(S[I],'abcdefghijklmnopqrstuvwxyz0123456789.-')=0 then Exit;
  Result := Pos(S[Length(S)],'abcdefghijklmnopqrstuvwxyz')>0;
end;

procedure InitializeWizard;
var
  Old: AnsiString;
begin
  InstallDriver := not HasDriver;
  Mode := CreateInputOptionPage(wpWelcome, 'iPad とのつなぎ方', '迷ったら「かんたん接続」のまま「次へ」を押してください',
    '必要な部品（映像変換の FFmpeg と、未導入の場合は仮想ディスプレイ）は自動でダウンロードします。約 120 MB あります。途中で画面が一瞬切り替わることがあります。', True, False);
  Mode.Add('かんたん接続（おすすめ） ― 同じ Wi-Fi の iPad で QR を読み取るだけです。自宅など信頼できる Wi-Fi 専用です。');
  Mode.Add('受信サイトを使う ― 管理者や配布元から https:// で始まる URL を受け取っている場合に選びます。');
  Mode.SelectedValueIndex := 0;
  Site := CreateInputQueryPage(Mode.ID, '受信サイトの登録', '配布元から受け取った URL を一度だけ入力します',
    '信頼できる配布元から案内された Yoripane の受信サイトを入力してください。PC や iPad の IP アドレスは不要です。');
  Site.Add('受信サイトの URL（https:// から始まるアドレス）', False);
  if LoadStringFromFile(ExpandConstant('{autopf}\Yoripane\receiver.txt'),Old) and ValidSite(Trim(String(Old))) then begin
    Site.Values[0] := Trim(String(Old));
    Mode.SelectedValueIndex := 1;
  end;
end;

function ShouldSkipPage(Page: Integer): Boolean;
begin
  Result := (Page = Site.ID) and Easy;
end;

{ Windows blocks incoming connections on a network it calls public. Ask once
  instead of leaving a beginner with a QR code that never opens. }
function OnPublicNetwork: Boolean;
var
  Policy: Variant;
  Profiles: Integer;
begin
  Result := False;
  try
    Policy := CreateOleObject('HNetCfg.FwPolicy2');
    Profiles := Policy.CurrentProfileTypes;
    Result := (Profiles and 4) <> 0;
  except
    Log('Network profile unavailable: ' + GetExceptionMessage);
  end;
end;

function NextButtonClick(Page: Integer): Boolean;
var
  S: String;
begin
  Result := True;
  if (Page = wpSelectTasks) and not WizardIsTaskSelected('publicnet') and OnPublicNetwork then
    if SuppressibleMsgBox('今つながっているネットワークは、Windows で「パブリック」に設定されています。このままでは iPad からつながりません。'+#13#10+#13#10+
      'ここは自宅など、信頼できるネットワークですか？'+#13#10+'（カフェや駅などの Wi-Fi では「いいえ」を選んでください）',mbConfirmation,MB_YESNO or MB_DEFBUTTON2,IDNO) = IDYES then
      WizardSelectTasks('publicnet');
  if (Page <> Site.ID) or Easy then Exit;
  S := Lowercase(Trim(Site.Values[0]));
  if (Length(S)>0) and (S[Length(S)]='/') then Delete(S,Length(S),1);
  Result := ValidSite(S);
  if not Result then SuppressibleMsgBox('受信サイトの https:// とドメインだけを入力してください。IP アドレスや QR の接続キーは使いません。',mbError,MB_OK,IDOK)
  else Site.Values[0] := S;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  Result := '';
  if not Easy and not ValidSite(Site.Values[0]) then Result := '受信サイトを入力してください。';
end;

procedure AddRule(Policy: Variant; Name, Ports: String; Protocol: Integer);
var
  Rule: Variant;
begin
  Rule := CreateOleObject('HNetCfg.FWRule');
  Rule.Name := Name;
  Rule.ApplicationName := ExpandConstant('{app}\Yoripane.exe');
  Rule.Direction := 1;
  Rule.Protocol := Protocol;
  Rule.LocalPorts := Ports;
  Rule.RemoteAddresses := 'LocalSubnet';
  Rule.InterfaceTypes := 'LAN,Wireless';
  Rule.Profiles := 2;
  if WizardIsTaskSelected('publicnet') then Rule.Profiles := 6;
  Rule.Action := 1;
  Rule.Enabled := True;
  Policy.Rules.Add(Rule);
end;

procedure ConfigureRules(RemoveOnly: Boolean);
var
  Policy: Variant;
begin
  Policy := CreateOleObject('HNetCfg.FwPolicy2');
  Policy.Rules.Remove(RuleName);
  Policy.Rules.Remove(PageRuleName);
  if RemoveOnly then Exit;
  AddRule(Policy, RuleName, '48200-48209', 17);
  { Only easy mode serves the receiver page from this PC. }
  if Easy then AddRule(Policy, PageRuleName, '48199', 6);
end;

function RunStep(FileName, Args: String): Boolean;
var
  Code: Integer;
begin
  Result := Exec(FileName,Args,ExpandConstant('{tmp}'),SW_HIDE,ewWaitUntilTerminated,Code);
  if Result and (Code=3010) then RebootPending := True
  else Result := Result and (Code=0);
  Log(Format('Step %s returned %d',[ExtractFileName(FileName),Code]));
end;

procedure InstallVirtualDisplay;
var
  Tool, Inf, Settings: String;
  Installed: Boolean;
begin
  if not InstallDriver or HasDriver then Exit;
  WizardForm.StatusLabel.Caption := '仮想ディスプレイを準備しています…';
  Tool := ExpandConstant('{tmp}\nef\x64\nefconc.exe');
  Inf := ExpandConstant('{tmp}\driver\MttVDD.inf');
  Settings := 'C:\VirtualDisplayDriver';
  if not DirExists(Settings) then begin
    if not CreateDir(Settings) or not FileCopy(ExpandConstant('{tmp}\driver\vdd_settings.xml'),Settings+'\vdd_settings.xml',True) then
      RaiseException('仮想画面の初期設定を作成できませんでした。');
  end;
  if not RunStep(Tool,'--create-device-node --hardware-id "Root\MttVDD" --class-name Display --class-guid "{4D36E968-E325-11CE-BFC1-08002BE10318}" --no-duplicates') then
    RaiseException('仮想ディスプレイの作成に失敗しました。');
  { Windows asks about a new driver publisher and preselects "Don't install".
    That decision stays with the person, so explain it instead of bypassing it. }
  SuppressibleMsgBox('このあと、Windows から'+#13#10+'「このデバイス ソフトウェアをインストールしますか？」'+#13#10+'と聞かれることがあります。'+#13#10+#13#10+
    '発行元が SignPath Foundation であることを確かめて、「インストール」を押してください。iPad 用の仮想画面を作る部品です。'+#13#10+#13#10+
    '確認画面が見えないときは、タスクバーで点滅しているアイコンを押してください。',mbInformation,MB_OK,IDOK);
  repeat
    Installed := RunStep(Tool,'--install-driver --inf-path "'+Inf+'"');
  until Installed or (SuppressibleMsgBox('仮想画面の部品を入れられませんでした。'+#13#10+#13#10+
    '確認画面で「インストールしない」を押した場合は、「再試行」を押してからもう一度「インストール」を選んでください。',mbError,MB_RETRYCANCEL,IDCANCEL) = IDCANCEL);
  if not Installed then begin
    RunStep(Tool,'--remove-device-node --hardware-id "Root\MttVDD" --class-guid "{4D36E968-E325-11CE-BFC1-08002BE10318}"');
    RaiseException('Windows がドライバーをインストールできませんでした。署名とデバイス管理ポリシーをご確認ください。');
  end;
  if RebootPending then Exit;
  if not RunStep(ExpandConstant('{app}\Yoripane.exe'),'-prepare-new-display') then
    SuppressibleMsgBox('Windows のディスプレイ設定で新しい仮想画面だけを「このディスプレイへの接続を切断する」にしてください。必要に応じて PC を再起動してください。',mbInformation,MB_OK,IDOK);
end;

function NeedRestart: Boolean;
begin
  Result := RebootPending;
end;

procedure CurStepChanged(Step: TSetupStep);
var
  Choice: String;
begin
  if Step=ssPostInstall then begin
    Choice := EasyMode;
    if not Easy then Choice := Site.Values[0];
    if not SaveStringToFile(ExpandConstant('{app}\receiver.txt'),AnsiString(Choice),False) then RaiseException('つなぎ方の設定を保存できませんでした。');
    InstallVirtualDisplay;
    ConfigureRules(False);
  end;
end;

procedure CurUninstallStepChanged(Step: TUninstallStep);
begin
  if Step=usUninstall then ConfigureRules(True);
end;
